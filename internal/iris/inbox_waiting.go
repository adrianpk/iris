package iris

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
)

type inboxAwaiting struct {
	ConversationID string     `json:"conversation_id"`
	PeerAlias      string     `json:"peer_alias"`
	WaiterActive   bool       `json:"waiter_active"`
	NextAction     nextAction `json:"next_action"`
}

// A request awaits a final answer. In a discussion, the latest ordinary
// message identifies the side waiting for a reply.
const awaitingQuery = `
SELECT c.id, peer.alias, c.state
 FROM participants self
 JOIN conversations c ON c.id=self.conversation_id
 JOIN projects peer ON peer.id=CASE WHEN c.project_low=self.project_id THEN c.project_high ELSE c.project_low END
 JOIN messages last ON last.conversation_id=c.id AND last.sequence=(
    SELECT max(m.sequence) FROM messages m
    WHERE m.conversation_id=c.id AND
    ((c.mode='discussion' AND m.kind='message') OR (c.mode='request' AND
       (m.kind='final' OR (m.kind='message' AND m.sender_project_id=(
          SELECT sender_project_id FROM messages WHERE conversation_id=c.id AND sequence=1))))))
 LEFT JOIN invitations i ON i.conversation_id=c.id AND c.state='pending'
 WHERE self.project_id=? AND self.joined_at IS NOT NULL AND last.sender_project_id=self.project_id AND last.kind='message'
 AND (c.state='active' OR (c.state='pending' AND i.expires_at>?))
 ORDER BY c.last_activity_at DESC,c.id DESC LIMIT ?`

func (s *store) readAwaiting(ctx context.Context, tx *sql.Tx, project, consumer string, summary *inboxSummary) (resultErr error) {
	summary.Waiters = s.events.awaitingIDs(project, consumer)

	rows, err := tx.QueryContext(ctx, awaitingQuery, project, s.now().UnixMilli(), inboxLimit)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var item inboxAwaiting

		var state string
		if err := rows.Scan(&item.ConversationID, &item.PeerAlias, &state); err != nil {
			return err
		}

		item.WaiterActive = slices.Contains(summary.Waiters, item.ConversationID)
		item.NextAction = waitAction(state, item.ConversationID, project, consumer)
		summary.Awaiting = append(summary.Awaiting, item)
	}

	return rows.Err()
}

func (summary inboxSummary) stopBrief() string {
	var lines strings.Builder
	lines.WriteString(summary.brief())

	for _, item := range summary.Awaiting {
		if item.WaiterActive || slices.ContainsFunc(summary.Items, func(candidate inboxItem) bool { return candidate.ConversationID == item.ConversationID }) {
			continue
		}

		lines.WriteString("Iris: awaiting a reply from ")
		lines.WriteString(item.PeerAlias)
		lines.WriteString("; run in the background: ")
		lines.WriteString(strings.Join(item.NextAction.Argv, " "))
		lines.WriteByte('\n')
	}

	return lines.String()
}
