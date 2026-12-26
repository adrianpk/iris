package iris

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"slices"
)

const rootHelp = `Usage: iris <command> [options]

Commands:
  serve                       Run the private local service
  bridge                      Start, inspect or stop a conversation worker
  send <id>                   Persist an ordered message or status
  reply                       Respond to a peer by alias or conversation ID
  say                         Post a labeled owner message to both participants
  receive <id>                Read or wait for addressed messages
  inbox                       Summarize actionable Iris items
  await <id>                  Wait for actionable Iris events
  hook HOST EVENT             Surface actionable items to an agent host
  ack <id>                    Acknowledge processing for one consumer
  call                        Invite a project with an initial request
  join <code>                 Accept an invitation and read the initial request
  close <id>                  Close a conversation without deleting history
  conversations               List visible retained conversations
  search                      Find history by literal text, pair and dates
  watch                       Follow conversations without consuming messages
  show <id>                   Inspect metadata and bounded messages
  dump <id>                   Export a complete text or JSON transcript
  prune                       Preview or confirm retention-eligible deletion
  projects                    Register and inspect project identities
  stats [--project <selector>|--all-projects] [--json] Inspect storage counts
  help                        Show command help

The service uses XDG data/config/runtime roots. No network listener is opened.
`

func (app *App) runServe(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	if err := flags.Parse(args); err != nil {
		return app.flagError(err, "Usage: iris serve\n")
	}

	if flags.NArg() != 0 {
		return &usageError{message: "serve accepts no positional arguments"}
	}

	cfg, err := app.config()
	if err != nil {
		return fmt.Errorf("%w: %w", &serviceError{Code: "invalid_request", Message: "invalid Iris configuration"}, err)
	}

	err = serveConfigured(ctx, cfg)

	var service *serviceError
	if errors.As(err, &service) && service.cause != nil {
		return fmt.Errorf("%w: %w", err, service.cause)
	}

	return err
}

func serveConfigured(ctx context.Context, cfg config) (resultErr error) {
	lock, err := acquireRuntime(cfg)
	if err != nil {
		return unavailable(err)
	}
	defer func() { resultErr = errors.Join(resultErr, lock.Close()) }()

	s, err := openStore(ctx, cfg)
	if err != nil {
		return storageFailure(err)
	}

	defer func() { resultErr = errors.Join(resultErr, s.close()) }()

	s.desktop = startDesktopNotifier(ctx, cfg.settings.Notifications.Desktop)
	defer s.desktop.close()

	s.multiplexer = s.startMultiplexer(ctx, cfg)
	defer s.multiplexer.close()

	if err := s.reconcile(ctx); err != nil {
		return storageFailure(err)
	}

	listener, err := listenService(cfg.socket)
	if err != nil {
		return unavailable(err)
	}

	defer func() {
		if err := listener.Close(); !errors.Is(err, net.ErrClosed) {
			resultErr = errors.Join(resultErr, err)
		}
	}()

	return serveWithMaintenance(ctx, cfg, s, listener)
}

func (app *App) flagError(err error, help string) error {
	if errors.Is(err, flag.ErrHelp) {
		_, writeErr := io.WriteString(app.stdout, help)

		return writeErr
	}

	return &usageError{message: err.Error()}
}

func (app *App) runStats(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("stats", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	all := flags.Bool("all-projects", false, "inspect all projects")
	selected := flags.String("project", "", "explicit project selector")

	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		return app.flagError(err, "Usage: iris stats [--project <selector>|--all-projects] [--json]\n")
	}

	if flags.NArg() != 0 || (*all && *selected != "") {
		return &usageError{message: "stats accepts a project selector or all-projects scope and no positional arguments"}
	}

	ref := projectSelection{Project: *selected}

	var err error
	if !*all {
		ref, err = app.selectReference(*selected)
	}

	if err != nil {
		return err
	}

	reply, err := app.request(ctx, "stats", statsParams{projectSelection: ref, AllProjects: *all})
	if err != nil {
		return err
	}

	if *jsonOutput {
		return writeFrame(app.stdout, reply, maxResponseBytes)
	}

	var result statistics
	if err := decodeJSON(reply.Result, &result); err != nil {
		return unavailable(err)
	}

	return app.printStatistics(result)
}

func (app *App) reportError(err error, args []string) error {
	if !jsonErrors(args) {
		return app.printCommandError(err)
	}

	var service *serviceError
	if !errors.As(err, &service) {
		service = &serviceError{Code: "invalid_request", Message: err.Error()}
	}

	reply := failure(service.Code, service.Message, service.Retryable)
	reply.Error = service
	reply = reply.withNextAction(args[0])

	return writeFrame(app.stderr, reply, maxResponseBytes)
}

func (app *App) printCommandError(err error) error {
	if _, writeErr := fmt.Fprintln(app.stderr, err); writeErr != nil {
		return writeErr
	}

	var service *serviceError
	if !errors.As(err, &service) {
		return nil
	}

	for _, candidate := range service.Candidates {
		if _, writeErr := fmt.Fprintf(app.stderr, "  %s #%d %q\n", candidate.ID, candidate.Ordinal, candidate.Topic); writeErr != nil {
			return writeErr
		}
	}

	return nil
}

func jsonErrors(args []string) bool {
	if len(args) == 0 {
		return false
	}

	return slices.Contains(args, "--json") || slices.Contains(args, "--json=true") ||
		(args[0] == "await" && (slices.Contains(args, "--stream") || slices.Contains(args, "--stream=true")))
}

func storageFailure(err error) *serviceError {
	if errors.Is(err, errSchemaMismatch) {
		return &serviceError{Code: "schema_mismatch", Message: "database schema does not match this executable", cause: err}
	}

	return &serviceError{Code: "storage_unavailable", Message: "cannot initialize private SQLite storage", cause: err}
}
