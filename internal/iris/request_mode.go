package iris

import (
	"context"
	"database/sql"
	"slices"
)

type requestProgress struct {
	requester string
	final     int64
	followup  int64
}

func readRequestProgress(ctx context.Context, tx *sql.Tx, id string) (requestProgress, error) {
	var value requestProgress

	err := tx.QueryRowContext(ctx, `SELECT initial.sender_project_id,
 coalesce((SELECT max(sequence) FROM messages WHERE conversation_id=initial.conversation_id AND kind='final'),0),
 coalesce((SELECT max(sequence) FROM messages WHERE conversation_id=initial.conversation_id
   AND kind='message' AND sender_project_id=initial.sender_project_id
   AND EXISTS (SELECT 1 FROM message_recipients r WHERE r.message_id=messages.id AND r.project_id<>initial.sender_project_id)),0)
 FROM messages initial WHERE initial.conversation_id=? AND initial.sequence=1`, id).
		Scan(&value.requester, &value.final, &value.followup)

	return value, err
}

func checkRequestSend(ctx context.Context, tx *sql.Tx, state lifecycleState, sender string, params sendParams) error {
	if state.mode != "request" {
		if params.Kind == "final" {
			return problem("invalid_kind", "only a request responder can send a final answer")
		}

		return nil
	}

	if params.Kind == "status" {
		return nil
	}

	progress, err := readRequestProgress(ctx, tx, state.id)
	if err != nil {
		return err
	}

	if invalidFinalAddress(params, sender, progress.requester) {
		return problem("invalid_kind", "a final answer must come from the responder and address the requester")
	}

	if sender != progress.requester && progress.final > progress.followup {
		return requestAnsweredError()
	}

	return nil
}

func (s *store) closeAcknowledgedRequest(ctx context.Context, tx *sql.Tx, state *lifecycleState, position consumerPosition) error {
	if state.mode != "request" || state.state != "active" {
		return nil
	}

	progress, err := readRequestProgress(ctx, tx, state.id)
	if err != nil {
		return err
	}

	if position.ProjectID != progress.requester || progress.final <= progress.followup || progress.final != position.AckedSequence {
		return nil
	}

	return s.finishWithReason(ctx, tx, state, "closed", "answered")
}

func requestAnsweredError() *serviceError {
	return problem("request_answered", "wait for the requester to acknowledge the final answer or send a follow-up")
}

func inactiveExchange(state lifecycleState, message string) *serviceError {
	return &serviceError{Code: "conversation_inactive", Message: message, TerminalReason: state.reason}
}

func invalidFinalAddress(params sendParams, sender, requester string) bool {
	return params.Kind == "final" && (sender == requester || !slices.Equal(params.Recipients, []string{requester}))
}
