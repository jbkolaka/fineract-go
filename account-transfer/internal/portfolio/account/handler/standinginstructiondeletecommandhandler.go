package handler

import (
	"context"
	"log/slog"
	"time"
)

type StandingInstructionDeleteService interface {
	Delete(ctx context.Context, req StandingInstructionDeleteRequest) (StandingInstructionDeleteResponse, error)
}

type StandingInstructionDeleteCommandHandler struct {
	writeService StandingInstructionDeleteService
	retryPolicy  RetryPolicy
	logger       *slog.Logger
}

func NewStandingInstructionDeleteCommandHandler(
	writeService StandingInstructionDeleteService,
	retryPolicy RetryPolicy,
	logger *slog.Logger,
) *StandingInstructionDeleteCommandHandler {
	if retryPolicy.MaxAttempts <= 0 {
		retryPolicy.MaxAttempts = 1
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &StandingInstructionDeleteCommandHandler{
		writeService: writeService,
		retryPolicy:  retryPolicy,
		logger:       logger,
	}
}

func (h *StandingInstructionDeleteCommandHandler) Handle(
	ctx context.Context,
	command Command[StandingInstructionDeleteRequest],
) (StandingInstructionDeleteResponse, error) {
	var lastErr error

	for attempt := 1; attempt <= h.retryPolicy.MaxAttempts; attempt++ {
		res, err := h.writeService.Delete(ctx, command.Payload)
		if err == nil {
			return res, nil
		}
		lastErr = err

		if attempt < h.retryPolicy.MaxAttempts {
			h.logger.WarnContext(ctx, "retrying commandStandingInstructionDelete",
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

func (h *StandingInstructionDeleteCommandHandler) Fallback(
	_ context.Context,
	_ Command[StandingInstructionDeleteRequest],
	err error,
) (StandingInstructionDeleteResponse, error) {
	var zero StandingInstructionDeleteResponse
	return zero, err
}
