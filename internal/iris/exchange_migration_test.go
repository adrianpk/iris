package iris

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestExchangeMigrationFromV1(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()

	db.SetMaxOpenConns(1)

	s := &store{db: db, now: func() time.Time { return time.UnixMilli(10) }, policy: defaultLifecyclePolicy()}

	migrations := initialMigrations()
	if err := s.migrate(t.Context(), migrations[:1]); err != nil {
		t.Fatal(err)
	}

	if _, err := db.ExecContext(t.Context(), v1ExchangeFixture); err != nil {
		t.Fatal(err)
	}

	if err := s.migrate(t.Context(), migrations); err != nil {
		t.Fatal(err)
	}

	assertMigratedData(t, db)

	id := strings.Repeat("a", 32)

	page, err := s.receive(t.Context(), receiveParams{
		conversationParams: conversationParams{projectSelection: projectSelection{Project: "beta"}, ConversationID: id},
		ConsumerID:         "manual", Retained: true,
	})
	if err != nil || len(page.Messages) != 1 || page.Messages[0].ReplyTo == nil || *page.Messages[0].ReplyTo != strings.Repeat("b", 32) {
		t.Fatalf("migrated delivery=%+v err=%v", page, err)
	}
}

const v1ExchangeFixture = `
INSERT INTO projects VALUES ('a','/fixtures/alpha','alpha',0,0), ('b','/fixtures/beta','beta',0,0);
INSERT INTO pair_sequences VALUES ('a','b',1);
INSERT INTO conversations (id,project_low,project_high,pair_ordinal,topic,state,created_at,last_activity_at,terminal_at,next_sequence,message_count,body_bytes)
 VALUES ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','a','b',1,'Legacy exchange','closed',0,0,1,3,2,13);
INSERT INTO participants VALUES ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','a','alpha',0),('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','b','beta',0);
INSERT INTO messages (id,conversation_id,sequence,sender_project_id,sender_alias,created_at,kind,body,reply_to,idempotency_key,payload_digest)
 VALUES ('bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',1,'a','alpha',0,'message','Question',NULL,'one','first'),
 ('cccccccccccccccccccccccccccccccc','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',2,'a','alpha',0,'message','Reply','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','two','second');
INSERT INTO message_recipients VALUES ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','b'), ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','cccccccccccccccccccccccccccccccc','b');
INSERT INTO consumer_cursors VALUES ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','b','manual',1,2);
INSERT INTO bridge_bindings (id,conversation_id,project_id,consumer_id,state,limits_json,updated_at,input_message_id,result_message_id)
 VALUES ('legacy-binding','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa','b','manual','waiting','{}',0,'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb','cccccccccccccccccccccccccccccccc');
`

func assertMigratedData(t *testing.T, db *sql.DB) {
	t.Helper()

	var mode, reason string
	if err := db.QueryRowContext(t.Context(), "SELECT mode,terminal_reason FROM conversations").Scan(&mode, &reason); err != nil || mode != "discussion" || reason != "closed" {
		t.Fatalf("migrated mode=%q reason=%q err=%v", mode, reason, err)
	}

	var input, result string

	err := db.QueryRowContext(t.Context(), "SELECT input_message_id,result_message_id FROM bridge_bindings").Scan(&input, &result)
	if err != nil || input != strings.Repeat("b", 32) || result != strings.Repeat("c", 32) {
		t.Fatalf("migrated binding input=%q result=%q err=%v", input, result, err)
	}

	var violations int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations); err != nil || violations != 0 {
		t.Fatalf("foreign key violations=%d err=%v", violations, err)
	}
}
