package iris

import (
	"database/sql"
	"testing"
)

// seedLegacyInvitation reproduces a pending invitation from a pre-direct-call
// store, including a recipient that already has a registered path.
func seedLegacyInvitation(t *testing.T, s *store, params callParams) conversation {
	t.Helper()

	params.Mode = "discussion"

	plan, err := s.prepareCall(t.Context(), params)
	if err != nil {
		t.Fatal(err)
	}

	var value conversation

	err = s.write(t.Context(), func(tx *sql.Tx) error {
		creation, err := legacyCallCreation(t, s, tx, plan)
		if err != nil {
			return err
		}

		if err := s.createConversation(t.Context(), tx, &creation); err != nil {
			return err
		}

		if err := createInitialMessage(t.Context(), tx, creation); err != nil {
			return err
		}

		_, err = tx.ExecContext(t.Context(), "INSERT INTO call_requests VALUES (?,?,?,?,?)", creation.initiator.ID, params.RequestKey, plan.legacyDigest, creation.id, creation.now)
		if err != nil {
			return err
		}

		value, err = readConversation(t.Context(), tx, creation.id)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func legacyCallCreation(t *testing.T, s *store, tx *sql.Tx, plan callPlan) (callCreation, error) {
	t.Helper()

	initiator, err := s.selectProjectTx(t.Context(), tx, plan.selection)
	if err != nil {
		return callCreation{}, err
	}

	recipient, err := exactProject(t.Context(), tx, plan.params.To)
	if err != nil {
		return callCreation{}, err
	}

	recipient.Path = nil

	id, err := newID()

	return callCreation{plan: plan, initiator: initiator, recipient: recipient, id: id, now: s.now().UnixMilli()}, err
}
