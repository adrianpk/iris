package iris

import (
	"context"
	"flag"
	"io"
)

const sayHelp = "Usage: iris say [--project <selector>] [--json] --message <text> <id>|--with <alias> [--topic <text>]\n"

func (app *App) runSay(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("say", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var params sayParams
	params.flags(flags, "with")
	flags.StringVar(&params.Body, "message", "", "owner message")

	project := flags.String("project", "", "explicit project selector")
	jsonOutput := flags.Bool("json", false, "emit JSON")

	if err := flags.Parse(awaitFlagsFirst(args)); err != nil {
		return app.flagError(err, sayHelp, flags)
	}

	params.ConversationID = flags.Arg(0)
	if flags.NArg() > 1 || params.validate(params.ConversationID) != nil || params.Body == "" {
		return &usageError{message: "say requires a message and one conversation ID or peer alias"}
	}

	ref, err := app.selectReference(*project)
	if err != nil {
		return err
	}

	params.projectSelection = ref

	reply, err := app.request(ctx, "say", params)
	if err != nil {
		return err
	}

	if *jsonOutput {
		return writeFrame(app.stdout, reply, maxResponseBytes)
	}

	var value message
	if err := decodeJSON(reply.Result, &value); err != nil {
		return unavailable(err)
	}

	return app.printMessage(value)
}
