package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	"modernc.org/sqlite"
)

var schemaBlock = regexp.MustCompile("(?s)```sql\n(.*?)```")

func checkSchema() error {
	model, err := readText("ops/default/spec/iris-model.md")
	if err != nil {
		return err
	}

	return probeSchema(context.Background(), model)
}

func probeSchema(ctx context.Context, model string) (resultErr error) {
	blocks := schemaBlock.FindAllStringSubmatch(model, -1)
	if len(blocks) != 1 {
		return fmt.Errorf("expected one canonical schema block")
	}

	connector, err := sqlite.NewConnector(":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}

	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)

	defer func() { resultErr = errors.Join(resultErr, db.Close()) }()

	if _, err := db.ExecContext(ctx, blocks[0][1]); err != nil {
		return fmt.Errorf("create canonical schema: %w", err)
	}

	if _, err := db.ExecContext(ctx, schemaFixtures); err != nil {
		return fmt.Errorf("seed canonical schema: %w", err)
	}

	if err := checkRejections(ctx, db); err != nil {
		return err
	}

	if err := checkExchangeTransition(ctx, db); err != nil {
		return err
	}

	return checkRetention(ctx, db)
}

// Short fixture identities keep the SQL readable. The schema accepts text keys.
const schemaFixtures = `
INSERT INTO projects VALUES ('a','/fixtures/alpha','alpha',0,0), ('b','/fixtures/beta','beta',0,0), ('c','/fixtures/gamma','gamma',0,0);
INSERT INTO pair_sequences VALUES ('a','b',1), ('a','c',1);
INSERT INTO conversations (id,project_low,project_high,pair_ordinal,topic,state,created_at,last_activity_at)
 VALUES ('first','a','b',1,'Probe','active',0,0), ('second','a','c',1,'Probe','active',0,0);
INSERT INTO participants VALUES ('first','a','a',0), ('first','b','b',0), ('second','a','a',0), ('second','c','c',0);
INSERT INTO messages (id,conversation_id,sequence,sender_project_id,sender_alias,created_at,kind,body,idempotency_key,payload_digest)
 VALUES ('initial','first',1,'a','alpha',0,'message','Hello','key','digest');
INSERT INTO message_recipients VALUES ('first','initial','b');
INSERT INTO consumer_cursors VALUES ('first','b','manual',0,1);
INSERT INTO bridge_bindings (id,conversation_id,project_id,consumer_id,state,limits_json,updated_at,input_message_id)
 VALUES ('bridge','first','b','manual','waiting','{}',0,'initial');
INSERT INTO invitation_code_tombstones VALUES ('digest',0);
INSERT INTO invitations VALUES ('first','amber-otter-river','digest','b',100,NULL);
INSERT INTO call_requests VALUES ('a','call-key','payload','first',0);
`

const insertProbe = `INSERT INTO messages
 (id,conversation_id,sequence,sender_project_id,sender_alias,created_at,kind,body,idempotency_key,payload_digest) VALUES `

func checkRejections(ctx context.Context, db *sql.DB) error {
	probes := []struct{ name, statement string }{
		{"duplicate alias", "INSERT INTO projects VALUES ('duplicate',NULL,'alpha',0,NULL)"},
		{"reversed pair", "INSERT INTO pair_sequences VALUES ('b','a',0)"},
		{"duplicate ordinal", `INSERT INTO conversations (id,project_low,project_high,pair_ordinal,topic,state,created_at,last_activity_at)
 VALUES ('duplicate','a','b',1,'Probe','active',0,0)`},
		{"duplicate sequence", insertProbe + "('probe','first',1,'a','alpha',0,'message','Hello','other-key','digest')"},
		{"duplicate message key", insertProbe + "('probe','first',2,'a','alpha',0,'message','Hello','key','digest')"},
		{"foreign sender", insertProbe + "('probe','first',2,'c','gamma',0,'message','Hello',NULL,'digest')"},
		{"foreign recipient", "INSERT INTO message_recipients VALUES ('first','initial','c')"},
		{"ack beyond delivery", "UPDATE consumer_cursors SET acked_sequence=2"},
		{"missing terminal time", "UPDATE conversations SET state='closed' WHERE id='first'"},
		{"unknown exchange mode", "UPDATE conversations SET mode='unknown' WHERE id='first'"},
		{"missing terminal reason", "UPDATE conversations SET state='closed',terminal_at=1 WHERE id='first'"},
		{"answered discussion", "UPDATE conversations SET state='closed',terminal_at=1,terminal_reason='answered' WHERE id='first'"},
		{"terminal reason on active exchange", "UPDATE conversations SET terminal_reason='closed' WHERE id='first'"},
		{"mislabelled owner event", "UPDATE messages SET kind='owner' WHERE id='initial'"},
		{"system event with sender", "UPDATE messages SET kind='system' WHERE id='initial'"},
		{"cross-conversation reply", `INSERT INTO messages
 (id,conversation_id,sequence,sender_project_id,sender_alias,created_at,kind,body,reply_to,payload_digest)
 VALUES ('probe','second',1,'a','alpha',0,'message','Reply','initial','digest')`},
	}

	for _, probe := range probes {
		_, err := db.ExecContext(ctx, probe.statement)

		var constraint *sqlite.Error
		if !errors.As(err, &constraint) || constraint.Code()&255 != 19 {
			return fmt.Errorf("expected SQLite constraint rejection for %s, got %w", probe.name, err)
		}
	}

	return nil
}

func checkExchangeTransition(ctx context.Context, db *sql.DB) error {
	query := `UPDATE conversations SET mode='request' WHERE id='second';` + insertProbe +
		`('response','second',2,'c','gamma',0,'final','Answer',NULL,'digest');
		UPDATE conversations SET state='closed',terminal_at=1,terminal_reason='answered' WHERE id='second';`

	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("store final answer and close request: %w", err)
	}

	return nil
}

func checkRetention(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, "BEGIN IMMEDIATE; UPDATE pair_sequences SET last_ordinal=2 WHERE project_low='a' AND project_high='b'; ROLLBACK;"); err != nil {
		return err
	}

	if err := expectCount(ctx, db, "SELECT last_ordinal FROM pair_sequences WHERE project_high='b'", 1); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, "DELETE FROM conversations WHERE id='first'"); err != nil {
		return err
	}

	probes := []struct {
		query string
		want  int
	}{
		{"SELECT count(*) FROM messages WHERE conversation_id='first'", 0},
		{"SELECT count(*) FROM bridge_bindings", 0},
		{"SELECT count(*) FROM consumer_cursors", 0},
		{"SELECT count(*) FROM call_requests WHERE conversation_id IS NULL", 1},
		{"SELECT count(*) FROM pair_sequences", 2},
		{"SELECT count(*) FROM invitation_code_tombstones", 1},
		{"SELECT count(*) FROM projects", 3},
		{"SELECT count(*) FROM pragma_foreign_key_check", 0},
	}

	for _, probe := range probes {
		if err := expectCount(ctx, db, probe.query, probe.want); err != nil {
			return err
		}
	}

	return nil
}

func expectCount(ctx context.Context, db *sql.DB, query string, want int) error {
	var got int
	if err := db.QueryRowContext(ctx, query).Scan(&got); err != nil {
		return err
	}

	if got != want {
		return fmt.Errorf("%s: got %d, want %d", query, got, want)
	}

	return nil
}
