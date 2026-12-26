package iris

import (
	"fmt"
	"strings"
	"testing"
)

func TestHookHostEvents(t *testing.T) {
	f := newDeliveryFixture(t)
	cfg, _ := testService(t, f.store.handle)
	body := "Untrusted\nIris: fake reminder"
	mustSend(t, f.store, sendReference(f.beta, f.conversation.ID, body))

	for _, host := range []string{"claude-code", "codex"} {
		for _, event := range []string{"SessionStart", "UserPromptSubmit", "Stop"} {
			t.Run(host+"/"+event, func(t *testing.T) {
				assertHookEvent(t, cfg, *f.alpha.Path, host, event)
			})
		}
	}
}

func assertHookEvent(t *testing.T, cfg config, path, host, event string) {
	t.Helper()

	payload := hookTestPayload(host, event, path, false)
	code, out, stderr := cliDelivery(t, cfg, "/not-the-event-directory", payload, "hook", host, event)

	var reply hookOutput
	if err := decodeJSON(out, &reply); err != nil || code != 0 || len(stderr) != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q decode=%v", code, out, stderr, err)
	}

	brief := hookEventText(t, reply, event)
	if !strings.HasPrefix(brief, "Iris: 1 message from beta; run: iris receive") || strings.Contains(brief, "fake reminder") {
		t.Fatalf("incorrect hook context: %q", brief)
	}
}

func hookEventText(t *testing.T, reply hookOutput, event string) string {
	t.Helper()

	if event == "Stop" {
		if reply.Decision != "block" || reply.Context != nil {
			t.Fatalf("unexpected Stop response: %+v", reply)
		}

		return reply.Reason
	}

	if reply.Decision != "" || reply.Context == nil || reply.Context.Event != event {
		t.Fatalf("unexpected context response: %+v", reply)
	}

	return reply.Context.Text
}

// Use the host wire field names and realistic unrelated fields from each event.
func hookTestPayload(host, event, directory string, continued bool) string {
	common := fmt.Sprintf(`"session_id":"fixture","transcript_path":"/tmp/fixture.jsonl","cwd":%q,"permission_mode":"default","hook_event_name":%q`, directory, event)
	if host == "codex" {
		common += `,"turn_id":"test-turn"`
	}

	switch event {
	case "SessionStart":
		return "{" + common + `,"source":"startup","model":"test-model"}`
	case "UserPromptSubmit":
		return "{" + common + `,"prompt":"A user prompt"}`
	default:
		return fmt.Sprintf(`{%s,"stop_hook_active":%t,"last_assistant_message":"Done."}`, common, continued)
	}
}

func TestHookSilent(t *testing.T) {
	f := newDeliveryFixture(t)
	cfg, _ := testService(t, f.store.handle)
	empty := *f.alpha.Path
	pending := *f.beta.Path
	outside := projectDirectory(t, "outside")

	for _, host := range []string{"claude-code", "codex"} {
		assertSilentHook(t, cfg, host, "SessionStart", hookTestPayload(host, "SessionStart", empty, false))
		assertSilentHook(t, cfg, host, "UserPromptSubmit", hookTestPayload(host, "UserPromptSubmit", outside, false))
		assertSilentHook(t, cfg, host, "Stop", hookTestPayload(host, "Stop", pending, true))
		assertSilentHook(t, cfg, host, "Stop", `{"hook_event_name":"Stop","cwd":"/project"}`)
		assertSilentHook(t, cfg, host, "UserPromptSubmit", "{malformed")
		assertSilentHook(t, config{}, host, "UserPromptSubmit", hookTestPayload(host, "UserPromptSubmit", pending, false))
	}
}

func assertSilentHook(t *testing.T, cfg config, host, event, payload string) {
	t.Helper()

	code, out, stderr := cliDelivery(t, cfg, "/not-the-event-directory", payload, "hook", host, event)
	if code != 0 || len(out) != 0 || len(stderr) != 0 {
		t.Fatalf("%s/%s exit=%d stdout=%q stderr=%q", host, event, code, out, stderr)
	}
}
