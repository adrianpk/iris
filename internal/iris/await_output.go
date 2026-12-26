package iris

import (
	"fmt"
)

func (wait *awaitClient) finish(app *App, page awaitResult, code int) (int, error) {
	page.SystemEvents = wait.events

	envelope := success(page).withNextAction("await")
	if wait.options.stream || wait.options.jsonOutput {
		return code, writeFrame(app.stdout, envelope, maxResponseBytes)
	}

	return code, app.printAwait(page, envelope.NextAction)
}

func (app *App) printAwait(page awaitResult, action *nextAction) error {
	for _, deliveries := range [][]message{page.SystemEvents, page.Messages} {
		for _, value := range deliveries {
			if err := app.printMessage(value); err != nil {
				return err
			}
		}
	}

	_, err := fmt.Fprintf(app.stdout, "Iris: %s (%s) %s\n", page.Outcome, page.State, action.Reason)

	return err
}

func (wait *awaitClient) streamMessages(app *App, page awaitResult) error {
	messages := page.Messages
	for _, value := range messages {
		page.Messages = []message{value}
		page.After = value.Sequence
		page.SystemEvents = wait.events

		if err := writeFrame(app.stdout, success(page).withNextAction("await"), maxResponseBytes); err != nil {
			return err
		}

		wait.events = []message{}
	}

	wait.options.params.After = wait.last.After

	return nil
}
