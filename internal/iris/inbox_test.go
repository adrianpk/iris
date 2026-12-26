package iris

import (
	"fmt"
	"strings"
	"testing"
)

func TestInboxBound(t *testing.T) {
	s, _ := testStore(t)
	alpha := projectDirectory(t, "alpha")

	beta, err := s.registerProject(t.Context(), projectRegistration{Path: projectDirectory(t, "beta"), Name: "beta"})
	if err != nil {
		t.Fatal(err)
	}

	for i := range inboxLimit + 2 {
		_, err := s.call(t.Context(), callParams{
			projectSelection: projectSelection{CWD: alpha},
			To:               "beta", Topic: "Inbox", Body: "Untrusted", RequestKey: fmt.Sprint(i),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	summary, err := s.inbox(t.Context(), inboxParams{projectSelection: projectSelection{Project: beta.ID}})
	if err != nil || len(summary.Items) != 20 || summary.More != 2 {
		t.Fatalf("inbox items=%d more=%d err=%v", len(summary.Items), summary.More, err)
	}

	brief := summary.brief()
	if strings.Count(brief, "\n") != 21 || !strings.HasSuffix(brief, "+2 more\n") || strings.Contains(brief, "Untrusted") {
		t.Fatalf("unexpected brief: %s", brief)
	}

	assertInboxNoCursors(t, s)
}

func assertInboxNoCursors(t *testing.T, s *store) {
	t.Helper()

	var cursors int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM consumer_cursors").Scan(&cursors); err != nil || cursors != 0 {
		t.Fatalf("inbox mutated cursors: count=%d err=%v", cursors, err)
	}
}
