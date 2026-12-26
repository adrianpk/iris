ALTER TABLE conversations ADD COLUMN mode TEXT NOT NULL DEFAULT 'discussion'
    CHECK (mode IN ('discussion','request'));
ALTER TABLE conversations ADD COLUMN terminal_reason TEXT
    CHECK (terminal_reason IS NULL OR (state='expired' AND terminal_reason='expired')
        OR (state='closed' AND (terminal_reason='closed' OR (terminal_reason='answered' AND mode='request'))));
UPDATE conversations SET terminal_reason=state WHERE state IN ('closed','expired');
CREATE TRIGGER require_terminal_reason_insert BEFORE INSERT ON conversations
WHEN NEW.state IN ('closed','expired') AND NEW.terminal_reason IS NULL
BEGIN
    SELECT RAISE(ABORT, 'terminal conversation requires a reason');
END;
CREATE TRIGGER require_terminal_reason_update BEFORE UPDATE ON conversations
WHEN NEW.state IN ('closed','expired') AND NEW.terminal_reason IS NULL
BEGIN
    SELECT RAISE(ABORT, 'terminal conversation requires a reason');
END;

-- SQLite requires a table rebuild to extend an existing CHECK constraint.
-- Copy the dependent rows before dropping tables so cascades cannot erase them.
CREATE TEMP TABLE saved_message_recipients AS SELECT * FROM message_recipients;
CREATE TEMP TABLE saved_bridge_bindings AS SELECT * FROM bridge_bindings;
DROP TABLE message_recipients;
DROP TABLE bridge_bindings;
CREATE TABLE messages_v5 (
    id TEXT PRIMARY KEY NOT NULL,
    conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL CHECK (sequence > 0),
    sender_project_id TEXT,
    sender_alias TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('message','status','system','final')),
    body TEXT NOT NULL,
    reply_to TEXT,
    correlation_id TEXT,
    idempotency_key TEXT,
    payload_digest TEXT NOT NULL,
    UNIQUE (conversation_id, sequence),
    UNIQUE (conversation_id, id),
    UNIQUE (conversation_id, sender_project_id, idempotency_key),
    FOREIGN KEY (conversation_id, sender_project_id)
        REFERENCES participants(conversation_id, project_id),
    FOREIGN KEY (conversation_id, reply_to)
        REFERENCES messages_v5(conversation_id, id) ON DELETE CASCADE,
    CHECK ((kind = 'system') = (sender_project_id IS NULL))
);
INSERT INTO messages_v5 SELECT * FROM messages;
-- Remove the old self-links before DROP to avoid a deep cascading delete.
UPDATE messages SET reply_to=NULL WHERE reply_to IS NOT NULL;
DROP TABLE messages;
ALTER TABLE messages_v5 RENAME TO messages;
CREATE TABLE message_recipients (
    conversation_id TEXT NOT NULL,
    message_id TEXT NOT NULL,
    project_id TEXT NOT NULL,
    PRIMARY KEY (message_id, project_id),
    FOREIGN KEY (conversation_id, message_id)
        REFERENCES messages(conversation_id, id) ON DELETE CASCADE,
    FOREIGN KEY (conversation_id, project_id)
        REFERENCES participants(conversation_id, project_id) ON DELETE CASCADE
);
CREATE TABLE bridge_bindings (
    id TEXT PRIMARY KEY NOT NULL,
    conversation_id TEXT NOT NULL,
    project_id TEXT NOT NULL,
    consumer_id TEXT NOT NULL,
    thread_id TEXT UNIQUE,
    turn_id TEXT,
    input_message_id TEXT,
    result_message_id TEXT,
    state TEXT NOT NULL CHECK (state IN
        ('waiting','invoking','approval_required','result_recorded','acked',
         'stopped','interrupted','failed','capacity','uncertain')),
    limits_json TEXT NOT NULL CHECK (json_valid(limits_json)),
    usage_tokens INTEGER CHECK (usage_tokens >= 0),
    owner_token TEXT,
    lease_until INTEGER,
    updated_at INTEGER NOT NULL,
    error_code TEXT,
    stop_requested_at INTEGER,
    UNIQUE (conversation_id, project_id),
    FOREIGN KEY (conversation_id, project_id, consumer_id)
        REFERENCES consumer_cursors(conversation_id, project_id, consumer_id)
        ON DELETE CASCADE,
    FOREIGN KEY (conversation_id, input_message_id)
        REFERENCES messages(conversation_id, id) ON DELETE CASCADE,
    FOREIGN KEY (conversation_id, result_message_id)
        REFERENCES messages(conversation_id, id) ON DELETE CASCADE,
    CHECK ((owner_token IS NULL) = (lease_until IS NULL))
);
ALTER TABLE bridge_bindings ADD COLUMN turns_used INTEGER NOT NULL DEFAULT 0 CHECK (turns_used >= 0);
ALTER TABLE bridge_bindings ADD COLUMN started_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE bridge_bindings ADD COLUMN pending_request_id TEXT;
ALTER TABLE bridge_bindings ADD COLUMN pending_method TEXT;
ALTER TABLE bridge_bindings ADD COLUMN pending_result_json TEXT CHECK (pending_result_json IS NULL OR json_valid(pending_result_json));
ALTER TABLE bridge_bindings ADD COLUMN usage_floor INTEGER NOT NULL DEFAULT 0 CHECK (usage_floor >= 0);
INSERT INTO message_recipients SELECT * FROM saved_message_recipients;
INSERT INTO bridge_bindings SELECT * FROM saved_bridge_bindings;
DROP TABLE saved_message_recipients;
DROP TABLE saved_bridge_bindings;
CREATE INDEX recipient_inbox ON message_recipients(project_id, conversation_id, message_id);
CREATE INDEX bridge_recovery ON bridge_bindings(state, lease_until);
