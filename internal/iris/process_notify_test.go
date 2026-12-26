//go:build integration

package iris

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProcessDesktopNotifications(t *testing.T) {
	fixture, logPath := notifierFixture(t, true)
	process := fixture.start(t)
	alpha, beta := fixture.projects[0], fixture.projects[1]
	caller := processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	target := processJSON[project](t, fixture, beta, "projects", "register", "--json")
	first := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "secret topic", "--message", "secret body", "--json")

	output := waitForNotifyLog(t, logPath, 4)
	want := "Watch: " + strings.Join(watchCommand(target.ID, first.ID), " ")
	if !strings.Contains(output, "Iris: ") || !strings.Contains(output, "message from alpha") ||
		!strings.Contains(output, want) || strings.Contains(output, "secret") {
		t.Fatalf("notify-send arguments=%q", output)
	}

	processJSON[message](t, fixture, beta, "send", "--message", "coalesced", "--json", first.ID)
	processJSON[conversation](t, fixture, alpha, "close", "--json", first.ID)

	second := processJSON[conversation](t, fixture, beta, "call", "--to", "alpha", "--topic", "second", "--message", "another body", "--json")
	output = waitForNotifyLog(t, logPath, 8)
	if strings.Count(output, "--app-name=Iris") != 2 || !strings.Contains(output, strings.Join(watchCommand(caller.ID, second.ID), " ")) {
		t.Fatalf("coalescing or delivery after notifier failure: %q", output)
	}

	stopProcess(t, process, syscall.SIGTERM)
	if strings.Count(process.stderr.String(), "Iris desktop notification failed") != 1 {
		t.Fatalf("daemon did not log the notification failure once: %q", process.stderr.String())
	}
}

func TestProcessDesktopNotificationsDisabled(t *testing.T) {
	fixture, logPath := notifierFixture(t, false)
	process := fixture.start(t)
	flow := establishProcessHandshake(t, fixture)
	processJSON[conversation](t, fixture, fixture.projects[0], "close", "--json", flow.first.ID)
	stopProcess(t, process, syscall.SIGTERM)

	if _, err := os.Stat(logPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("disabled configuration ran the desktop notifier: %v", err)
	}
}

func notifierFixture(t *testing.T, enabled bool) (processFixture, string) {
	t.Helper()

	fixture := newProcessFixture(t, buildProcessBinary(t))
	root := t.TempDir()
	path := filepath.Join(root, "notify-send")
	logPath := filepath.Join(root, "notices")

	const fake = "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$IRIS_TEST_NOTICE_PATH\"\nexit 1\n"

	if err := os.WriteFile(path, []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}

	fixture.env = append(fixture.env, "PATH="+root, "IRIS_TEST_NOTICE_PATH="+logPath)
	if enabled {
		// The fixture PATH contains only notify-send. Requested multiplexer
		// behavior must leave desktop delivery available without Herdr.
		writeProcessSettings(t, fixture, `{"notifications":{"desktop":true},"multiplexer":{"wake":"always"},"watch":{"auto_open":true}}`)
	}

	return fixture, logPath
}

func waitForNotifyLog(t *testing.T, path string, lines int) string {
	t.Helper()

	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()

	wait := time.NewTicker(10 * time.Millisecond)
	defer wait.Stop()

	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Count(string(data), "\n") >= lines {
			return string(data)
		}

		select {
		case <-deadline.C:
			t.Fatalf("notification log has fewer than %d lines: %q (read error %v)", lines, data, err)
		case <-wait.C:
		}
	}
}
