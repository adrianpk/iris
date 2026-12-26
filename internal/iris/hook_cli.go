package iris

import (
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"time"
)

const hookInputLimit = 1 << 20

const hookHelp = "Usage: iris hook claude-code|codex SessionStart|UserPromptSubmit|Stop < EVENT_JSON\n"

type hookInput struct {
	CWD            string `json:"cwd"`
	Event          string `json:"hook_event_name"`
	StopHookActive *bool  `json:"stop_hook_active"`
}

type hookContext struct {
	Event string `json:"hookEventName"`
	Text  string `json:"additionalContext"`
}

type hookOutput struct {
	Context  *hookContext `json:"hookSpecificOutput,omitempty"`
	Decision string       `json:"decision,omitempty"`
	Reason   string       `json:"reason,omitempty"`
}

func (app *App) runHook(ctx context.Context, args []string) {
	if len(args) != 2 || (args[0] != "claude-code" && args[0] != "codex") {
		return
	}

	input, ok := readHookInput(app.stdin, args[1])
	if !ok {
		return
	}

	query, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	summary, _, err := app.requestInbox(query, projectSelection{CWD: input.CWD}, inboxConsumer)
	if err != nil {
		return
	}

	brief := summary.brief()
	if input.Event == "Stop" {
		brief = summary.stopBrief()
	}

	if brief == "" {
		return
	}

	// Hooks intentionally fail open, including when the host closes stdout.
	//nolint:errcheck // Hook transport failures must be silent.
	_ = json.NewEncoder(app.stdout).Encode(input.output(brief))
}

func readHookInput(stdin io.Reader, event string) (hookInput, bool) {
	switch event {
	case "SessionStart", "UserPromptSubmit", "Stop":
	default:
		return hookInput{}, false
	}

	data, err := io.ReadAll(io.LimitReader(stdin, hookInputLimit+1))
	if err != nil || len(data) > hookInputLimit {
		return hookInput{}, false
	}

	var input hookInput
	if err := json.Unmarshal(data, &input); err != nil || input.Event != event || !filepath.IsAbs(input.CWD) {
		return hookInput{}, false
	}

	if event == "Stop" && !input.canContinue() {
		return hookInput{}, false
	}

	return input, true
}

func (input hookInput) canContinue() bool {
	return input.StopHookActive != nil && !*input.StopHookActive
}

func (input hookInput) output(brief string) hookOutput {
	if input.Event == "Stop" {
		return hookOutput{Decision: "block", Reason: brief}
	}

	return hookOutput{Context: &hookContext{Event: input.Event, Text: brief}}
}
