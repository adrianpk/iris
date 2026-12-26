package iris

import (
	"context"
	"flag"
	"fmt"
	"io"
)

func (app *App) runHandshake(ctx context.Context, operation string, args []string) error {
	flags := flag.NewFlagSet(operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	selector := flags.String("project", "", "explicit project selector")
	jsonOutput := flags.Bool("json", false, "emit JSON")

	var alias conversationAlias

	operand := "conversation-id or --with <alias> [--topic <text>]"
	if operation == "join" {
		operand = "invitation-code"
	} else {
		alias.flags(flags, "with")
	}

	if err := flags.Parse(args); err != nil {
		return app.flagError(err, fmt.Sprintf("Usage: iris %s [--project <selector>] [--json] <%s>\n", operation, operand), flags)
	}

	if !validHandshakeOperand(operation, flags, alias) {
		return &usageError{message: operation + " requires exactly one " + operand}
	}

	selection, err := app.selectReference(*selector)
	if err != nil {
		return err
	}

	var params any = conversationParams{projectSelection: selection, conversationAlias: alias, ConversationID: flags.Arg(0)}
	if operation == "join" {
		params = joinParams{projectSelection: selection, Code: flags.Arg(0)}
	}

	reply, err := app.request(ctx, operation, params)
	if err != nil {
		return err
	}

	return app.printConversation(reply, *jsonOutput)
}

func validHandshakeOperand(operation string, flags *flag.FlagSet, alias conversationAlias) bool {
	if operation == "join" {
		return flags.NArg() == 1
	}

	return flags.NArg() <= 1 && alias.validate(flags.Arg(0)) == nil
}
