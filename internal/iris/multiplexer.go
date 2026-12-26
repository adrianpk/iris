package iris

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"
)

const wakeAlways = "always"

type multiplexerSettings struct {
	Wake string `json:"wake"`
}

type watchSettings struct {
	AutoOpen bool `json:"auto_open"`
}

type multiplexerAdapter interface {
	agents(context.Context) ([]agentPane, error)
	prompt(context.Context, string, string) error
	openWatch(context.Context, multiplexerEvent) error
}

type agentPane struct {
	ID            string `json:"pane_id"`
	Agent         string `json:"agent"`
	Status        string `json:"agent_status"`
	ForegroundCWD string `json:"foreground_cwd"`
}

type multiplexerEvent struct {
	conversation string
	recipients   []string
	title        string
	project      project
}

type multiplexerWorker struct {
	adapter multiplexerAdapter
	wake    bool
	auto    bool
	cancel  context.CancelFunc
	done    chan struct{}
	queue   chan multiplexerEvent

	mu      sync.Mutex
	pending map[*sql.Tx][]multiplexerEvent
}

func (settings multiplexerSettings) validate() error {
	switch settings.Wake {
	case "safe", "off", wakeAlways:
		return nil
	default:
		return fmt.Errorf("multiplexer.wake must be safe, off or always")
	}
}

func (s *store) startMultiplexer(ctx context.Context, cfg config) *multiplexerWorker {
	wake := cfg.settings.Multiplexer.Wake == wakeAlways
	auto := cfg.settings.Watch.AutoOpen

	if !wake && !auto {
		return nil
	}

	herdr, err := exec.LookPath("herdr")
	if err != nil {
		return nil
	}

	iris, err := os.Executable()
	if err != nil {
		return nil
	}

	worker, cancel := context.WithCancel(ctx)
	result := &multiplexerWorker{
		adapter: herdrAdapter{binary: herdr, iris: iris, roots: cfg},
		wake:    wake, auto: auto, cancel: cancel, done: make(chan struct{}),
		queue: make(chan multiplexerEvent, 64), pending: make(map[*sql.Tx][]multiplexerEvent),
	}

	go result.run(worker, s)

	return result
}

func (worker *multiplexerWorker) close() {
	if worker == nil {
		return
	}

	worker.cancel()
	<-worker.done
}

func (worker *multiplexerWorker) run(ctx context.Context, s *store) {
	defer close(worker.done)

	recent := map[wakeTarget]time.Time{}

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case event := <-worker.queue:
			worker.process(ctx, s, event, recent)
		}
	}
}

type wakeTarget struct{ conversation, project string }

func (worker *multiplexerWorker) process(ctx context.Context, s *store, event multiplexerEvent, recent map[wakeTarget]time.Time) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	if event.title != "" {
		// Multiplexer effects are best effort after SQLite commits.
		if err := worker.adapter.openWatch(ctx, event); err != nil && ctx.Err() == nil {
			log.Printf("Iris could not open a Herdr watch tab: %v", err)
		}

		return
	}

	worker.wakeRecipients(ctx, s, event, recent)
}

func (worker *multiplexerWorker) wakeRecipients(ctx context.Context, s *store, event multiplexerEvent, recent map[wakeTarget]time.Time) {
	now := time.Now()
	for key, timestamp := range recent {
		if now.Sub(timestamp) >= 30*time.Second {
			delete(recent, key)
		}
	}

	panes, err := worker.adapter.agents(ctx)
	if err != nil {
		return
	}

	for _, pane := range panes {
		worker.wakePane(ctx, s, event, pane, recent, now)
	}
}

const wakeLine = "Iris: check for conversation updates. Run iris inbox --brief."

func (worker *multiplexerWorker) wakePane(ctx context.Context, s *store, event multiplexerEvent, pane agentPane, recent map[wakeTarget]time.Time, now time.Time) {
	if pane.ID == "" || pane.Agent == "" || (pane.Status != "idle" && pane.Status != "done") {
		return
	}

	cwd, err := canonicalDirectory(pane.ForegroundCWD)
	if err != nil {
		return
	}

	selected, err := nearestProject(ctx, s.db, cwd)
	if err != nil || !event.addressedTo(selected.ID) {
		return
	}

	key := wakeTarget{event.conversation, selected.ID}
	if _, used := recent[key]; used {
		return
	}

	// Do not retry an uncertain submission or prompt a second agent in this
	// project immediately. The first command might already have typed.
	recent[key] = now

	if err := worker.adapter.prompt(ctx, pane.ID, wakeLine); err != nil {
		log.Printf("Iris could not submit a Herdr wake prompt: %v", err)
	}
}

func (event multiplexerEvent) addressedTo(id string) bool {
	for _, recipient := range event.recipients {
		if id == recipient {
			return true
		}
	}

	return false
}

func (worker *multiplexerWorker) record(tx *sql.Tx, event multiplexerEvent) {
	worker.mu.Lock()
	defer worker.mu.Unlock()

	worker.pending[tx] = append(worker.pending[tx], event)
}

func (worker *multiplexerWorker) take(tx *sql.Tx) []multiplexerEvent {
	if worker == nil {
		return nil
	}

	worker.mu.Lock()
	defer worker.mu.Unlock()

	events := worker.pending[tx]
	delete(worker.pending, tx)

	return events
}

func (worker *multiplexerWorker) dispatch(events []multiplexerEvent) {
	for _, event := range events {
		select {
		case worker.queue <- event:
		default:
		}
	}
}

func (s *store) recordPaneWake(tx *sql.Tx, id string, recipients []string) {
	if s.multiplexer != nil && s.multiplexer.wake {
		s.multiplexer.record(tx, multiplexerEvent{conversation: id, recipients: recipients})
	}
}

func (s *store) recordWatchTab(tx *sql.Tx, creation callCreation) {
	if s.multiplexer == nil || !s.multiplexer.auto {
		return
	}

	first, second := creation.initiator.Alias, creation.recipient.Alias
	if first > second {
		first, second = second, first
	}

	s.multiplexer.record(tx, multiplexerEvent{conversation: creation.id, title: first + " ↔ " + second, project: creation.initiator})
}
