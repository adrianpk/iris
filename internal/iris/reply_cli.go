package iris

import (
	"context"
	"flag"
	"io"
)

const replyHelp = "Usage: iris reply [--to <alias> [--topic <text>] | <id>] [--final | --status] [--reply-to <id>] [--consumer <id>] [--message <text> | --file <path>] [--json]\n"

func (app *App) runReply(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("reply", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var params replyParams
	params.flags(flags, "to")
	flags.StringVar(&params.ConsumerID, "consumer", inboxConsumer, "consumer identity")
	flags.StringVar(&params.ReplyTo, "reply-to", "", "explicit message to reply to")

	project := flags.String("project", "", "explicit project selector")
	body := flags.String("message", "", "reply body")
	file := flags.String("file", "", "reply body file")
	final := flags.Bool("final", false, "send a final answer")
	status := flags.Bool("status", false, "send a status update")
	jsonOutput := flags.Bool("json", false, "emit JSON")

	if err := flags.Parse(awaitFlagsFirst(args)); err != nil {
		return app.flagError(err, replyHelp, flags)
	}

	if err := setReplyOperand(flags, &params, *final, *status); err != nil {
		return err
	}

	return app.sendReply(ctx, flags, params, *project, *body, *file, *jsonOutput)
}

func setReplyOperand(flags *flag.FlagSet, params *replyParams, final, status bool) error {
	params.ConversationID = flags.Arg(0)
	if flags.NArg() > 1 || params.conversationAlias.validate(params.ConversationID) != nil || (final && status) {
		return &usageError{message: "reply requires an ID or --to alias, and accepts only one reply kind"}
	}

	switch {
	case final:
		params.Kind = "final"
	case status:
		params.Kind = "status"
	}

	return nil
}

func (app *App) sendReply(ctx context.Context, flags *flag.FlagSet, params replyParams, project, body, file string, jsonOutput bool) error {
	var err error

	params.projectSelection, err = app.selectReference(project)
	if err != nil {
		return err
	}

	params.Body, err = app.messageContent(flags, body, file)
	if err != nil {
		return err
	}

	reply, err := app.request(ctx, "reply", params)
	if err != nil {
		return err
	}

	if jsonOutput {
		return writeFrame(app.stdout, reply, maxResponseBytes)
	}

	var result replyResult
	if err := decodeJSON(reply.Result, &result); err != nil {
		return unavailable(err)
	}

	return app.printMessage(result.message)
}
