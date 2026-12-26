package iris

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"
)

const awaitHelp = "Usage: iris await [--project <selector>] [--timeout <duration>] [--consumer <id>] [--json] [--stream] <id>|--with <alias> [--topic <text>]\n"

type awaitOptions struct {
	params     awaitParams
	timeout    time.Duration
	jsonOutput bool
	stream     bool
}

type awaitClient struct {
	options awaitOptions
	last    awaitResult
	events  []message
}

func (app *App) runAwait(ctx context.Context, args []string) int {
	options, err := app.awaitOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		_, err = io.WriteString(app.stdout, awaitHelp)
		if err == nil {
			return 0
		}
	}

	if err != nil {
		return app.commandError(err, append([]string{"await"}, args...))
	}

	code, err := app.waitForEvent(ctx, options)
	if err != nil {
		return app.commandError(err, append([]string{"await"}, args...))
	}

	return code
}

func (app *App) awaitOptions(args []string) (awaitOptions, error) {
	var options awaitOptions

	flags := flag.NewFlagSet("await", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.DurationVar(&options.timeout, "timeout", 30*time.Minute, "total wait duration")
	flags.StringVar(&options.params.ConsumerID, "consumer", inboxConsumer, "consumer identity")
	flags.BoolVar(&options.jsonOutput, "json", false, "emit a JSON envelope")
	flags.BoolVar(&options.stream, "stream", false, "write one JSON line per event")

	project := flags.String("project", "", "explicit project selector")
	options.params.flags(flags, "with")

	// Support the ID before flags as well as the usual flags-first CLI form.
	args = awaitFlagsFirst(args)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options, err
		}

		return options, &usageError{message: err.Error()}
	}

	if options.params.conversationAlias.validate(flags.Arg(0)) != nil || flags.NArg() > 1 || options.timeout < time.Second || options.timeout > 24*time.Hour {
		return options, &usageError{message: "await requires a conversation ID or peer selector and a timeout from 1s through 24h"}
	}

	options.params.ConversationID = flags.Arg(0)

	ref, err := app.selectReference(*project)
	options.params.projectSelection = ref

	return options, err
}

func awaitFlagsFirst(args []string) []string {
	if len(args) > 1 && validID(args[0]) {
		return append(append([]string{}, args[1:]...), args[0])
	}

	return args
}

func (app *App) waitForEvent(ctx context.Context, options awaitOptions) (int, error) {
	budget, cancel := context.WithTimeout(ctx, options.timeout)
	defer cancel()

	wait := awaitClient{options: options, events: []message{}}
	backoff := time.Second

	for budget.Err() == nil {
		page, err := app.awaitPoll(budget, wait.options.params)
		if err != nil {
			if budget.Err() != nil {
				break
			}

			if !retryableAwait(err) {
				return 1, err
			}

			waitRetry(budget, backoff)

			backoff = min(backoff*2, 30*time.Second)

			continue
		}

		backoff = time.Second

		if code, finished, err := wait.acceptPage(app, page); finished || err != nil {
			return code, err
		}

		wait.options.params.WaitMillis = int(maxAwaitPoll.Milliseconds())
		wait.options.params.conversationParams = conversationParams{projectSelection: projectSelection{Project: page.ProjectID}, ConversationID: page.ConversationID}
	}

	if err := ctx.Err(); err != nil {
		return 130, err
	}

	return wait.finish(app, wait.timeoutResult(), 4)
}

func (app *App) awaitPoll(ctx context.Context, params awaitParams) (awaitResult, error) {
	reply, err := app.request(ctx, "await", params)
	if err != nil {
		return awaitResult{}, err
	}

	var page awaitResult
	if err := decodeJSON(reply.Result, &page); err != nil {
		return awaitResult{}, fmt.Errorf("invalid await response: %w", err)
	}

	return page, nil
}

func retryableAwait(err error) bool {
	if hasCode(err, "server_busy") || hasCode(err, "cancelled") {
		return true
	}

	for _, transient := range []error{os.ErrNotExist, io.EOF, io.ErrUnexpectedEOF, syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.EPIPE} {
		if errors.Is(err, transient) {
			return true
		}
	}

	return false
}

func waitRetry(ctx context.Context, delay time.Duration) {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func (wait *awaitClient) acceptPage(app *App, page awaitResult) (int, bool, error) {
	wait.last = page
	wait.events = append(wait.events, page.SystemEvents...)

	switch page.Outcome {
	case "terminal":
		code, err := wait.finish(app, page, 3)

		return code, true, err
	case "messages":
		if wait.options.stream {
			return 0, false, wait.streamMessages(app, page)
		}

		code, err := wait.finish(app, page, 0)

		return code, true, err
	default:
		if wait.options.stream {
			wait.options.params.After = page.After
		}

		return 0, false, nil
	}
}

func (wait *awaitClient) timeoutResult() awaitResult {
	result := wait.last
	result.SchemaVersion = 1
	result.Outcome = "timeout"
	result.ConversationID = wait.options.params.ConversationID
	result.ConsumerID = wait.options.params.ConsumerID
	result.Messages = []message{}

	return result
}
