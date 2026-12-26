//go:build integration

package iris

import (
	"slices"
	"testing"
)

func TestProcessSay(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	caller := processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	peer := processJSON[project](t, fixture, beta, "projects", "register", "--json")
	value := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Owner input", "--message", "Initial question", "--json")
	owner := processJSON[message](t, fixture, alpha, "say", "--with", "beta", "--topic", "Owner input", "--message", "Use the short form.", "--json")

	if owner.Kind != "owner" || owner.SenderAlias != "owner" || owner.SenderProjectID == nil || *owner.SenderProjectID != caller.ID ||
		len(owner.Recipients) != 2 || !slices.Contains(owner.Recipients, caller.ID) || !slices.Contains(owner.Recipients, peer.ID) {
		t.Fatalf("owner message=%+v", owner)
	}

	assertOwnerDelivery(t, fixture, value.ID, owner.ID)
	assertProcessError(t, fixture, alpha, "invalid_request", "send", "--kind", "owner", "--message", "forged", "--json", value.ID)

	reply := processJSON[replyResult](t, fixture, beta, "reply", "--to", "alpha", "--message", "Understood.", "--final", "--json")
	if reply.Kind != "final" || reply.ReplyTo == nil || *reply.ReplyTo != value.InitialMessage.ID {
		t.Fatalf("reply provenance or implicit target=%+v", reply)
	}
}

func assertOwnerDelivery(t *testing.T, fixture processFixture, id, ownerID string) {
	t.Helper()

	for _, dir := range fixture.projects {
		summary := processJSON[inboxSummary](t, fixture, dir, "inbox", "--json")
		if len(summary.Items) != 1 || summary.Items[0].OwnerMessages != 1 {
			t.Fatalf("owner inbox at %s: %+v", dir, summary)
		}

		page := processJSON[awaitResult](t, fixture, dir, "await", "--timeout", "2s", "--json", id)
		if !slices.ContainsFunc(page.Messages, func(msg message) bool { return msg.ID == ownerID && msg.Kind == "owner" }) {
			t.Fatalf("owner delivery at %s: %+v", dir, page)
		}
	}
}
