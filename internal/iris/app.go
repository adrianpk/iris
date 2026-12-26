// Package iris implements the local Iris service, CLI, and persistence boundary.
package iris

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

// App owns command dispatch and process-level dependency assembly.
type App struct {
	stdout io.Writer
	stderr io.Writer
	config func() (config, error)
	cwd    func() (string, error)
	stdin  io.Reader
}

// NewApp stores output streams without resolving paths or performing IO.
func NewApp(stdout, stderr io.Writer) *App {
	return &App{stdout: stdout, stderr: stderr, config: defaultConfig, cwd: os.Getwd, stdin: os.Stdin}
}

// runExitCommand runs the commands that choose their own exit code.
func (app *App) runExitCommand(ctx context.Context, args []string) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}

	switch {
	case args[0] == "hook" && len(args) == 2 && helpArgument(args[1]):
		if err := app.writeCommandHelp("hook", hookHelp, nil); err != nil {
			return 1, true
		}

		return 0, true
	case args[0] == "hook":
		app.runHook(ctx, args[1:])

		return 0, true
	case args[0] == "await":
		return app.runAwait(ctx, args[1:]), true
	}

	return 0, false
}

// Run executes one command and returns its process exit code.
func (app *App) Run(ctx context.Context, args []string) int {
	// "iris help COMMAND ..." is the same request as "iris COMMAND ... --help".
	if len(args) > 1 && args[0] == "help" {
		args = append(slices.Clone(args[1:]), "--help")
	}

	if code, ok := app.runExitCommand(ctx, args); ok {
		return code
	}

	if err := ctx.Err(); err != nil {
		return app.commandError(err, args)
	}

	if err := app.run(ctx, args); err != nil {
		return app.commandError(err, args)
	}

	return 0
}

func (app *App) commandError(err error, args []string) int {
	if writeErr := app.reportError(err, args); writeErr != nil {
		return 1
	}

	return exitCode(err)
}

func (app *App) run(ctx context.Context, args []string) error {
	if len(args) == 0 || slices.Contains([]string{"help", "--help", "-h"}, args[0]) {
		_, err := io.WriteString(app.stdout, rootHelpText())

		return err
	}

	if slices.Contains([]string{"conversations", "show", "search"}, args[0]) {
		return app.runHistory(ctx, args[0], args[1:])
	}

	if args[0] == "dump" {
		return app.runDump(ctx, args[1:])
	}

	if args[0] == "prune" {
		return app.runPrune(ctx, args[1:])
	}

	switch args[0] {
	case "say":
		return app.runSay(ctx, args[1:])
	case "watch":
		return app.runWatch(ctx, args[1:])
	case "reply":
		return app.runReply(ctx, args[1:])
	case "bridge":
		return app.runBridge(ctx, args[1:])
	}

	return app.runCommand(ctx, args)
}

func (app *App) runCommand(ctx context.Context, args []string) error {
	switch args[0] {
	case "send":
		return app.runSend(ctx, args[1:])
	case "receive":
		return app.runReceive(ctx, args[1:])
	case "ack":
		return app.runAck(ctx, args[1:])
	case "serve":
		return app.runServe(ctx, args[1:])
	case "join", "close":
		return app.runHandshake(ctx, args[0], args[1:])
	case "call":
		return app.runCall(ctx, args[1:])
	case "projects":
		return app.runProjects(ctx, args[1:])
	case "inbox":
		return app.runInbox(ctx, args[1:])
	case "stats":
		return app.runStats(ctx, args[1:])
	}

	return &usageError{message: fmt.Sprintf("unknown command %q; run iris --help", args[0])}
}

type usageError struct {
	message string
}

func (err *usageError) Error() string {
	return err.message
}

func exitCode(err error) int {
	if errors.Is(err, context.Canceled) {
		return 130
	}

	var usage *usageError
	if errors.As(err, &usage) {
		return 2
	}

	return 1
}
