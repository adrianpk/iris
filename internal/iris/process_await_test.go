//go:build integration

package iris

import (
	"bytes"
	"errors"
	"os/exec"
	"slices"
	"syscall"
	"testing"
	"time"
)

type awaitProcessResult struct {
	out, stderr []byte
	err         error
}

func TestProcessAwaitRestart(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	process := fixture.start(t)
	alpha, beta := fixture.projects[0], fixture.projects[1]
	processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	pending := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Await test", "--message", "Question", "--json")

	result := startProcessAwait(t, fixture, pending.ID)
	waitForProcessWaiter(t, fixture, pending.ID, result)
	processJSON[conversation](t, fixture, beta, "join", "--json", pending.InvitationCode)
	waitForProcessWaiter(t, fixture, pending.ID, result)
	stopProcess(t, process, syscall.SIGTERM)

	process = fixture.start(t)
	waitForProcessWaiter(t, fixture, pending.ID, result)
	sent := processJSON[message](t, fixture, beta, "send", "--message", "Answer after restart", "--json", pending.ID)
	page := waitForAwaitResult(t, result)
	if len(page.Messages) != 1 || page.Messages[0].ID != sent.ID || page.Outcome != "messages" {
		t.Fatalf("await after restart=%+v", page)
	}

	stopProcess(t, process, syscall.SIGTERM)
}

func startProcessAwait(t *testing.T, fixture processFixture, id string) <-chan awaitProcessResult {
	t.Helper()

	result := make(chan awaitProcessResult, 1)

	go func() {
		out, stderr, err := fixture.command(t.Context(), fixture.projects[0], "await", "--timeout", "2m", "--json", id)
		result <- awaitProcessResult{out, stderr, err}
	}()

	return result
}

func waitForProcessWaiter(t *testing.T, fixture processFixture, id string, result <-chan awaitProcessResult) {
	t.Helper()

	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()

	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case page := <-result:
			t.Fatalf("await returned before the next message: %s %s %v", page.out, page.stderr, page.err)
		case <-timer.C:
			t.Fatal("await did not register a waiter")
		case <-ticker.C:
			summary := processJSON[inboxSummary](t, fixture, fixture.projects[0], "inbox", "--json")
			if slices.Contains(summary.Waiters, id) {
				return
			}
		}
	}
}

func waitForAwaitResult(t *testing.T, result <-chan awaitProcessResult) awaitResult {
	t.Helper()

	select {
	case value := <-result:
		reply := checkAwaitProcess(t, value, 0)
		return awaitPageFromEnvelope(t, reply)
	case <-time.After(9 * time.Second):
		t.Fatal("await did not finish")
		return awaitResult{}
	}
}

func checkAwaitProcess(t *testing.T, value awaitProcessResult, wantCode int) response {
	t.Helper()

	var actualCode int
	var exit *exec.ExitError
	if errors.As(value.err, &exit) {
		actualCode = exit.ExitCode()
	} else if value.err != nil {
		t.Fatal(value.err)
	}

	if actualCode != wantCode {
		t.Fatalf("await exit=%d, want %d; stdout=%s stderr=%s", actualCode, wantCode, value.out, value.stderr)
	}

	var reply response

	data := value.out
	if wantCode == 1 || wantCode == 2 {
		data = value.stderr
	}

	if err := decodeJSON(data, &reply); err != nil || reply.NextAction == nil {
		t.Fatalf("await envelope=%s error=%v", data, err)
	}

	return reply
}

func awaitPageFromEnvelope(t *testing.T, reply response) awaitResult {
	t.Helper()

	var page awaitResult
	if err := decodeJSON(reply.Result, &page); err != nil {
		t.Fatal(err)
	}

	return page
}

func TestProcessAwaitTimeoutAndStream(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	process := fixture.start(t)
	flow := establishProcessHandshake(t, fixture)
	flow.assertAwaitTimeout(t)
	flow.assertAwaitAuthorization(t)
	flow.assertAwaitStream(t)
	flow.assertAwaitTerminalStream(t)

	stopProcess(t, process, syscall.SIGTERM)
}

