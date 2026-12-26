package iris

import (
	"slices"
	"sync"
	"testing"
)

func TestRequestReopensBeforeAcknowledgment(t *testing.T) {
	f := directRequestFixture(t, "")
	first := finalReply(t, f, "First answer")
	params := receiveReference(f.alpha, f.conversation.ID, inboxConsumer)

	assertRequestDeliveries(t, f.store, params, first.ID)

	followup := mustSend(t, f.store, sendReference(f.alpha, f.conversation.ID, "One more question"))

	second := finalReply(t, f, "Second answer")
	if second.ReplyTo == nil || *second.ReplyTo != followup.ID {
		t.Fatalf("fresh final=%+v", second)
	}

	assertRequestDeliveries(t, f.store, params, first.ID, second.ID)

	ack := ackParams{conversationParams: params.conversationParams, ConsumerID: inboxConsumer, MessageID: first.ID}

	before, err := f.store.acknowledge(t.Context(), ack)
	if err != nil || before.State != "active" {
		t.Fatalf("old final closed current request: %+v error=%v", before, err)
	}

	ack.MessageID = second.ID

	after, err := f.store.acknowledge(t.Context(), ack)
	if err != nil || after.TerminalReason != "answered" {
		t.Fatalf("new final acknowledgement=%+v err=%v", after, err)
	}
}

func assertRequestDeliveries(t *testing.T, s *store, params receiveParams, want ...string) {
	t.Helper()

	page, err := s.receive(t.Context(), params)
	if err != nil {
		t.Fatal(err)
	}

	var ids []string

	for _, value := range page.Messages {
		ids = append(ids, value.ID)
	}

	if !slices.Equal(ids, want) {
		t.Fatalf("delivery ids=%v, want %v", ids, want)
	}
}

func TestRequestConcurrentFinalAcknowledgment(t *testing.T) {
	f := directRequestFixture(t, "")
	final := finalReply(t, f, "One answer")
	acks := make([]ackParams, 0, 3)

	for _, consumer := range []string{"agent-one", "agent-two", "agent-three"} {
		ref := receiveReference(f.alpha, f.conversation.ID, consumer)
		if _, err := f.store.receive(t.Context(), ref); err != nil {
			t.Fatal(err)
		}

		acks = append(acks, ackParams{conversationParams: ref.conversationParams, ConsumerID: consumer, MessageID: final.ID})
	}

	var workers sync.WaitGroup
	for _, ack := range acks {
		workers.Go(func() {
			result, err := f.store.acknowledge(t.Context(), ack)
			if err != nil || result.TerminalReason != "answered" {
				t.Errorf("concurrent acknowledgement=%+v error=%v", result, err)
			}
		})
	}

	workers.Wait()
	assertHandshakeRows(t, f.store, f.conversation.ID, "closed", 3, 4)
}

func TestRequestReplyKindsAndOrdering(t *testing.T) {
	f := directRequestFixture(t, "")

	betaRef := closeReference(f.beta, f.conversation.ID)
	for _, body := range []string{"Working", "Still working"} {
		value, err := f.store.reply(t.Context(), replyParams{conversationParams: betaRef, Body: body, Kind: "status"})
		if err != nil || value.Kind != "status" || !value.Acknowledged || value.State != "active" {
			t.Fatalf("status reply=%+v err=%v", value, err)
		}
	}

	final := finalReply(t, f, "Done")
	if final.Kind != "final" || final.State != "active" {
		t.Fatalf("final reply=%+v", final)
	}

	if _, err := f.store.send(t.Context(), sendReference(f.beta, f.conversation.ID, "Unsolicited follow-up")); !hasCode(err, "request_answered") {
		t.Fatalf("responder still able to send: %v", err)
	}

	assertResponderCannotReplyAgain(t, f)

	assertInvalidFinal(t, f.store, closeReference(f.alpha, f.conversation.ID))

	discussion := directRequestFixture(t, "discussion")
	assertInvalidFinal(t, discussion.store, closeReference(discussion.beta, discussion.conversation.ID))
}

func assertResponderCannotReplyAgain(t *testing.T, f deliveryFixture) {
	t.Helper()

	for _, kind := range []string{"message", "final"} {
		_, err := f.store.reply(t.Context(), replyParams{
			conversationParams: closeReference(f.beta, f.conversation.ID), Body: "Another answer", Kind: kind,
		})
		if !hasCode(err, "request_answered") {
			t.Fatalf("second %s after final: %v", kind, err)
		}
	}
}

func assertInvalidFinal(t *testing.T, s *store, ref conversationParams) {
	t.Helper()

	_, err := s.reply(t.Context(), replyParams{conversationParams: ref, Body: "Invalid answer", Kind: "final"})
	if !hasCode(err, "invalid_kind") {
		t.Fatalf("final should be rejected: %v", err)
	}
}

func TestReplyOutOfOrderAndRetry(t *testing.T) {
	f := directRequestFixture(t, "discussion")
	later := mustSend(t, f.store, sendReference(f.alpha, f.conversation.ID, "Second message"))
	params := replyParams{conversationParams: closeReference(f.beta, f.conversation.ID), Body: "Answer second", ReplyTo: later.ID}

	first, err := f.store.reply(t.Context(), params)
	if err != nil || first.Acknowledged {
		t.Fatalf("explicit reply=%+v error=%v", first, err)
	}

	action := success(first).withNextAction("reply").NextAction
	if action.Action != "ack" {
		t.Fatalf("out-of-order next action=%+v", action)
	}

	earlier, err := f.store.reply(t.Context(), replyParams{conversationParams: params.conversationParams, Body: "Answer first"})
	if err != nil || !earlier.Acknowledged || earlier.AckMessageID != f.conversation.InitialMessage.ID {
		t.Fatalf("earliest reply=%+v error=%v", earlier, err)
	}

	retry, err := f.store.reply(t.Context(), params)
	if err != nil || retry.ID != first.ID || !retry.Acknowledged {
		t.Fatalf("reply retry=%+v original=%+v err=%v", retry, first, err)
	}
}

func directRequestFixture(t *testing.T, mode string) deliveryFixture {
	t.Helper()

	s, cfg := testStore(t)
	alpha, beta := registeredProject(t, s, "alpha"), registeredProject(t, s, "beta")
	params := callFixture(t, s, alpha, beta.Alias, "direct")
	params.Mode = mode
	value := mustCall(t, s, params)

	return deliveryFixture{store: s, config: cfg, alpha: alpha, beta: beta, conversation: value}
}

func finalReply(t *testing.T, f deliveryFixture, body string) replyResult {
	t.Helper()

	result, err := f.store.reply(t.Context(), replyParams{
		conversationParams: closeReference(f.beta, f.conversation.ID), Body: body, Kind: "final",
	})
	if err != nil || !result.Acknowledged {
		t.Fatalf("final=%+v err=%v", result, err)
	}

	return result
}
