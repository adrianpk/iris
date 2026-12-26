package iris

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
)

func (app *App) runInbox(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("inbox", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	project := flags.String("project", "", "explicit project selector")
	consumer := flags.String("consumer", inboxConsumer, "consumer identity")
	brief := flags.Bool("brief", false, "show one line per conversation")
	jsonOutput := flags.Bool("json", false, "emit JSON")

	if err := flags.Parse(args); err != nil {
		return app.flagError(err, "Usage: iris inbox [--project <selector>] [--consumer <id>] [--brief|--json]\n", flags)
	}

	if flags.NArg() != 0 || (*brief && *jsonOutput) {
		return &usageError{message: "inbox takes no positional arguments and accepts only one output mode"}
	}

	ref, err := app.selectReference(*project)
	if err != nil {
		return err
	}

	summary, reply, err := app.requestInbox(ctx, ref, *consumer)
	if err != nil {
		return err
	}

	if *jsonOutput {
		return writeFrame(app.stdout, reply, maxResponseBytes)
	}

	_, err = io.WriteString(app.stdout, summary.brief())

	return err
}

func (app *App) requestInbox(ctx context.Context, ref projectSelection, consumer string) (inboxSummary, response, error) {
	var summary inboxSummary

	reply, err := app.request(ctx, "inbox", inboxParams{projectSelection: ref, ConsumerID: consumer})
	if err != nil {
		return summary, response{}, err
	}

	if err := decodeJSON(reply.Result, &summary); err != nil {
		return summary, response{}, unavailable(err)
	}

	return summary, reply, nil
}

func (item inboxItem) brief() string {
	var parts []string
	if item.Messages > 0 {
		parts = append(parts, inboxCount(item.Messages, "message"))
	}

	if item.Statuses > 0 {
		parts = append(parts, inboxCount(item.Statuses, "status update"))
	}

	if item.OwnerMessages > 0 {
		parts = append(parts, inboxCount(item.OwnerMessages, "owner message"))
	}

	if item.Invitation {
		parts = append(parts, "1 invitation")
	}

	if item.TerminalState != "" {
		parts = append(parts, "1 "+item.TerminalState+" notice")
	}

	source := "from " + item.PeerAlias
	if item.OwnerMessages > 0 {
		source = "in conversation with " + item.PeerAlias
	}

	return fmt.Sprintf("Iris: %s %s; run: %s", strings.Join(parts, ", "), source, strings.Join(item.NextAction.Argv, " "))
}

func inboxCount(count int, singular string) string {
	if count == 1 {
		return "1 " + singular
	}

	return fmt.Sprintf("%d %ss", count, singular)
}
