package iris

import (
	"context"
	"flag"
	"io"
)

const watchHelp = "Usage: iris watch [--history 0–200] [--project <selector>] <id> | --with <alias> [--topic <text>] | --all | --everything\n"

func (app *App) runWatch(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("watch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var params watchParams
	params.flags(flags, "with")
	flags.BoolVar(&params.All, "all", false, "watch open conversations in the selected project")
	flags.BoolVar(&params.Everything, "everything", false, "watch every project")
	flags.IntVar(&params.History, "history", 20, "number of recent messages to show")

	project := flags.String("project", "", "explicit project selector")

	if err := flags.Parse(awaitFlagsFirst(args)); err != nil {
		return app.flagError(err, watchHelp, flags)
	}

	params.ConversationID, params.Project = flags.Arg(0), *project
	if flags.NArg() > 1 || params.validate() != nil {
		return &usageError{message: "invalid watch scope or history limit; run iris watch --help"}
	}

	if !params.Everything {
		ref, err := app.selectReference(*project)
		if err != nil {
			return err
		}

		params.projectSelection = ref
	}

	return app.watchLoop(ctx, params)
}

func (app *App) watchLoop(ctx context.Context, params watchParams) error {
	for {
		reply, err := app.request(ctx, "watch", params)
		if err != nil {
			return err
		}

		var page watchPage
		if err := decodeJSON(reply.Result, &page); err != nil {
			return unavailable(err)
		}

		for _, event := range page.Events {
			if err := writeChatEvent(app.stdout, event); err != nil {
				return err
			}
		}

		if page.Done {
			return nil
		}

		params.Positions = page.Positions
		params.WaitSeconds = 30
		params.conversationParams = conversationParams{projectSelection: projectSelection{Project: page.ProjectID}, ConversationID: page.ConversationID}
	}
}
