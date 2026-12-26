package iris

import (
	"context"
	"database/sql"
	"errors"
)

type replyParams struct {
	conversationParams
	ConsumerID string `json:"consumer_id,omitempty"`
	Body       string `json:"body"`
	Kind       string `json:"kind,omitempty"`
	ReplyTo    string `json:"reply_to,omitempty"`
}

type replyResult struct {
	message
	ProjectID      string `json:"project_id"`
	ConsumerID     string `json:"consumer_id"`
	Acknowledged   bool   `json:"acknowledged"`
	AckMessageID   string `json:"ack_message_id"`
	State          string `json:"state,omitempty"`
	TerminalReason string `json:"terminal_reason,omitempty"`
}

func (s *store) reply(ctx context.Context, params replyParams) (replyResult, error) {
	if params.ConsumerID == "" {
		params.ConsumerID = inboxConsumer
	}

	if params.Kind == "" {
		params.Kind = "message"
	}

	if err := params.validate(); err != nil {
		return replyResult{}, err
	}

	ref, err := s.resolveConversation(ctx, params.conversationParams)
	if err != nil {
		return replyResult{}, err
	}

	params.conversationParams = ref

	plan, err := s.planSelection(ctx, ref.projectSelection, false)
	if err != nil {
		return replyResult{}, err
	}

	var result replyResult

	var rejected error

	err = s.write(ctx, func(tx *sql.Tx) error { result, rejected, err = s.replyTx(ctx, tx, plan, params); return err })
	if err != nil {
		return replyResult{}, err
	}

	s.notify(params.ConversationID)

	return result, rejected
}

func (params replyParams) validate() error {
	if !validText(params.Body, maxMessageBodyBytes) || !validText(params.ConsumerID, 128) || !validSendKind(params.Kind) {
		return problem("invalid_request", "reply requires valid content, kind and consumer")
	}

	if params.ReplyTo != "" && !validID(params.ReplyTo) {
		return problem("invalid_request", "reply target must be a message ID")
	}

	return nil
}

func (s *store) replyTx(ctx context.Context, tx *sql.Tx, plan selectionPlan, params replyParams) (replyResult, error, error) {
	selected, err := s.selectProjectTx(ctx, tx, plan)
	if err != nil {
		return replyResult{}, nil, err
	}

	if err := requireJoinedParticipant(ctx, tx, params.ConversationID, selected.ID); err != nil {
		return replyResult{}, nil, err
	}

	position, err := loadConsumer(ctx, tx, consumerPosition{ConversationID: params.ConversationID, ProjectID: selected.ID, ConsumerID: params.ConsumerID})
	if err != nil {
		return replyResult{}, nil, err
	}

	if err := validateFinalSender(ctx, tx, params, selected.ID); err != nil {
		return replyResult{}, nil, err
	}

	target, err := selectReplyInput(ctx, tx, params, position)
	if err != nil {
		cause := s.replyTargetError(ctx, tx, params, selected.ID, err)

		var rejection *serviceError
		if errors.As(cause, &rejection) {
			return replyResult{}, rejection, nil
		}

		return replyResult{}, nil, cause
	}

	key := replyKey(target.ID, params.Kind, params.Body)
	send := sendParams{conversationParams: params.conversationParams, Body: params.Body, Kind: params.Kind, ReplyTo: &target.ID, IdempotencyKey: &key}

	outcome, err := s.sendTx(ctx, tx, send, selected)
	if err != nil || outcome.problem != nil {
		return replyResult{}, outcome.problem, s.replySendError(ctx, tx, selected.ID, params, err)
	}

	result := replyResult{message: outcome.value, ConsumerID: params.ConsumerID, ProjectID: selected.ID, AckMessageID: target.ID}

	err = s.ackReplyTarget(ctx, tx, &result, position, target.Sequence)

	return result, nil, err
}

func replyKey(id, kind, body string) string {
	key := "iris-reply-" + kind + "-" + id
	if kind == "status" {
		key += "-" + textDigest(body)
	}

	return key
}

func (s *store) replyTargetError(ctx context.Context, tx *sql.Tx, params replyParams, sender string, targetErr error) error {
	if !hasCode(targetErr, "no_reply_target") {
		return targetErr
	}

	state, err := s.loadLifecycle(ctx, tx, params.ConversationID)
	if err != nil {
		return err
	}

	if err := s.expireIfDue(ctx, tx, &state); err != nil {
		return err
	}

	if state.reason != "" {
		return inactiveExchange(state, "the conversation has ended")
	}

	if state.mode == "request" && params.Kind != "status" {
		progress, err := readRequestProgress(ctx, tx, state.id)
		if err != nil {
			return err
		}

		if sender != progress.requester && progress.final > progress.followup {
			return requestAnsweredError()
		}
	}

	return targetErr
}

func (s *store) ackReplyTarget(ctx context.Context, tx *sql.Tx, result *replyResult, position consumerPosition, sequence int64) error {
	if sequence > position.AckedSequence {
		ids, err := deliveryMessageIDs(ctx, tx, position, position.AckedSequence, 1)
		if err != nil || len(ids) == 0 || ids[0] != result.AckMessageID {
			return err
		}

		if err := writeAwaitPosition(ctx, tx, position, position.AckedSequence, max(position.DeliveredSequence, sequence)); err != nil {
			return err
		}
	}

	params := ackParams{conversationParams: conversationParams{ConversationID: position.ConversationID}, ConsumerID: position.ConsumerID, MessageID: result.AckMessageID}

	updated, err := s.acknowledgeTx(ctx, tx, params, position.ProjectID)
	if err == nil {
		result.Acknowledged = true
		result.State, result.TerminalReason = updated.State, updated.TerminalReason
	}

	return err
}

