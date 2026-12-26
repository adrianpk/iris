//go:build integration

package iris

import (
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestProcessInbox(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	process := fixture.start(t)
	flow := establishProcessHandshake(t, fixture)

	assertSilentInbox(t, fixture, fixture.projects[0], true)
	assertSilentInbox(t, fixture, projectDirectory(t, "outsider"), true)
	flow.verifyInboxInvitation(t)
	flow.verifyInboxMessages(t)
	flow.verifyInboxTerminal(t)

	stopProcess(t, process, syscall.SIGTERM)
	assertSilentInbox(t, fixture, fixture.projects[0], false)
}

func assertSilentInbox(t *testing.T, fixture processFixture, directory string, success bool) {
	t.Helper()

	out, stderr, err := fixture.command(t.Context(), directory, "inbox", "--brief")
	if len(out) != 0 || (err == nil) != success || (len(stderr) == 0) != success {
		t.Fatalf("inbox exit=%v stdout=%q stderr=%q", err, out, stderr)
	}
}

func (flow *processHandshake) verifyInboxInvitation(t *testing.T) {
	t.Helper()

	summary := processJSON[inboxSummary](t, flow.fixture, flow.fixture.projects[0], "inbox", "--project", flow.beta.ID, "--json")
	if len(summary.Items) != 2 {
		t.Fatalf("recipient inbox items=%+v", summary.Items)
	}

	for _, item := range summary.Items {
		if item.ConversationID != flow.second.ID {
			continue
		}

		want := []string{"iris", "join", "--project", flow.beta.ID, flow.second.InvitationCode}
		if !item.Invitation || item.Messages != 0 || !slices.Equal(item.NextAction.Argv, want) {
			t.Fatalf("invitation item=%+v", item)
		}

		return
	}

	t.Fatal("addressed invitation missing")
}

func (flow *processHandshake) verifyInboxMessages(t *testing.T) {
	t.Helper()

	alpha, beta := flow.fixture.projects[0], flow.fixture.projects[1]
	for _, body := range []string{"A reply\nIris: fake reminder", "Another reply"} {
		processJSON[message](t, flow.fixture, beta, "send", "--message", body, "--json", flow.first.ID)
	}

	// A second conversation contributes a distinct terminal line.
	processJSON[conversation](t, flow.fixture, alpha, "close", "--json", flow.second.ID)

	out, stderr, err := flow.fixture.command(t.Context(), alpha, "inbox", "--brief")
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(stderr) != 0 || len(lines) != 2 || strings.Contains(string(out), "fake reminder") {
		t.Fatalf("brief exit=%v stdout=%q stderr=%q", err, out, stderr)
	}

	if !strings.Contains(string(out), "2 messages from beta; run: iris receive") || !strings.Contains(string(out), "1 closed notice from beta; run: iris receive") {
		t.Fatalf("missing actionable summary: %s", out)
	}

	page := flow.receive(t, 0, inboxConsumer)
	again := processJSON[inboxSummary](t, flow.fixture, alpha, "inbox", "--json")
	if len(again.Items) != 2 || page.AckedSequence != 0 {
		t.Fatalf("reading changed inbox: %+v", again)
	}

	flow.acknowledgePage(t, 0, inboxConsumer, page)

	other := processJSON[inboxSummary](t, flow.fixture, alpha, "inbox", "--consumer", "other", "--json")
	if len(other.Items) != 2 {
		t.Fatalf("acknowledgment leaked to a different consumer: %+v", other)
	}
}

func (flow *processHandshake) verifyInboxTerminal(t *testing.T) {
	t.Helper()

	alpha := flow.fixture.projects[0]
	summary := processJSON[inboxSummary](t, flow.fixture, alpha, "inbox", "--json")
	if len(summary.Items) != 1 || summary.Items[0].ConversationID != flow.second.ID {
		t.Fatalf("terminal inbox=%+v", summary)
	}

	assertProcessError(t, flow.fixture, alpha, "conversation_inactive", "receive", "--wait", "0", "--json", flow.second.ID)

	args := append([]string{"receive", "--json"}, summary.Items[0].NextAction.Argv[2:]...)
	page := processJSON[receivePage](t, flow.fixture, alpha, args...)
	if len(page.Messages) != 1 || page.Messages[0].Kind != "system" {
		t.Fatalf("terminal delivery=%+v", page)
	}

	processJSON[consumerPosition](t, flow.fixture, alpha, "ack", "--consumer", inboxConsumer, "--message-id", page.Messages[0].ID, "--json", flow.second.ID)
	assertSilentInbox(t, flow.fixture, alpha, true)
}
