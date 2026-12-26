package iris

import (
	"context"
	"database/sql"
	"log"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const notificationWindow = 10 * time.Second

type notificationSettings struct {
	Desktop bool `json:"desktop"`
}

type desktopNotice struct {
	conversation string
	title        string
	body         string
}

type desktopNotifier struct {
	cancel context.CancelFunc
	done   chan struct{}
	queue  chan desktopNotice

	mu      sync.Mutex
	pending map[*sql.Tx][]desktopNotice
}

func startDesktopNotifier(ctx context.Context, enabled bool) *desktopNotifier {
	if !enabled {
		return nil
	}

	worker, cancel := context.WithCancel(ctx)
	notifier := &desktopNotifier{
		cancel:  cancel,
		done:    make(chan struct{}),
		queue:   make(chan desktopNotice, 64),
		pending: make(map[*sql.Tx][]desktopNotice),
	}

	go notifier.run(worker)

	return notifier
}

func (notifier *desktopNotifier) close() {
	if notifier == nil {
		return
	}

	notifier.cancel()
	<-notifier.done
}

func (notifier *desktopNotifier) run(ctx context.Context) {
	defer close(notifier.done)

	recent := map[string]time.Time{}
	failureLogged := false

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case notice := <-notifier.queue:
			if !desktopNoticeDue(recent, notice.conversation, time.Now()) {
				continue
			}

			err := sendDesktopNotice(ctx, notice)
			if err != nil && ctx.Err() == nil && !failureLogged {
				log.Printf("Iris desktop notification failed; check notify-send and the desktop session bus: %v", err)

				failureLogged = true
			}
		}
	}
}

func desktopNoticeDue(recent map[string]time.Time, id string, now time.Time) bool {
	for conversation, sent := range recent {
		if now.Sub(sent) >= notificationWindow {
			delete(recent, conversation)
		}
	}

	if _, exists := recent[id]; exists {
		return false
	}

	recent[id] = now

	return true
}

func sendDesktopNotice(ctx context.Context, notice desktopNotice) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return exec.CommandContext(ctx, "notify-send", "--app-name=Iris", "--", notice.title, notice.body).Run()
}

func (notifier *desktopNotifier) record(tx *sql.Tx, notice desktopNotice) {
	notifier.mu.Lock()
	defer notifier.mu.Unlock()

	notifier.pending[tx] = append(notifier.pending[tx], notice)
}

func (notifier *desktopNotifier) take(tx *sql.Tx) []desktopNotice {
	if notifier == nil {
		return nil
	}

	notifier.mu.Lock()
	defer notifier.mu.Unlock()

	pending := notifier.pending[tx]
	delete(notifier.pending, tx)

	return pending
}

func (notifier *desktopNotifier) dispatch(notices []desktopNotice) {
	for _, notice := range notices {
		select {
		case notifier.queue <- notice:
		default:
		}
	}
}

func (s *store) recordDesktopNotice(ctx context.Context, tx *sql.Tx, id, kind, from string) {
	if s.desktop == nil {
		return
	}

	participants, err := readParticipants(ctx, tx, id)
	if err != nil || len(participants) != 2 {
		return
	}

	notice, ok := composeDesktopNotice(id, kind, from, participants)
	if ok {
		s.desktop.record(tx, notice)
	}
}

func composeDesktopNotice(id, kind, from string, participants []participant) (desktopNotice, bool) {
	var project string

	for _, p := range participants {
		if p.JoinedAt != nil && (project == "" || p.ProjectID != from) {
			project = p.ProjectID
		}
	}

	if project == "" {
		return desktopNotice{}, false
	}

	label := "Iris: " + escapeTerminal(participants[0].Alias, false) + " ↔ " + escapeTerminal(participants[1].Alias, false)

	event := "Conversation " + kind
	switch {
	case kind == "owner":
		event = "Owner message"
	case from != "":
		event = kind + " from " + escapeTerminal(chatRecipient(from, participants), false)
	}

	return desktopNotice{id, label, event + ". Watch: " + strings.Join(watchCommand(project, id), " ")}, true
}
