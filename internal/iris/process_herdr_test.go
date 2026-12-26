//go:build integration

package iris

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fakeHerdr = `#!/bin/sh
printf '%s\n' "$*" >> "$IRIS_TEST_HERDR_LOG"
case "$1 $2" in
  'agent list') printf '%s\n' "$IRIS_TEST_HERDR_AGENTS" ;;
  'tab create') printf '%s\n' '{"result":{"root_pane":{"pane_id":"watch-pane"}}}' ;;
  'pane run')
    (
      "$IRIS_TEST_HERDR_TIMEOUT" 7s /bin/sh -c "$4"
      printf 'watch-exit %s\n' "$?" >> "$IRIS_TEST_HERDR_LOG"
    ) </dev/null >"$IRIS_TEST_HERDR_LOG.watch" 2>&1 &
    ;;
esac
`

func TestProcessHerdrSafe(t *testing.T) {
	fixture, log := herdrFixture(t, `{"multiplexer":{"wake":"safe"},"watch":{"auto_open":true}}`)
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	caller := processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	processJSON[project](t, fixture, beta, "projects", "register", "--json")

	value := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Private topic", "--message", "Initial question", "--json")
	started := waitForNotifyLog(t, log, 2)
	want := "pane run watch-pane exec " + shellWord(fixture.binary) + " watch --project " + caller.ID + " " + value.ID

	if !strings.Contains(started, "tab create --no-focus --cwd "+alpha+" --label alpha ↔ beta") || !strings.Contains(started, want) {
		t.Fatalf("watch tab commands: %q", started)
	}

	waitForNotifyLog(t, log+".watch", 2)
	processJSON[conversation](t, fixture, alpha, "close", "--json", value.ID)

	ended := waitForNotifyLog(t, log, 3)
	if strings.Count(ended, "tab create") != 1 || !strings.Contains(ended, "watch-exit 0") || strings.Contains(ended, "agent ") || strings.Contains(ended, "Private topic") {
		t.Fatalf("unexpected safe wake or watch behavior: %q", ended)
	}
}

func TestProcessHerdrAlways(t *testing.T) {
	// The default wake policy submits without a draft guard; no setting is needed.
	fixture, log := herdrFixture(t, `{}`)
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	processJSON[project](t, fixture, beta, "projects", "register", "--json")

	value := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Private topic", "--message", "Private request", "--json")
	waitForNotifyLog(t, log, 2)
	processJSON[message](t, fixture, alpha, "send", "--message", "Private follow-up", "--json", value.ID)

	processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Separate conversation", "--message", "Another private request", "--json")

	output := waitForNotifyLog(t, log, 5)
	prompt := "agent prompt eligible " + wakeLine + "\n"
	want := "agent list\n" + prompt + "agent list\nagent list\n" + prompt
	if output != want {
		t.Fatalf("unexpected Herdr commands: %q", output)
	}
}

func herdrFixture(t *testing.T, settings string) (processFixture, string) {
	t.Helper()

	fixture := newProcessFixture(t, buildProcessBinary(t))
	root := t.TempDir()
	log := filepath.Join(root, "herdr.log")

	if err := os.WriteFile(filepath.Join(root, "herdr"), []byte(fakeHerdr), 0o700); err != nil {
		t.Fatal(err)
	}

	writeProcessSettings(t, fixture, settings)

	agents := map[string]any{"result": map[string]any{"agents": []agentPane{
		{ID: "different-project", Agent: "codex", Status: "idle", ForegroundCWD: fixture.projects[0]},
		{ID: "shell", Status: "idle", ForegroundCWD: fixture.projects[1]},
		{ID: "working", Agent: "codex", Status: "working", ForegroundCWD: fixture.projects[1]},
		{ID: "eligible", Agent: "codex", Status: "idle", ForegroundCWD: fixture.projects[1]},
		{ID: "second-agent", Agent: "claude", Status: "idle", ForegroundCWD: fixture.projects[1]},
	}}}

	payload, err := json.Marshal(agents)
	if err != nil {
		t.Fatal(err)
	}

	timeout, err := exec.LookPath("timeout")
	if err != nil {
		t.Fatal(err)
	}

	fixture.env = append(fixture.env, "PATH="+root, "IRIS_TEST_HERDR_LOG="+log, "IRIS_TEST_HERDR_AGENTS="+string(payload), "IRIS_TEST_HERDR_TIMEOUT="+timeout)

	return fixture, log
}

func writeProcessSettings(t *testing.T, fixture processFixture, settings string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(fixture.config.configPath), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(fixture.config.configPath, []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
}
