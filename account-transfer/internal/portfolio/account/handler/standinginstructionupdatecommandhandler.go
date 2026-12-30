package handler

import (
	"context"
	"log/slog"
	"time"
)

type StandingInstructionUpdateService interface {
	Update(ctx context.Context, req StandingInstructionUpdateRequest) (StandingInstructionUpdateResponse, error)
}

type StandingInstructionUpdateCommandHandler struct {
	writeService StandingInstructionUpdateService
	retryPolicy  RetryPolicy
	logger       *slog.Logger
}

func NewStandingInstructionUpdateCommandHandler(
	writeService StandingInstructionUpdateService,
	retryPolicy RetryPolicy,
	logger *slog.Logger,
) *StandingInstructionUpdateCommandHandler {
	if retryPolicy.MaxAttempts <= 0 {
		retryPolicy.MaxAttempts = 1
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &StandingInstructionUpdateCommandHandler{
		writeService: writeService,
		retryPolicy:  retryPolicy,
		logger:       logger,
	}
}

func (h *StandingInstructionUpdateCommandHandler) Handle(
	ctx context.Context,
	command Command[StandingInstructionUpdateRequest],
) (StandingInstructionUpdateResponse, error) {
	var lastErr error

	for attempt := 1; attempt <= h.retryPolicy.MaxAttempts; attempt++ {
		res, err := h.writeService.Update(ctx, command.Payload)
		if err == nil {
			return res, nil
		}
		lastErr = err

		if attempt < h.retryPolicy.MaxAttempts {
			h.logger.WarnContext(ctx, "retrying commandStandingInstructionUpdate",
				slog.Int("attempt", attempt),
				slog.Any("error", err),
			)
			select {
			case <-ctx.Done():
				return h.Fallback(ctx, command, ctx.Err())
			case <-time.After(h.retryPolicy.Backoff):
			}
		}
	}

	return h.Fallback(ctx, command, lastErr)
}

func (h *StandingInstructionUpdateCommandHandler) Fallback(
	_ context.Context,
	_ Command[StandingInstructionUpdateRequest],
	err error,
) (StandingInstructionUpdateResponse, error) {
	var zero StandingInstructionUpdateResponse
	return zero, err
}
