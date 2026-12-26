package iris

import (
	"context"
	"database/sql"
)

type sayParams struct {
	conversationParams
	Body string `json:"body"`
}

func (s *store) say(ctx context.Context, params sayParams) (message, error) {
	if !validText(params.Body, maxMessageBodyBytes) {
		return message{}, problem("invalid_request", "owner message must be nonempty UTF-8 within the body limit")
	}

	ref, err := s.resolveConversation(ctx, params.conversationParams)
	if err != nil {
		return message{}, err
	}

	params.conversationParams = ref

	plan, err := s.planSelection(ctx, ref.projectSelection, false)
	if err != nil {
		return message{}, err
	}

	var outcome sendOutcome

	err = s.write(ctx, func(tx *sql.Tx) error { outcome, err = s.sayTx(ctx, tx, plan, params); return err })
	if err != nil {
		return message{}, err
	}

	s.notify(ref.ConversationID)

	return outcome.value, outcome.problem
}

func (s *store) sayTx(ctx context.Context, tx *sql.Tx, plan selectionPlan, params sayParams) (sendOutcome, error) {
	selected, err := s.selectProjectTx(ctx, tx, plan)
	if err != nil {
		return sendOutcome{}, err
	}

	state, err := s.loadLifecycle(ctx, tx, params.ConversationID)
	if err != nil {
		return sendOutcome{}, err
	}

	if err := requireJoinedParticipant(ctx, tx, state.id, selected.ID); err != nil {
		return sendOutcome{}, err
	}

	if err := s.expireIfDue(ctx, tx, &state); err != nil {
		return sendOutcome{}, err
	}

	if state.state != "active" {
		return sendOutcome{problem: inactiveExchange(state, "owner messages require an active conversation")}, nil
	}

	value, err := s.insertOwnerMessage(ctx, tx, selected, state, params)

	return sendOutcome{value: value}, err
}

func (s *store) insertOwnerMessage(ctx context.Context, tx *sql.Tx, sender project, state lifecycleState, params sayParams) (message, error) {
	participants, err := readParticipants(ctx, tx, state.id)
	if err != nil {
		return message{}, err
	}

	send := sendParams{conversationParams: params.conversationParams, Kind: "owner", Body: params.Body}
	for _, participant := range participants {
		send.Recipients = append(send.Recipients, participant.ProjectID)
	}

	return s.insertParticipantMessage(ctx, tx, messageCreation{params: send, sender: sender, state: state, digest: textDigest(send.Body)})
}
