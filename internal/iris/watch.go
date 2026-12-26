package iris

import (
	"context"
	"database/sql"
	"time"
)

const maxWatchHistory = 200

type watchParams struct {
	conversationParams
	All         bool             `json:"all,omitempty"`
	Everything  bool             `json:"everything,omitempty"`
	History     int              `json:"history"`
	Positions   map[string]int64 `json:"positions"`
	WaitSeconds int              `json:"wait_seconds,omitempty"`
}

type watchPage struct {
	ProjectID      string           `json:"project_id,omitempty"`
	ConversationID string           `json:"conversation_id,omitempty"`
	Positions      map[string]int64 `json:"positions"`
	Events         []chatEvent      `json:"events"`
	Done           bool             `json:"done"`
}

type watchScope struct {
	conversationID string
	projectID      string
}

func (params watchParams) validate() error {
	if params.History < 0 || params.History > maxWatchHistory || params.WaitSeconds < 0 || params.WaitSeconds > 60 {
		return problem("invalid_request", "watch history must be 0–200 and wait must be 0–60 seconds")
	}

	if params.All || params.Everything {
		return params.validateGroup()
	}

	return params.conversationParams.validate(params.ConversationID)
}

func (params watchParams) validateGroup() error {
	if (params.All && params.Everything) || params.ConversationID != "" || params.With != "" || params.Topic != "" {
		return problem("invalid_request", "watch requires exactly one conversation or watch scope")
	}

	if params.Everything && (params.Project != "" || params.CWD != "") {
		return problem("invalid_request", "watch --everything cannot select a project")
	}

	return nil
}

func (s *store) followWatch(ctx context.Context, params watchParams) (watchPage, error) {
	if err := params.validate(); err != nil {
		return watchPage{}, err
	}

	scope, err := s.resolveWatch(ctx, params)
	if err != nil {
		return watchPage{}, err
	}

	page, err := s.readWatch(ctx, scope, params)
	if err != nil || page.ready() || params.Positions == nil || params.WaitSeconds == 0 {
		return page, err
	}

	return s.waitForWatch(ctx, scope, params)
}

func (s *store) resolveWatch(ctx context.Context, params watchParams) (watchScope, error) {
	if params.Everything {
		return watchScope{}, nil
	}

	plan, err := s.planSelection(ctx, params.projectSelection, false)
	if err != nil {
		return watchScope{}, err
	}

	scope := watchScope{conversationID: params.ConversationID}
	err = s.write(ctx, func(tx *sql.Tx) error {
		selected, err := s.selectProjectTx(ctx, tx, plan)
		if err != nil {
			return err
		}

		scope.projectID = selected.ID
		if params.With != "" {
			scope.conversationID, err = s.selectConversationAlias(ctx, tx, selected.ID, params.conversationAlias)
		}

		return err
	})

	return scope, err
}

func (page watchPage) ready() bool {
	return page.Done || len(page.Events) != 0
}

func (s *store) waitForWatch(ctx context.Context, scope watchScope, params watchParams) (watchPage, error) {
	waiter, err := s.events.subscribe(scope.conversationID, scope.projectID)
	if err != nil {
		return watchPage{}, err
	}
	defer s.events.remove(waiter)

	timer := time.NewTimer(time.Duration(params.WaitSeconds) * time.Second)
	defer timer.Stop()

	for {
		page, err := s.readWatch(ctx, scope, params)
		if err != nil || page.ready() {
			return page, err
		}

		select {
		case <-ctx.Done():
			return watchPage{}, ctx.Err()
		case <-timer.C:
			return s.readWatch(ctx, scope, params)
		case <-waiter.ready:
		}
	}
}

func watchCommand(project, conversation string) []string {
	return []string{"iris", "watch", "--project", project, conversation}
}
