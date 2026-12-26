package iris

import (
	"context"
	"errors"

	"modernc.org/sqlite"
)

func problem(code, message string) *serviceError {
	return &serviceError{Code: code, Message: message}
}

func hasCode(err error, code string) bool {
	var service *serviceError

	return errors.As(err, &service) && service.Code == code
}

func operationResponse(ctx context.Context, value any, err error) response {
	if err == nil {
		return success(value)
	}

	if ctx.Err() != nil {
		return failure("cancelled", "request cancelled", false)
	}

	var service *serviceError
	if errors.As(err, &service) {
		reply := failure(service.Code, service.Message, service.Retryable)
		reply.Error = service

		return reply
	}

	var database *sqlite.Error
	if errors.As(err, &database) && (database.Code()&255 == 5 || database.Code()&255 == 6) {
		return failure("storage_busy", "storage is busy; retry the same request", true)
	}

	return failure("storage_unavailable", "operation could not access service storage", false)
}

func (s *store) handleProjects(ctx context.Context, req request) response {
	switch req.Operation {
	case "projects.register":
		var params projectRegistration
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid registration parameters", false)
		}

		value, err := s.registerProject(ctx, params)

		return operationResponse(ctx, value, err)
	case "projects.rename":
		var params projectRename
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid rename parameters", false)
		}

		value, err := s.renameProject(ctx, params)

		return operationResponse(ctx, value, err)
	case "projects.relocate":
		var params projectRelocation
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid relocation parameters", false)
		}

		value, err := s.relocateProject(ctx, params)

		return operationResponse(ctx, value, err)
	case "projects.list":
		var params projectListParams
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid project list parameters", false)
		}

		value, err := s.listProjects(ctx, params)

		return operationResponse(ctx, value, err)
	}

	return failure("unknown_operation", "unsupported project operation", false)
}

func (s *store) handleCall(ctx context.Context, req request) response {
	var params callParams
	if err := decodeJSON(req.Params, &params); err != nil {
		return failure("invalid_request", "invalid call parameters", false)
	}

	value, err := s.call(ctx, params)

	return operationResponse(ctx, value, err)
}

func (s *store) handleHandshake(ctx context.Context, req request) response {
	switch req.Operation {
	case "call":
		return s.handleCall(ctx, req)
	case "join":
		var params joinParams
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid join parameters", false)
		}

		value, err := s.join(ctx, params)

		return operationResponse(ctx, value, err)
	case "close":
		var params conversationParams
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid close parameters", false)
		}

		value, err := s.closeConversation(ctx, params)

		return operationResponse(ctx, value, err)
	}

	return failure("unknown_operation", "unsupported conversation operation", false)
}

func (s *store) handleSend(ctx context.Context, req request) response {
	var params sendParams
	if err := decodeJSON(req.Params, &params); err != nil {
		return failure("invalid_request", "invalid send parameters", false)
	}

	value, err := s.send(ctx, params)

	return operationResponse(ctx, value, err)
}

func (s *store) handleDelivery(ctx context.Context, req request) response {
	switch req.Operation {
	case "await":
		return typedOperation(ctx, req, s.await)
	case "reply":
		return typedOperation(ctx, req, s.reply)
	case "say":
		return typedOperation(ctx, req, s.say)
	}

	if req.Operation == "receive" {
		var params receiveParams
		if err := decodeJSON(req.Params, &params); err != nil {
			return failure("invalid_request", "invalid receive parameters", false)
		}

		value, err := s.receive(ctx, params)

		return operationResponse(ctx, value, err)
	}

	var params ackParams
	if err := decodeJSON(req.Params, &params); err != nil {
		return failure("invalid_request", "invalid ack parameters", false)
	}

	value, err := s.acknowledge(ctx, params)

	return operationResponse(ctx, value, err)
}
