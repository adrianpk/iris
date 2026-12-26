package iris

import (
	"encoding/json"
	"slices"
)

// Modes tell the agent who acts next, following Looper's resolution modes.
const (
	modeAuto  = "auto"
	modeHuman = "human"
	modeNone  = "none"
)

// Actions and modes are listed in the root help; tests keep both complete.
var (
	nextActions = []string{"wait_for_join", "await_reply", "reply", "ack", "close", "done", "reopen", "none"}
	actionModes = []string{modeAuto, modeHuman, modeNone}
)

type nextAction struct {
	Action string   `json:"action"`
	Mode   string   `json:"mode"`
	Argv   []string `json:"argv,omitempty"`
	Reason string   `json:"reason"`
}

func actionCommand(action, reason string, argv ...string) nextAction {
	return nextAction{Action: action, Mode: actionMode(action), Reason: reason, Argv: argv}
}

// An action other than done or none is a step the agent can take itself.
func actionMode(action string) string {
	if action == "done" || action == "none" {
		return modeNone
	}

	return modeAuto
}

// ownerAction reports a condition only the owner can resolve. Its argv, when
// present, is the command the owner would run, not one for the agent.
func ownerAction(reason string, argv ...string) nextAction {
	return nextAction{Action: "none", Mode: modeHuman, Reason: reason, Argv: argv}
}

func (reply response) withNextAction(operation string) response {
	if !actionEnvelope(operation, reply.Error) {
		return reply
	}

	action := actionCommand("none", "No action applies.")
	if reply.OK {
		action = resultAction(operation, reply.Result)
	} else {
		action = errorAction(reply.Error)
	}

	reply.NextAction = &action

	return reply
}

func actionEnvelope(operation string, err *serviceError) bool {
	if err != nil && (err.Code == "no_conversation" || err.Code == "ambiguous_conversation") {
		return true
	}

	return slices.Contains([]string{"call", "join", "send", "reply", "receive", "await", "ack", "close", "inbox"}, operation)
}

type actionResult struct {
	ConversationID string `json:"conversation_id"`
	ProjectID      string `json:"project_id"`
	State          string `json:"state"`
	ConsumerID     string `json:"consumer_id"`
	Outcome        string `json:"outcome"`
	TerminalReason string `json:"terminal_reason"`
	Acknowledged   bool   `json:"acknowledged"`
	AckMessageID   string `json:"ack_message_id"`
	Messages       []struct {
		ID string `json:"message_id"`
	} `json:"messages"`
	Items []inboxItem `json:"items"`
}

func resultAction(operation string, data json.RawMessage) nextAction {
	var result actionResult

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
	case "reply":
		return replyAction(id, result.ProjectID, result.ConsumerID, result.TerminalReason, result.AckMessageID, result.Acknowledged)
	case "send", "ack":
		if result.TerminalReason != "" {
			return terminalAction(result.TerminalReason)
		}

		return waitAction("", id, result.ProjectID, result.ConsumerID)
	case "receive", "await":
		return result.deliveryAction()
	case "inbox":
		return inboxAction(result.Items)
	}

	return actionCommand("none", "No action applies.")
}

func (result actionResult) deliveryAction() nextAction {
	if len(result.Messages) != 0 {
		return messageAction(result.ConversationID, result.ProjectID, result.ConsumerID, result.Messages[0].ID)
	}

	if result.TerminalReason != "" {
		return terminalAction(result.TerminalReason)
	}

	return waitAction(result.State, result.ConversationID, result.ProjectID, result.ConsumerID)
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

func terminalAction(reason string) nextAction {
	if reason == "answered" {
		return actionCommand("done", "The requester acknowledged the final answer.")
	}

	return actionCommand("reopen", "Start a new conversation if the exchange is still needed.")
}

func errorAction(err *serviceError) nextAction {
	if err != nil && err.TerminalReason != "" {
		return terminalAction(err.TerminalReason)
	}

	if err != nil && err.Code == "no_conversation" {
		return terminalAction("")
	}

	if err != nil {
		if action, ok := ownerErrorAction(err.Code); ok {
			return action
		}
	}

	return actionCommand("none", "Resolve the reported error before continuing.")
}

func ownerErrorAction(code string) (nextAction, bool) {
	switch code {
	case "project_not_found":
		return ownerAction("Ask the owner to register this project from its root.", "iris", "projects", "register"), true
	case "storage_unavailable":
		return ownerAction("Ask the owner to start the Iris service or check its runtime permissions."), true
	case "schema_mismatch":
		return ownerAction("Ask the owner to install the Iris executable that matches the database."), true
	case "approval_required":
		return ownerAction("Ask the owner to decide the pending approval in the worker's session."), true
	case "worker_uncertain":
		return ownerAction("Ask the owner to inspect the worker's external effects before recovery."), true
	}

	return nextAction{}, false
}

func replyAction(id, project, consumer, reason, target string, acknowledged bool) nextAction {
	if reason != "" {
		return terminalAction(reason)
	}

	if target == "" || acknowledged {
		return waitAction("", id, project, consumer)
	}

	action := actionCommand("ack", "The reply was sent. Process and acknowledge the earlier deliveries in order.")

	args, ok := actionScope("receive", project, consumer)
	if ok && validID(id) {
		action.Argv = append(args, "--wait", "0", id)
	}

	return action
}
