package iris

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

const (
	inboxConsumer = "iris-agent"
	inboxLimit    = 20
)

type inboxParams struct {
	projectSelection
	ConsumerID string `json:"consumer_id,omitempty"`
}

type inboxSummary struct {
	SchemaVersion int             `json:"schema_version"`
	Items         []inboxItem     `json:"items"`
	More          int             `json:"more"`
	Awaiting      []inboxAwaiting `json:"awaiting"`
	Waiters       []string        `json:"waiters"`
}

type inboxItem struct {
	ConversationID string     `json:"conversation_id"`
	PeerAlias      string     `json:"peer_alias"`
	Messages       int        `json:"messages"`
	OwnerMessages  int        `json:"owner_messages"`
	Statuses       int        `json:"statuses"`
	Invitation     bool       `json:"invitation"`
	TerminalState  string     `json:"terminal_state,omitempty"`
	NextAction     nextAction `json:"next_action"`
}

func (s *store) inbox(ctx context.Context, params inboxParams) (inboxSummary, error) {
	if params.ConsumerID == "" {
		params.ConsumerID = inboxConsumer
	}

	if !validText(params.ConsumerID, 128) {
		return inboxSummary{}, problem("invalid_request", "invalid inbox consumer ID")
	}

	plan, err := s.planSelection(ctx, params.projectSelection, false)
	if err != nil {
		return inboxSummary{}, err
	}

	result := inboxSummary{SchemaVersion: 1, Items: []inboxItem{}, Awaiting: []inboxAwaiting{}, Waiters: []string{}}

	err = s.write(ctx, func(tx *sql.Tx) error {
		selected, err := s.selectProjectTx(ctx, tx, plan)
		if hasCode(err, "project_not_found") {
			return nil
		}

		if err != nil {
			return err
		}

		if err := s.readInbox(ctx, tx, selected.ID, params.ConsumerID, &result); err != nil {
			return err
		}

		return s.readAwaiting(ctx, tx, selected.ID, params.ConsumerID, &result)
	})

	return result, err
}

// Use durable acknowledgments only. The final message in a terminal
// conversation is its lifecycle notice, and join notices do not count.
const inboxQuery = `
WITH summaries AS (
 SELECT c.id, peer.alias, c.last_activity_at,
   CASE WHEN c.state='pending' AND i.expected_project_id=self.project_id
        AND i.accepted_at IS NULL AND i.expires_at>:now THEN i.code ELSE '' END AS code,
   CASE WHEN c.state IN ('closed','expired') AND self.joined_at IS NOT NULL
        AND c.next_sequence-1>coalesce(cc.acked_sequence,0) THEN c.state ELSE '' END AS terminal,
   count(*) FILTER (WHERE m.kind IN ('message','final')) AS messages,
   count(*) FILTER (WHERE m.kind='status') AS statuses,
   count(*) FILTER (WHERE m.kind='owner') AS owners
 FROM participants self
 JOIN conversations c ON c.id=self.conversation_id
 JOIN projects peer ON peer.id=CASE WHEN c.project_low=self.project_id THEN c.project_high ELSE c.project_low END
 LEFT JOIN invitations i ON i.conversation_id=c.id AND c.state='pending'
 LEFT JOIN consumer_cursors cc ON cc.conversation_id=c.id AND cc.project_id=self.project_id AND cc.consumer_id=:consumer
 LEFT JOIN message_recipients r ON r.conversation_id=c.id AND r.project_id=self.project_id
   AND self.joined_at IS NOT NULL AND c.state<>'pending'
 LEFT JOIN messages m ON m.id=r.message_id AND m.sequence>coalesce(cc.acked_sequence,0)
   AND m.kind IN ('message','status','final','owner')
 WHERE self.project_id=:project
 GROUP BY c.id
)
SELECT id,alias,code,terminal,messages,statuses,owners,count(*) OVER ()
 FROM summaries WHERE code<>'' OR terminal<>'' OR messages+statuses+owners>0
 ORDER BY last_activity_at DESC,id DESC LIMIT :limit`

func (s *store) readInbox(ctx context.Context, tx *sql.Tx, projectID, consumer string, summary *inboxSummary) (resultErr error) {
	rows, err := tx.QueryContext(ctx, inboxQuery, sql.Named("now", s.now().UnixMilli()), sql.Named("consumer", consumer), sql.Named("project", projectID), sql.Named("limit", inboxLimit))
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	var total int

	for rows.Next() {
		var item inboxItem

		var code string
		if err := rows.Scan(&item.ConversationID, &item.PeerAlias, &code, &item.TerminalState, &item.Messages, &item.Statuses, &item.OwnerMessages, &total); err != nil {
			return err
		}

		item.Invitation = code != ""
		item.NextAction = item.action(projectID, code)
		summary.Items = append(summary.Items, item)
	}

	summary.More = total - len(summary.Items)

	return rows.Err()
}

func (item inboxItem) action(projectID, code string) nextAction {
	if item.Invitation {
		return actionCommand("wait_for_join", "An invitation is ready to join.", "iris", "join", "--project", projectID, code)
	}

	argv := []string{"iris", "receive", "--project", projectID, "--consumer", inboxConsumer, "--wait", "0"}
	if item.TerminalState != "" {
		argv = append(argv, "--retained", item.ConversationID)

		return actionCommand("ack", "Read the retained deliveries before acknowledging the terminal notice.", argv...)
	}

	return actionCommand("reply", "Read the addressed messages before handling them.", append(argv, item.ConversationID)...)
}

func (summary inboxSummary) brief() string {
	var lines strings.Builder
	for _, item := range summary.Items {
		lines.WriteString(item.brief())
		lines.WriteByte('\n')
	}

	if summary.More > 0 {
		lines.WriteByte('+')
		lines.WriteString(strconv.Itoa(summary.More))
		lines.WriteString(" more\n")
	}

	return lines.String()
}
