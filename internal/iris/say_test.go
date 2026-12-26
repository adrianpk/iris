package iris

import "testing"

func TestReplyRejectsOwnerKind(t *testing.T) {
	err := (replyParams{Body: "attempt", Kind: "owner", ConsumerID: inboxConsumer}).validate()
	if !hasCode(err, "invalid_request") {
		t.Fatalf("reply accepted owner kind: %v", err)
	}
}
