//go:build integration

package iris

import (
	"testing"
)

func TestProcessAliasRequest(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	processJSON[project](t, fixture, beta, "projects", "register", "--json")
	request := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Accepted format", "--message", "Which format is accepted?", "--json")
	if request.State != "active" || request.Mode != "request" || request.InvitationCode != "" {
		t.Fatalf("direct call=%+v", request)
	}

	status := processJSON[replyResult](t, fixture, beta, "reply", "--to", "alpha", "--status", "--message", "Checking.", "--json")
	final := processJSON[replyResult](t, fixture, beta, "reply", "--to", "alpha", "--final", "--message", "JSON is accepted.", "--json")
	if status.Kind != "status" || final.Kind != "final" || !final.Acknowledged {
		t.Fatalf("reply kinds and acknowledgment: status=%+v final=%+v", status, final)
	}

	page := processJSON[awaitResult](t, fixture, alpha, "await", "--with", "beta", "--timeout", "2m", "--json")
	if len(page.Messages) != 2 || page.Messages[0].ID != status.ID || page.Messages[1].ID != final.ID {
		t.Fatalf("await page=%+v", page)
	}

	acknowledgeAliasRequest(t, fixture, request.ID, status.ID, final.ID)
}

func acknowledgeAliasRequest(t *testing.T, fixture processFixture, id, statusID, finalID string) {
	t.Helper()

	alpha := fixture.projects[0]
	position := processJSON[consumerPosition](t, fixture, alpha, "ack", "--consumer", inboxConsumer, "--message-id", statusID, "--json", id)
	if position.State != "active" {
		t.Fatalf("status closed the request: %+v", position)
	}

	position = processJSON[consumerPosition](t, fixture, alpha, "ack", "--consumer", inboxConsumer, "--message-id", finalID, "--json", id)
	if position.TerminalReason != "answered" {
		t.Fatalf("request closure=%+v", position)
	}

	for _, dir := range fixture.projects {
		out, stderr, err := fixture.command(t.Context(), dir, "await", "--timeout", "2m", "--json", id)
		reply := checkAwaitProcess(t, awaitProcessResult{out, stderr, err}, 3)
		if reply.NextAction.Action != "done" || awaitPageFromEnvelope(t, reply).TerminalReason != "answered" {
			t.Fatalf("terminal reply=%+v", reply)
		}
	}
}

func TestProcessAliasAmbiguity(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	processJSON[project](t, fixture, beta, "projects", "register", "--json")
	first := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--mode", "discussion", "--topic", "Case", "--message", "First", "--json")
	second := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "case", "--message", "Second", "--json")
	out, stderr, err := fixture.command(t.Context(), beta, "show", "--with", "alpha", "--json")

	var failure response
	if err == nil || len(out) != 0 || decodeJSON(stderr, &failure) != nil || failure.Error == nil || failure.Error.Code != "ambiguous_conversation" {
		t.Fatalf("ambiguous response=%s error=%v", stderr, err)
	}

	assertAliasChoices(t, failure.Error.Candidates, first, second)

	chosen := processJSON[historyShow](t, fixture, beta, "show", "--with", "alpha", "--topic", "Case", "--json")
	if chosen.Conversation.ID != first.ID {
		t.Fatalf("wrong case-sensitive topic match: %+v", chosen.Conversation)
	}

	dumped := processJSON[transcript](t, fixture, beta, "dump", "--with", "alpha", "--topic", "case", "--json")
	if dumped.Conversation.ID != second.ID {
		t.Fatalf("wrong dump match: %+v", dumped.Conversation)
	}

	closed := processJSON[conversation](t, fixture, beta, "close", "--with", "alpha", "--topic", "case", "--json")
	if closed.ID != second.ID || closed.State != "closed" {
		t.Fatalf("wrong close match: %+v", closed)
	}

	assertProcessError(t, fixture, beta, "no_conversation", "await", "--with", "alpha", "--topic", "missing", "--json")
}

func assertAliasChoices(t *testing.T, choices []conversationChoice, first, second conversation) {
	t.Helper()

	if len(choices) != 2 || choices[0].ID != first.ID || choices[1].ID != second.ID || choices[0].Ordinal != first.Ordinal || choices[1].Topic != second.Topic {
		t.Fatalf("missing disambiguation data: %+v", choices)
	}
}
