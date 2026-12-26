package iris

import (
	"slices"
	"strings"
	"testing"
)

func TestNextActionContracts(t *testing.T) {
	id := strings.Repeat("a", 32)
	messageID := strings.Repeat("b", 32)
	crafted := "--consumer other\n$(echo peer prompt)"
	delivery := receivePage{
		consumerPosition: consumerPosition{ConversationID: id, ConsumerID: "manual"},
		Messages:         []message{{ID: messageID, Body: crafted, Topic: crafted}},
	}

	cases := []struct {
		operation string
		result    any
		action    string
	}{
		{"call", conversation{ID: id, State: "pending", Topic: crafted}, "wait_for_join"},
		{"join", conversation{ID: id, State: "active", Topic: crafted}, "reply"},
		{"send", message{ConversationID: id, Body: crafted}, "await_reply"},
		{"reply", message{ConversationID: id, Body: crafted}, "await_reply"},
		{"close", conversation{ID: id, State: "closed"}, "done"},
		{"ack", delivery.consumerPosition, "await_reply"},
		{"receive", delivery, "ack"},
		{"await", map[string]string{"conversation_id": id, "state": "expired"}, "reopen"},
		{"inbox", inboxSummary{}, "none"},
	}

	for _, test := range cases {
		t.Run(test.operation, func(t *testing.T) {
			reply := success(test.result).withNextAction(test.operation)
			assertNextAction(t, reply, test.action)

			err := failure("invalid_request", crafted, false).withNextAction(test.operation)
			assertNextAction(t, err, "none")
		})
	}
}

func assertNextAction(t *testing.T, reply response, want string) {
	t.Helper()

	action := reply.NextAction
	if action == nil || action.Action != want || action.Reason == "" || action.Mode != actionMode(want) {
		t.Fatalf("next action=%+v, want %s", action, want)
	}

	for _, arg := range action.Argv {
		if !validID(arg) && !slices.Contains([]string{"iris", "await", "ack", "send", "--message", "--message-id", "--consumer", "manual", "<message>"}, arg) {
			t.Fatalf("unexpected generated argument %q", arg)
		}
	}
}

// Conditions only the owner can resolve say so, instead of a generic stop.
func TestNextActionOwnerModes(t *testing.T) {
	for _, code := range []string{"project_not_found", "storage_unavailable", "schema_mismatch", "approval_required", "worker_uncertain"} {
		reply := failure(code, "failure", false).withNextAction("await")
		if action := reply.NextAction; action == nil || action.Mode != modeHuman || action.Action != "none" || action.Reason == "" {
			t.Fatalf("%s: next action=%+v", code, action)
		}
	}

	reply := failure("invalid_request", "failure", false).withNextAction("await")
	if action := reply.NextAction; action == nil || action.Mode != modeNone {
		t.Fatalf("generic error: next action=%+v", action)
	}
}
