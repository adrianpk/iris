package iris

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type herdrAdapter struct {
	binary string
	iris   string
	roots  config
}

func (adapter herdrAdapter) agents(ctx context.Context) ([]agentPane, error) {
	var envelope struct {
		Result struct {
			Agents []agentPane `json:"agents"`
		} `json:"result"`
	}

	err := adapter.call(ctx, &envelope, "agent", "list")

	return envelope.Result.Agents, err
}

func (adapter herdrAdapter) prompt(ctx context.Context, pane, text string) error {
	return adapter.call(ctx, nil, "agent", "prompt", pane, text)
}

func (adapter herdrAdapter) openWatch(ctx context.Context, event multiplexerEvent) error {
	if event.project.Path == nil || !validID(event.project.ID) || !validID(event.conversation) {
		return fmt.Errorf("invalid watch scope")
	}

	var envelope struct {
		Result struct {
			Root struct {
				ID string `json:"pane_id"`
			} `json:"root_pane"`
		} `json:"result"`
	}

	err := adapter.call(ctx, &envelope, "tab", "create", "--no-focus", "--cwd", *event.project.Path, "--label", event.title,
		"--env", "XDG_DATA_HOME="+filepath.Dir(adapter.roots.dataRoot),
		"--env", "XDG_CONFIG_HOME="+filepath.Dir(filepath.Dir(adapter.roots.configPath)),
		"--env", "XDG_RUNTIME_DIR="+filepath.Dir(adapter.roots.runtimeRoot))
	if err != nil {
		return err
	}

	if envelope.Result.Root.ID == "" {
		return fmt.Errorf("missing watch pane in Herdr response")
	}

	command := "exec " + shellWord(adapter.iris) + " watch --project " + event.project.ID + " " + event.conversation

	return adapter.call(ctx, nil, "pane", "run", envelope.Result.Root.ID, command)
}

func (adapter herdrAdapter) call(ctx context.Context, result any, argv ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var output bytes.Buffer

	command := exec.CommandContext(ctx, adapter.binary, argv...)
	command.Stdout = &exportSpool{writer: &output, remaining: maxRequestBytes}

	if err := command.Run(); err != nil {
		return err
	}

	if result != nil {
		return json.Unmarshal(output.Bytes(), result)
	}

	return nil
}

func shellWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