type replyTarget struct {
	ID       string
	Sequence int64
}

func findReplyTarget(ctx context.Context, tx *sql.Tx, params replyParams, position consumerPosition) (replyTarget, error) {
	var target replyTarget

	query := `SELECT m.id,m.sequence FROM messages m JOIN message_recipients r ON r.message_id=m.id
 WHERE m.conversation_id=? AND r.project_id=? AND m.sender_project_id<>r.project_id AND m.kind IN ('message','status','final')`
	if params.ReplyTo != "" {
		err := tx.QueryRowContext(ctx, query+" AND m.id=?", position.ConversationID, position.ProjectID, params.ReplyTo).Scan(&target.ID, &target.Sequence)
		if errors.Is(err, sql.ErrNoRows) {
			return target, problem("not_found", "reply target is not a message addressed by this peer")
		}

		return target, err
	}

	err := tx.QueryRowContext(ctx, query+" AND m.sequence>? ORDER BY m.sequence LIMIT 1", position.ConversationID, position.ProjectID, position.AckedSequence).Scan(&target.ID, &target.Sequence)
	if !errors.Is(err, sql.ErrNoRows) {
		return target, err
	}

	return target, problem("no_reply_target", "there is no unacknowledged peer message to reply to")
}

func findReplyRetry(ctx context.Context, tx *sql.Tx, params replyParams, position consumerPosition) (replyTarget, error) {
	var target replyTarget

	err := tx.QueryRowContext(ctx, `SELECT input.id,input.sequence FROM messages sent
 JOIN messages input ON input.conversation_id=sent.conversation_id AND input.id=sent.reply_to
 WHERE sent.conversation_id=? AND sent.sender_project_id=? AND sent.kind=? AND sent.body=?
 AND (sent.idempotency_key=('iris-reply-' || sent.kind || '-' || input.id)
 OR sent.idempotency_key=('iris-reply-status-' || input.id || '-' || ?))
 ORDER BY sent.sequence DESC LIMIT 1`, position.ConversationID, position.ProjectID, params.Kind, params.Body, textDigest(params.Body)).Scan(&target.ID, &target.Sequence)
	if errors.Is(err, sql.ErrNoRows) {
		return target, problem("no_reply_target", "there is no unacknowledged peer message to reply to")
	}

	return target, err
}

func selectReplyInput(ctx context.Context, tx *sql.Tx, params replyParams, position consumerPosition) (replyTarget, error) {
	target, err := findReplyTarget(ctx, tx, params, position)
	if !hasCode(err, "no_reply_target") {
		return target, err
	}

	target, err = findReplyRetry(ctx, tx, params, position)
	if !hasCode(err, "no_reply_target") || params.Kind == "message" {
		return target, err
	}

	return currentRequestInput(ctx, tx, position, err)
}

func currentRequestInput(ctx context.Context, tx *sql.Tx, position consumerPosition, missing error) (replyTarget, error) {
	var target replyTarget

	err := tx.QueryRowContext(ctx, `SELECT m.id,m.sequence FROM conversations c
 JOIN messages initial ON initial.conversation_id=c.id AND initial.sequence=1
 JOIN messages m ON m.conversation_id=c.id AND m.sender_project_id=initial.sender_project_id AND m.kind='message'
 JOIN message_recipients r ON r.message_id=m.id AND r.project_id=?
 WHERE c.id=? AND c.mode='request' AND initial.sender_project_id<>r.project_id
 ORDER BY m.sequence DESC LIMIT 1`, position.ProjectID, position.ConversationID).Scan(&target.ID, &target.Sequence)
	if errors.Is(err, sql.ErrNoRows) {
		return target, missing
	}

	return target, err
}

func validateFinalSender(ctx context.Context, tx *sql.Tx, params replyParams, sender string) error {
	if params.Kind != "final" {
		return nil
	}

	var allowed bool

	err := tx.QueryRowContext(ctx, `SELECT c.mode='request' AND m.sender_project_id<>?
 FROM conversations c JOIN messages m ON m.conversation_id=c.id AND m.sequence=1
 WHERE c.id=?`, sender, params.ConversationID).Scan(&allowed)
	if err == nil && !allowed {
		return problem("invalid_kind", "only a request responder can send a final answer")
	}

	return err
}

func (s *store) replySendError(ctx context.Context, tx *sql.Tx, selected string, params replyParams, err error) error {
	if params.Kind != "final" || !hasCode(err, "idempotency_conflict") {
		return err
	}

	state, stateErr := s.loadLifecycle(ctx, tx, params.ConversationID)
	if stateErr != nil {
		return stateErr
	}

	if state.reason != "" {
		return inactiveExchange(state, "the conversation has ended")
	}

	progress, progressErr := readRequestProgress(ctx, tx, state.id)
	if progressErr != nil {
		return progressErr
	}

	if selected != progress.requester && progress.final > progress.followup {
		return requestAnsweredError()
	}

	return err
}
