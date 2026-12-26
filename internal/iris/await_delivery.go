package iris

import (
	"context"
	"database/sql"
)

func readAwaitDeliveries(ctx context.Context, tx *sql.Tx, result *awaitResult) error {
	scope := consumerPosition{ConversationID: result.ConversationID, ProjectID: result.ProjectID, ConsumerID: result.ConsumerID}

	position, err := loadConsumer(ctx, tx, scope)
	if err != nil {
		return err
	}

	if result.After > position.DeliveredSequence {
		return problem("invalid_cursor", "await position is outside delivered history")
	}

	page, err := readDeliveryPage(ctx, tx, position, max(result.After, position.AckedSequence), 50)
	if err != nil {
		return err
	}

	acked := result.collectAwaitEvents(page.Messages, position.AckedSequence)

	delivered := page.DeliveredSequence
	if result.Outcome == "terminal" {
		// Terminal returns do not deliver earlier human messages. Explicit
		// retained delivery remains available to process them before the notice.
		delivered = max(position.DeliveredSequence, acked)
	}

	return writeAwaitPosition(ctx, tx, position, acked, delivered)
}

func (result *awaitResult) collectAwaitEvents(messages []message, acked int64) int64 {
	canAck := result.After <= acked
	for _, value := range messages {
		if result.Outcome == "terminal" && value.Kind != "system" {
			break
		}

		result.After = value.Sequence
		if value.Kind == "system" {
			if canAck {
				result.SystemEvents = append(result.SystemEvents, value)
				acked = value.Sequence
			}

			continue
		}

		canAck = false

		result.Messages = append(result.Messages, value)
		result.Outcome = "messages"
	}

	return acked
}

func writeAwaitPosition(ctx context.Context, tx *sql.Tx, position consumerPosition, acked, delivered int64) error {
	if acked == position.AckedSequence && delivered == position.DeliveredSequence {
		return nil
	}

	_, err := tx.ExecContext(ctx, `UPDATE consumer_cursors SET acked_sequence=?,delivered_sequence=?
 WHERE conversation_id=? AND project_id=? AND consumer_id=?`, acked, delivered, position.ConversationID, position.ProjectID, position.ConsumerID)

	return err
}
