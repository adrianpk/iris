package iris

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const maxAwaitPoll = 30 * time.Second

type awaitParams struct {
	conversationParams
	ConsumerID string `json:"consumer_id"`
	WaitMillis int    `json:"wait_millis,omitempty"`
	After      int64  `json:"after_sequence,omitempty"`
}

type awaitResult struct {
	SchemaVersion  int       `json:"schema_version"`
	ConversationID string    `json:"conversation_id"`
	ProjectID      string    `json:"project_id"`
	ConsumerID     string    `json:"consumer_id"`
	State          string    `json:"state"`
	TerminalReason string    `json:"terminal_reason,omitempty"`
	Outcome        string    `json:"outcome"`
	Messages       []message `json:"messages"`
	SystemEvents   []message `json:"system_events"`
	After          int64     `json:"after_sequence"`
}

func (s *store) await(ctx context.Context, params awaitParams) (awaitResult, error) {
	if params.ConsumerID == "" {
		params.ConsumerID = inboxConsumer
	}

	ref, err := s.resolveConversation(ctx, params.conversationParams)
	if err != nil {
		return awaitResult{}, err
	}

	params.conversationParams = ref

	if err := params.validate(); err != nil {
		return awaitResult{}, err
	}

	plan, err := s.planSelection(ctx, params.projectSelection, false)
	if err != nil {
		return awaitResult{}, err
	}

	page, err := s.awaitOnce(ctx, params, plan)
	if err != nil || params.WaitMillis == 0 || !page.idle(params.After) {
		return page, err
	}

	return s.waitForAwait(ctx, params, page.ProjectID)
}

func (params awaitParams) validate() error {
	if !validID(params.ConversationID) || !validText(params.ConsumerID, 128) || params.After < 0 {
		return problem("invalid_request", "await requires valid conversation, consumer and delivery position")
	}

	if params.WaitMillis < 0 || params.WaitMillis > int(maxAwaitPoll.Milliseconds()) {
		return problem("invalid_request", "await polling wait is out of range")
	}

	return nil
}

func (page awaitResult) idle(after int64) bool {
	return page.Outcome == "idle" && len(page.SystemEvents) == 0 && page.After <= after
}

func (s *store) waitForAwait(ctx context.Context, params awaitParams, projectID string) (awaitResult, error) {
	waiter, err := s.events.subscribeFor(params.ConversationID, projectID, params.ConsumerID)
	if err != nil {
		return awaitResult{}, err
	}
	defer s.events.remove(waiter)

	timer := time.NewTimer(time.Duration(params.WaitMillis) * time.Millisecond)
	defer timer.Stop()

	plan := selectionPlan{selector: projectID}

	for {
		page, err := s.awaitOnce(ctx, params, plan)
		if err != nil || !page.idle(params.After) {
			return page, err
		}

		select {
		case <-ctx.Done():
			return awaitResult{}, ctx.Err()
		case <-timer.C:
			return s.awaitOnce(ctx, params, plan)
		case <-waiter.ready:
		}
	}
}

func (s *store) awaitOnce(ctx context.Context, params awaitParams, plan selectionPlan) (awaitResult, error) {
	result := awaitResult{
		SchemaVersion: 1, ConversationID: params.ConversationID, ConsumerID: params.ConsumerID,
		Outcome: "idle", Messages: []message{}, SystemEvents: []message{}, After: params.After,
	}

	err := s.write(ctx, func(tx *sql.Tx) error { return s.readAwait(ctx, tx, plan, &result) })
	if err == nil && result.Outcome == "terminal" {
		s.notify(result.ConversationID)
	}

	return result, err
}

func (s *store) readAwait(ctx context.Context, tx *sql.Tx, plan selectionPlan, result *awaitResult) error {
	selected, err := s.selectProjectTx(ctx, tx, plan)
	if err != nil {
		return err
	}

	joined, err := awaitParticipant(ctx, tx, result.ConversationID, selected.ID)
	if err != nil {
		return err
	}

	state, err := s.loadLifecycle(ctx, tx, result.ConversationID)
	if err != nil {
		return err
	}

	if err := s.expireIfDue(ctx, tx, &state); err != nil {
		return err
	}

	result.ProjectID, result.State, result.TerminalReason = selected.ID, state.state, state.reason
	if terminalDelivery(state.state) {
		result.Outcome = "terminal"
	}

	if state.state == "pending" || !joined {
		return nil
	}

	return readAwaitDeliveries(ctx, tx, result)
}

func awaitParticipant(ctx context.Context, tx *sql.Tx, conversationID, projectID string) (bool, error) {
	var joined bool

	err := tx.QueryRowContext(ctx, "SELECT joined_at IS NOT NULL FROM participants WHERE conversation_id=? AND project_id=?", conversationID, projectID).Scan(&joined)
	if errors.Is(err, sql.ErrNoRows) {
		return false, problem("not_participant", "project is not a participant in this conversation")
	}

	return joined, err
}
