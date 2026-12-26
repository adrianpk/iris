package iris

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestWatchSnapshotAndScopes(t *testing.T) {
	f := newDeliveryFixture(t)
	first := f.conversation
	second := mustCall(t, f.store, callFixture(t, f.store, f.alpha, f.beta.ID, "direct"))
	watch := watchParams{conversationParams: closeReference(f.alpha, first.ID), History: 1}

	initial := readTestWatch(t, f.store, watch)
	if len(initial.Events) != 1 || initial.Events[0].Message.Sequence != 2 || initial.Done {
		t.Fatalf("single watch tail=%+v", initial)
	}

	all := watchParams{conversationParams: conversationParams{projectSelection: projectSelection{Project: f.beta.ID}}, All: true, History: 1}

	group := readTestWatch(t, f.store, all)
	if len(group.Events) != 1 || group.Events[0].Message.ConversationID != second.ID {
		t.Fatalf("project tail=%+v", group)
	}

	watch.Positions = initial.Positions
	all.Positions = group.Positions

	closed := mustClose(t, f.store, f.alpha, first.ID)
	assertWatchClosure(t, f.store, watch, all, closed)
	assertWatchReadOnly(t, f.store, first)

	everything := readTestWatch(t, f.store, watchParams{Everything: true, History: 20})
	if len(everything.Events) != 6 || everything.Done {
		t.Fatalf("everything should include open and retained history: %+v", everything)
	}
}

func TestWatchPagedHistory(t *testing.T) {
	f := newDeliveryFixture(t)
	for range 55 {
		mustSend(t, f.store, sendReference(f.beta, f.conversation.ID, "History"))
	}

	params := watchParams{
		conversationParams: conversationParams{
			projectSelection: projectSelection{Project: f.alpha.ID}, conversationAlias: conversationAlias{With: f.beta.Alias},
		},
		History: 55,
	}

	first := readTestWatch(t, f.store, params)
	if len(first.Events) != 50 || first.Events[0].Message.Sequence != 3 {
		t.Fatalf("wrong first history page: count=%d", len(first.Events))
	}

	params.Positions = first.Positions

	remaining := readTestWatch(t, f.store, params)
	if len(remaining.Events) != 5 || remaining.Events[0].Message.Sequence != 53 || remaining.Positions[f.conversation.ID] != 57 {
		t.Fatalf("wrong remaining history page: count=%d pos=%v", len(remaining.Events), remaining.Positions)
	}
}

func readTestWatch(t *testing.T, s *store, params watchParams) watchPage {
	t.Helper()

	page, err := s.followWatch(t.Context(), params)
	if err != nil {
		t.Fatal(err)
	}

	return page
}

func assertWatchClosure(t *testing.T, s *store, watch, all watchParams, closed conversation) {
	t.Helper()

	single := readTestWatch(t, s, watch)
	if !single.Done || len(single.Events) != 1 || single.Events[0].Message.Kind != "system" {
		t.Fatalf("terminal page=%+v", single)
	}

	group := readTestWatch(t, s, all)
	if len(group.Events) != 1 || group.Events[0].Message.ConversationID != closed.ID {
		t.Fatalf("project watch lost terminal event: %+v", group)
	}

	all.Positions = group.Positions

	// A conversation that starts and ends between polls still belongs to
	// the live view. A terminal notice already seen must not repeat.
	brief := mustCall(t, s, callFixture(t, s, project{ID: group.ProjectID}, watch.Project, "brief"))
	mustClose(t, s, project{ID: group.ProjectID}, brief.ID)

	next := readTestWatch(t, s, all)
	if next.Done || len(next.Events) != 2 || next.Events[0].Message.ConversationID != brief.ID || next.Events[1].Message.Kind != "system" {
		t.Fatalf("project watch lost an exchange between polls: %+v", next)
	}
}

func assertWatchReadOnly(t *testing.T, s *store, value conversation) {
	t.Helper()

	var count int

	var activity int64
	if err := s.db.QueryRowContext(t.Context(), `SELECT last_activity_at,
 (SELECT count(*) FROM consumer_cursors) FROM conversations WHERE id=?`, value.ID).Scan(&activity, &count); err != nil {
		t.Fatal(err)
	}

	if count != 0 || activity != value.LastActivityAt.UnixMilli() {
		t.Fatalf("watch wrote consumer state or changed activity: count=%d activity=%d", count, activity)
	}
}

func TestChatTranscriptControls(t *testing.T) {
	item := message{
		ConversationID: "conversation", CreatedAt: time.Unix(0, 0), SenderAlias: "beta", Kind: "message", Recipients: []string{"a"},
		Body: "answer\nsecond\x1b[31m\x1b]title\a\r\u009b\u202e",
	}

	event := newChatEvent(item, []participant{{ProjectID: "a", Alias: "alpha"}})

	var output bytes.Buffer
	if err := writeChatEvent(&output, event); err != nil {
		t.Fatal(err)
	}

	const want = "1970-01-01T00:00:00Z beta -> alpha [message] (conversation)\n  answer\n  second\\x1b[31m\\x1b]title\\a\\r\\u009b\\u202e\n\n"

	if output.String() != want || strings.ContainsRune(output.String(), '\x1b') {
		t.Fatalf("chat transcript=%q, want %q", output.String(), want)
	}
}