func (flow *processHandshake) assertAwaitTimeout(t *testing.T) {
	t.Helper()

	started := time.Now()

	out, stderr, err := flow.fixture.command(t.Context(), flow.fixture.projects[0], "await", flow.first.ID, "--timeout", "2s", "--json")

	elapsed := time.Since(started)
	if elapsed < 2*time.Second || elapsed > 4*time.Second || len(stderr) != 0 {
		t.Fatalf("await duration=%s stderr=%s", elapsed, stderr)
	}

	reply := checkAwaitProcess(t, awaitProcessResult{out, stderr, err}, 4)
	page := awaitPageFromEnvelope(t, reply)
	if page.Outcome != "timeout" || page.State != "active" || len(page.SystemEvents) != 1 || reply.NextAction.Action != "await_reply" {
		t.Fatalf("await timeout=%+v action=%+v", page, reply.NextAction)
	}
}

func (flow *processHandshake) assertAwaitAuthorization(t *testing.T) {
	t.Helper()

	outside := projectDirectory(t, "unrelated")
	processJSON[project](t, flow.fixture, outside, "projects", "register", "--json")

	out, stderr, err := flow.fixture.command(t.Context(), outside, "await", "--timeout", "2s", "--json", flow.first.ID)
	reply := checkAwaitProcess(t, awaitProcessResult{out, stderr, err}, 1)
	if len(out) != 0 || reply.OK || reply.Error.Code != "not_participant" || reply.NextAction.Action != "none" {
		t.Fatalf("await authorization reply=%+v stdout=%s", reply, out)
	}
}

func (flow *processHandshake) assertAwaitStream(t *testing.T) {
	t.Helper()

	for _, body := range []string{"First\nline", "Second"} {
		processJSON[message](t, flow.fixture, flow.fixture.projects[1], "send", "--message", body, "--json", flow.first.ID)
	}

	alpha := flow.fixture.projects[0]
	out, stderr, err := flow.fixture.command(t.Context(), alpha, "await", "--stream", "--timeout", "1s", flow.first.ID)

	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 4 || len(stderr) != 0 {
		t.Fatalf("stream exit=%v stderr=%s", err, stderr)
	}

	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	if len(lines) != 3 {
		t.Fatalf("stream records=%d", len(lines))
	}

	assertStreamEvents(t, lines)

	page := flow.receive(t, 0, inboxConsumer)
	if len(page.Messages) != 2 || page.AckedSequence != 2 {
		t.Fatalf("stream acknowledged a message or missed the join notice: %+v", page)
	}
}

func assertStreamEvents(t *testing.T, lines [][]byte) {
	t.Helper()

	for i, want := range []string{"messages", "messages", "timeout"} {
		var reply response
		if err := decodeJSON(lines[i], &reply); err != nil || reply.NextAction == nil {
			t.Fatalf("stream envelope=%s error=%v", lines[i], err)
		}

		page := awaitPageFromEnvelope(t, reply)
		if page.Outcome != want {
			t.Fatalf("stream event=%s want=%s", page.Outcome, want)
		}

		if want == "messages" && len(page.Messages) != 1 {
			t.Fatalf("stream event message count=%d", len(page.Messages))
		}
	}
}

func (flow *processHandshake) assertAwaitTerminalStream(t *testing.T) {
	t.Helper()

	alpha := flow.fixture.projects[0]
	processJSON[conversation](t, flow.fixture, alpha, "close", "--json", flow.first.ID)

	out, stderr, err := flow.fixture.command(t.Context(), alpha, "await", "--stream", "--timeout", "2s", flow.first.ID)
	reply := checkAwaitProcess(t, awaitProcessResult{out, stderr, err}, 3)
	page := awaitPageFromEnvelope(t, reply)
	if len(stderr) != 0 || page.Outcome != "terminal" || page.State != "closed" || reply.NextAction.Action != "reopen" {
		t.Fatalf("stream terminal result=%+v stderr=%s", page, stderr)
	}
}
