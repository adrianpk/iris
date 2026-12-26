package iris

import (
	"database/sql"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDesktopNoticesCommitOnly(t *testing.T) {
	f := newDeliveryFixture(t)
	notifier := &desktopNotifier{queue: make(chan desktopNotice, 8), pending: make(map[*sql.Tx][]desktopNotice)}
	f.store.desktop = notifier
	rolledBack := errors.New("test rollback")

	err := f.store.write(t.Context(), func(tx *sql.Tx) error {
		f.store.recordDesktopNotice(t.Context(), tx, f.conversation.ID, "message", f.alpha.ID)

		return rolledBack
	})
	if !errors.Is(err, rolledBack) || len(notifier.queue) != 0 || len(notifier.pending) != 0 {
		t.Fatalf("rollback leaked notice: err=%v queued=%d pending=%d", err, len(notifier.queue), len(notifier.pending))
	}

	mustSend(t, f.store, sendReference(f.beta, f.conversation.ID, "must not appear"))
	mustClose(t, f.store, f.alpha, f.conversation.ID)

	if len(notifier.queue) != 2 {
		t.Fatalf("expected message and terminal events, got %d", len(notifier.queue))
	}

	first, second := <-notifier.queue, <-notifier.queue

	aliasesAndKind := strings.HasPrefix(first.body, "message from beta.") && strings.HasPrefix(second.body, "Conversation closed.")
	watchHint := "iris watch --project " + f.alpha.ID + " " + f.conversation.ID

	if !aliasesAndKind || !strings.Contains(first.body, watchHint) || strings.Contains(first.body, "must not appear") {
		t.Fatalf("unexpected notice text: %q, %q", first.body, second.body)
	}
}

func TestDesktopCoalescingWindow(t *testing.T) {
	recent := map[string]time.Time{}
	now := time.Unix(0, 0)

	if !desktopNoticeDue(recent, "first", now) || desktopNoticeDue(recent, "first", now.Add(9*time.Second)) {
		t.Fatal("duplicate inside coalescing window")
	}

	if !desktopNoticeDue(recent, "second", now.Add(time.Second)) || !desktopNoticeDue(recent, "first", now.Add(10*time.Second)) {
		t.Fatal("suppressed a different conversation or a new window")
	}
}

func TestMissingDesktopNotifier(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	err := sendDesktopNotice(t.Context(), desktopNotice{title: "Iris", body: "A test notice"})
	if !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("missing notifier error=%v", err)
	}
}
