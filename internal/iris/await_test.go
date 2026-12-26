package iris

import (
	"strings"
	"testing"
	"time"
)

func TestAwaitPendingExpiration(t *testing.T) {
	f := newDeliveryFixture(t)
	started := f.store.now()
	f.store.now = func() time.Time { return started }

	pending, err := f.store.call(t.Context(), callParams{
		projectSelection: projectSelection{Project: f.alpha.ID},
		To:               f.beta.Alias, Topic: "Pending", Body: "Question", RequestKey: "pending-expiration",
	})
	if err != nil {
		t.Fatal(err)
	}

	params := awaitParams{conversationParams: conversationParams{
		projectSelection: projectSelection{Project: f.alpha.ID}, ConversationID: pending.ID,
	}}

	page, err := f.store.await(t.Context(), params)
	if err != nil || page.State != "pending" || page.Outcome != "idle" || len(page.Messages) != 0 {
		t.Fatalf("pending response=%+v error=%v", page, err)
	}

	f.store.now = func() time.Time { return started.Add(3 * time.Hour) }

	page, err = f.store.await(t.Context(), params)
	if err != nil || page.State != "expired" || page.Outcome != "terminal" || len(page.SystemEvents) != 1 {
		t.Fatalf("expired response=%+v error=%v", page, err)
	}

	assertNextAction(t, success(page).withNextAction("await"), "reopen")
}

func TestAwaitLeadingSystemOnly(t *testing.T) {
	f := newDeliveryFixture(t)
	mustSend(t, f.store, sendReference(f.beta, f.conversation.ID, "First response"))
	mustSend(t, f.store, sendReference(f.beta, f.conversation.ID, "Second response"))

	alpha := awaitParams{conversationParams: conversationParams{
		projectSelection: projectSelection{Project: f.alpha.ID}, ConversationID: f.conversation.ID,
	}}

	page, err := f.store.await(t.Context(), alpha)
	if err != nil || len(page.SystemEvents) != 1 || len(page.Messages) != 2 {
		t.Fatalf("await response=%+v error=%v", page, err)
	}

	again, err := f.store.await(t.Context(), alpha)
	if err != nil || len(again.SystemEvents) != 0 || len(again.Messages) != 2 || page.Messages[0].ID != again.Messages[0].ID {
		t.Fatalf("await response=%+v error=%v", again, err)
	}

	assertAwaitDoesNotSkipInitial(t, f, alpha)
}

func assertAwaitDoesNotSkipInitial(t *testing.T, f deliveryFixture, alpha awaitParams) {
	t.Helper()

	beta := alpha
	beta.Project = f.beta.ID

	page, err := f.store.await(t.Context(), beta)
	if err != nil || len(page.SystemEvents) != 0 || len(page.Messages) != 1 || page.Messages[0].ID != f.conversation.InitialMessage.ID {
		t.Fatalf("await skipped initial request to ack a later notice: %+v error=%v", page, err)
	}
}

func TestAwaitStopWaiter(t *testing.T) {
	f := newDeliveryFixture(t)
	cfg, _ := testService(t, f.store.handle)
	path := *f.alpha.Path
	payload := hookTestPayload("codex", "Stop", path, false)

	code, out, stderr := cliDelivery(t, cfg, path, payload, "hook", "codex", "Stop")
	if code != 0 || len(stderr) != 0 || !strings.Contains(string(out), "run in the background: iris await") {
		t.Fatalf("Stop exit=%d stdout=%s stderr=%s", code, out, stderr)
	}

	sub, err := f.store.events.subscribeFor(f.conversation.ID, f.alpha.ID, inboxConsumer)
	if err != nil {
		t.Fatal(err)
	}

	assertSilentHook(t, cfg, "codex", "Stop", payload)
	f.store.events.remove(sub)
}

func TestAwaitUsageErrorAction(t *testing.T) {
	code, out, stderr := cliDelivery(t, config{}, "/", "", "await", "--json", "--timeout", "0s")
	if code != 2 || len(out) != 0 {
		t.Fatalf("await usage code=%d stdout=%s stderr=%s", code, out, stderr)
	}

	var reply response
	if err := decodeJSON(stderr, &reply); err != nil || reply.OK {
		t.Fatalf("await usage envelope=%s error=%v", stderr, err)
	}

	assertNextAction(t, reply, "none")
}
