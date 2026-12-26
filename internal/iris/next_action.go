package iris

import (
	"encoding/json"
	"slices"
)

type nextAction struct {
	Action string   `json:"action"`
	Argv   []string `json:"argv,omitempty"`
	Reason string   `json:"reason"`
}

func actionCommand(action, reason string, argv ...string) nextAction {
	return nextAction{Action: action, Reason: reason, Argv: argv}
}

func (reply response) withNextAction(operation string) response {
	if !slices.Contains([]string{"call", "join", "send", "reply", "receive", "await", "ack", "close", "inbox"}, operation) {
		return reply
	}

	action := actionCommand("none", "No action applies.")
	if reply.OK {
		action = resultAction(operation, reply.Result)
	} else {
		action = actionCommand("none", "Resolve the reported error before continuing.")
	}

	reply.NextAction = &action

	return reply
}

func resultAction(operation string, data json.RawMessage) nextAction {
	var result struct {
		ConversationID string `json:"conversation_id"`
		ProjectID      string `json:"project_id"`
		State          string `json:"state"`
		ConsumerID     string `json:"consumer_id"`
		Outcome        string `json:"outcome"`
		Messages       []struct {
			ID string `json:"message_id"`
		} `json:"messages"`
		Items []inboxItem `json:"items"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return actionCommand("none", "The response has no usable action.")
	}

	if result.Outcome == "idle" {
		return actionCommand("none", "The daemon poll found no actionable event.")
	}

	id := result.ConversationID

	switch operation {
	case "call", "close":
		return waitAction(result.State, id, result.ProjectID, result.ConsumerID)
	case "join":
		return joinedAction(result.State, id)
	case "send", "reply", "ack":
		return waitAction("", id, result.ProjectID, result.ConsumerID)
	case "receive", "await":
		if len(result.Messages) != 0 {
			return messageAction(id, result.ProjectID, result.ConsumerID, result.Messages[0].ID)
		}

		return waitAction(result.State, id, result.ProjectID, result.ConsumerID)
	case "inbox":
		return inboxAction(result.Items)
	}

	return actionCommand("none", "No action applies.")
}

func joinedAction(state, id string) nextAction {
	if state == "active" && validID(id) {
		return actionCommand("reply", "Handle the initial message and send an authorized reply.", "iris", "send", "--message", "<message>", id)
	}

	return waitAction(state, id, "", "")
}

func inboxAction(items []inboxItem) nextAction {
	if len(items) == 0 {
		return actionCommand("none", "The inbox has no actionable items.")
	}

	return items[0].NextAction
}

func waitAction(state, id, project, consumer string) nextAction {
	switch state {
	case "closed":
		return actionCommand("done", "The conversation has closed.")
	case "expired":
		return actionCommand("reopen", "Start a new conversation if the exchange is still needed.")
	}

	if !validID(id) {
		return actionCommand("none", "No conversation is selected.")
	}

	action := actionCommand("await_reply", "Wait for the next addressed message.")
	if state == "pending" {
		action = actionCommand("wait_for_join", "Wait for the recipient to join and send a message.")
	}

	args, ok := actionScope("await", project, consumer)
	if ok {
		action.Argv = append(args, id)
	}

	return action
}

func messageAction(id, project, consumer, messageID string) nextAction {
	action := actionCommand("ack", "Handle the first delivery, then acknowledge it with the same consumer.")

	args, ok := actionScope("ack", project, consumer)
	if ok && validID(id) && validID(messageID) {
		action.Argv = append(args, "--message-id", messageID, id)
	}

	return action
}

// Custom consumer names are caller input. Leave the command unset when it
// cannot be built exclusively from fixed tokens and generated identifiers.
func actionScope(command, project, consumer string) ([]string, bool) {
	args := []string{"iris", command}
	if validID(project) {
		args = append(args, "--project", project)
	}

	switch consumer {
	case "":
	case "manual", inboxConsumer:
		args = append(args, "--consumer", consumer)
	default:
		return nil, false
	}

	return args, true
}
