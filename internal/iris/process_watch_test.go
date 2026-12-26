//go:build integration

package iris

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProcessWatchChat(t *testing.T) {
	fixture := newProcessFixture(t, buildProcessBinary(t))
	fixture.start(t)

	alpha, beta := fixture.projects[0], fixture.projects[1]
	caller := processJSON[project](t, fixture, alpha, "projects", "register", "--json")
	processJSON[project](t, fixture, beta, "projects", "register", "--json")
	value := processJSON[conversation](t, fixture, alpha, "call", "--to", "beta", "--topic", "Live", "--message", "Initial question", "--json")
	if !slices.Equal(value.WatchArgv, []string{"iris", "watch", "--project", caller.ID, value.ID}) {
		t.Fatalf("watch argv=%v", value.WatchArgv)
	}

	live := watchProcessExchange(t, fixture, value)

	dump, stderr, err := fixture.command(t.Context(), alpha, "dump", "--format", "chat", value.ID)
	if err != nil || len(stderr) != 0 || !bytes.Equal(dump, live) {
		t.Fatalf("watch and chat dump differ: live=%q dump=%q stderr=%s err=%v", live, dump, stderr, err)
	}
}

func watchProcessExchange(t *testing.T, fixture processFixture, value conversation) []byte {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)

	command := exec.CommandContext(ctx, fixture.binary, value.WatchArgv[1:]...)
	command.Dir, command.Env = t.TempDir(), fixture.env

	out, err := command.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}

	if err := command.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}

	defer func() {
		cancel()
		if command.ProcessState == nil {
			if err := command.Wait(); err != nil {
				t.Logf("owned watch cleanup: %v", err)
			}
		}
	}()

	var output bytes.Buffer

	scanner := bufio.NewScanner(io.TeeReader(out, &output))
	requireWatchLine(t, scanner, "  Initial question")

	processJSON[message](t, fixture, fixture.projects[1], "send", "--message", "Live answer\x1b[31m", "--json", value.ID)
	requireWatchLine(t, scanner, "  Live answer\\x1b[31m")

	processJSON[conversation](t, fixture, fixture.projects[0], "close", "--json", value.ID)
	requireWatchLine(t, scanner, "  Conversation closed.")
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) != "" {
			t.Fatalf("additional content after terminal event: %q", scanner.Text())
		}
	}

	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	if err := command.Wait(); err != nil {
		t.Fatalf("watch did not exit on terminal event: %v", err)
	}

	return output.Bytes()
}

func requireWatchLine(t *testing.T, scanner *bufio.Scanner, want string) {
	t.Helper()

	for scanner.Scan() {
		if scanner.Text() == want {
			return
		}
	}

	t.Fatalf("watch ended before %q: %v", want, scanner.Err())
}
