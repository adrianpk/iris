package iris

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

const watchPageLimit = 50

type watchMark struct {
	id      string
	state   string
	highest int64
	after   int64
}

func (s *store) readWatch(ctx context.Context, scope watchScope, params watchParams) (watchPage, error) {
	page := watchPage{
		ProjectID: scope.projectID, ConversationID: scope.conversationID,
		Positions: map[string]int64{}, Events: []chatEvent{},
	}

	err := s.write(ctx, func(tx *sql.Tx) error {
		marks, err := readWatchMarks(ctx, tx, scope, params)
		if err != nil {
			return err
		}

		if scope.conversationID != "" && len(marks) == 0 {
			return problem("not_found", "watch conversation is not visible in this scope")
		}

		return readWatchEvents(ctx, tx, marks, scope, &page)
	})

	return page, err
}

const watchVisible = `
 SELECT c.id,c.state,c.next_sequence-1 AS highest FROM conversations c
 WHERE (?1='' OR c.id=?1)
 AND (?2='' OR EXISTS (SELECT 1 FROM participants p WHERE p.conversation_id=c.id AND p.project_id=?2))`

// A single snapshot establishes the history boundary and the high-water mark
// of every visible conversation. Later pages use conversation-local sequences.
const watchInitialMarks = `
WITH visible AS (` + watchVisible + `),
 tail AS (SELECT m.conversation_id,m.sequence FROM messages m JOIN visible v ON v.id=m.conversation_id
          WHERE ?1<>'' OR ?2='' OR v.state IN ('pending','active')
          ORDER BY m.rowid DESC LIMIT ?3),
 first AS (SELECT conversation_id,min(sequence)-1 AS after FROM tail GROUP BY conversation_id)
 SELECT v.id,v.state,v.highest,coalesce(first.after,v.highest)
 FROM visible v LEFT JOIN first ON first.conversation_id=v.id`

const watchFollowMarks = `
WITH visible AS (` + watchVisible + `), positions AS MATERIALIZED (SELECT key,value FROM json_each(?3))
 SELECT v.id,v.state,v.highest,coalesce(pos.value,0)
 FROM visible v LEFT JOIN positions pos ON pos.key=v.id`

func readWatchMarks(ctx context.Context, tx *sql.Tx, scope watchScope, params watchParams) ([]watchMark, error) {
	if params.Positions == nil {
		return queryWatchMarks(ctx, tx, watchInitialMarks, scope.conversationID, scope.projectID, params.History)
	}

	positions, err := json.Marshal(params.Positions)
	if err != nil {
		return nil, err
	}

	return queryWatchMarks(ctx, tx, watchFollowMarks, scope.conversationID, scope.projectID, string(positions))
}

func queryWatchMarks(ctx context.Context, tx *sql.Tx, query string, args ...any) (marks []watchMark, resultErr error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var mark watchMark
		if err := rows.Scan(&mark.id, &mark.state, &mark.highest, &mark.after); err != nil {
			return nil, err
		}

		if mark.after < 0 || mark.after > mark.highest {
			return nil, problem("invalid_cursor", "watch position is outside visible history")
		}

		marks = append(marks, mark)
	}

	return marks, rows.Err()
}

func readWatchEvents(ctx context.Context, tx *sql.Tx, marks []watchMark, scope watchScope, page *watchPage) error {
	for _, mark := range marks {
		page.Positions[mark.id] = mark.after
	}

	positions, err := json.Marshal(page.Positions)
	if err != nil {
		return err
	}

	if len(positions) > maxRequestBytes-(1<<16) {
		return problem("limit_exceeded", "watch positions exceed the wire limit; select a narrower scope")
	}

	ids, err := watchMessageIDs(ctx, tx, string(positions))
	if err != nil {
		return err
	}

	if err := fillWatchEvents(ctx, tx, ids, page); err != nil {
		return err
	}

	page.finishWatchPage(scope, marks)

	return nil
}

func watchMessageIDs(ctx context.Context, tx *sql.Tx, positions string) (ids []string, resultErr error) {
	rows, err := tx.QueryContext(ctx, `SELECT m.id FROM json_each(?) pos
 JOIN messages m ON m.conversation_id=pos.key AND m.sequence>pos.value ORDER BY m.rowid LIMIT ?`, positions, watchPageLimit)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, rows.Err()
}

func fillWatchEvents(ctx context.Context, tx *sql.Tx, ids []string, page *watchPage) error {
	size := 0

	for _, id := range ids {
		value, err := readMessage(ctx, tx, id)
		if err != nil {
			return err
		}

		participants, err := readParticipants(ctx, tx, value.ConversationID)
		if err != nil {
			return err
		}

		event := newChatEvent(value, participants)

		wire, err := json.Marshal(event)
		if err != nil {
			return err
		}

		size += len(wire) + 1
		if size > maxResponseBytes-maxRequestBytes {
			break
		}

		page.Events = append(page.Events, event)
		page.Positions[value.ConversationID] = value.Sequence
	}

	return nil
}

func (page *watchPage) finishWatchPage(scope watchScope, marks []watchMark) {
	if scope.conversationID == "" {
		return
	}

	mark := marks[0]
	page.Done = terminalDelivery(mark.state) && page.Positions[mark.id] == mark.highest
}
