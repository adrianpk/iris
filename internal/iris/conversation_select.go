package iris

import (
	"context"
	"database/sql"
	"errors"
	"flag"
)

type conversationAlias struct {
	With  string `json:"with,omitempty"`
	Topic string `json:"topic,omitempty"`
}

type conversationChoice struct {
	ID      string `json:"conversation_id"`
	Ordinal int64  `json:"pair_ordinal"`
	Topic   string `json:"topic"`
}

func (alias *conversationAlias) flags(flags *flag.FlagSet, name string) {
	flags.StringVar(&alias.With, name, "", "peer alias")
	flags.StringVar(&alias.Topic, "topic", "", "exact topic for alias selection")
}

func (alias conversationAlias) validate(id string) error {
	if alias.With == "" {
		if !validID(id) || alias.Topic != "" {
			return problem("invalid_request", "select a conversation ID or a peer alias with optional topic")
		}

		return nil
	}

	if id != "" || !validAlias(alias.With) || len(alias.Topic) > 256 {
		return problem("invalid_request", "invalid alias selection or combined ID and alias")
	}

	return nil
}

func (s *store) resolveConversation(ctx context.Context, params conversationParams) (conversationParams, error) {
	if err := params.validate(params.ConversationID); err != nil || params.With == "" {
		return params, err
	}

	plan, err := s.planSelection(ctx, params.projectSelection, false)
	if err != nil {
		return params, err
	}

	err = s.write(ctx, func(tx *sql.Tx) error {
		selected, err := s.selectProjectTx(ctx, tx, plan)
		if err != nil {
			return err
		}

		id, err := s.selectConversationAlias(ctx, tx, selected.ID, params.conversationAlias)
		if err == nil {
			params = conversationParams{projectSelection: projectSelection{Project: selected.ID}, ConversationID: id}
		}

		return err
	})

	return params, err
}

func (s *store) selectConversationAlias(ctx context.Context, tx *sql.Tx, selected string, alias conversationAlias) (string, error) {
	choices, err := s.aliasChoices(ctx, tx, selected, alias)
	if err != nil {
		return "", err
	}

	switch len(choices) {
	case 0:
		return "", problem("no_conversation", "no open conversation matches the peer and topic")
	case 1:
		return choices[0].ID, nil
	default:
		return "", &serviceError{Code: "ambiguous_conversation", Message: "multiple open conversations match; select an exact topic or an ID", Candidates: choices}
	}
}

func (s *store) aliasChoices(ctx context.Context, tx *sql.Tx, selected string, alias conversationAlias) (choices []conversationChoice, resultErr error) {
	now := s.now()

	rows, err := tx.QueryContext(ctx, `SELECT c.id,c.pair_ordinal,c.topic
 FROM projects peer JOIN conversations c ON
 ((c.project_low=?1 AND c.project_high=peer.id) OR (c.project_high=?1 AND c.project_low=peer.id))
 LEFT JOIN invitations i ON i.conversation_id=c.id AND c.state='pending'
 WHERE peer.alias=?2 AND (?3='' OR c.topic=?3)
 AND ((c.state='pending' AND i.expires_at>?4) OR (c.state='active' AND c.last_activity_at>?5))
 ORDER BY c.pair_ordinal`, selected, alias.With, alias.Topic, now.UnixMilli(), now.Add(-s.policy.inactivityLifetime()).UnixMilli())
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var choice conversationChoice
		if err := rows.Scan(&choice.ID, &choice.Ordinal, &choice.Topic); err != nil {
			return nil, err
		}

		choices = append(choices, choice)
	}

	return choices, rows.Err()
}
