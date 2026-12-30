package handler

import (
	"context"
	"log/slog"
	"time"
)

// Command wraps a strongly-typed command payload (mirroring org.apache.fineract.command.core.Command<T>).
type Command[T any] struct {
	ID      string `json:"id,omitempty"`
	Payload T      `json:"payload"`
}

// GenericCommandHandler mirrors Fineract's CommandHandler<Req, Res> interface.
type GenericCommandHandler[Req any, Res any] interface {
	Handle(ctx context.Context, command Command[Req]) (Res, error)
	Fallback(ctx context.Context, command Command[Req], err error) (Res, error)
}

type StandingInstructionCreateService interface {
	Create(ctx context.Context, req StandingInstructionCreationRequest) (StandingInstructionCreateResponse, error)
}

type RetryPolicy struct {
	MaxAttempts int
	Backoff     time.Duration
}

type StandingInstructionCreateCommandHandler struct {
	writeService StandingInstructionCreateService
	retryPolicy  RetryPolicy
	logger       *slog.Logger
}

func NewStandingInstructionCreateCommandHandler(
	writeService StandingInstructionCreateService,
	retryPolicy RetryPolicy,
	logger *slog.Logger,
) *StandingInstructionCreateCommandHandler {
	if retryPolicy.MaxAttempts <= 0 {
		retryPolicy.MaxAttempts = 1
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &StandingInstructionCreateCommandHandler{
		writeService: writeService,
		retryPolicy:  retryPolicy,
		logger:       logger,
	}
}

func (h *StandingInstructionCreateCommandHandler) Handle(
	ctx context.Context,
	command Command[StandingInstructionCreationRequest],
) (StandingInstructionCreateResponse, error) {
	var lastErr error

	for attempt := 1; attempt <= h.retryPolicy.MaxAttempts; attempt++ {
		res, err := h.writeService.Create(ctx, command.Payload)
		if err == nil {
			return res, nil
		}
		lastErr = err

		if attempt < h.retryPolicy.MaxAttempts {
			h.logger.WarnContext(ctx, "retrying commandStandingInstructionCreate",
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

func (h *StandingInstructionCreateCommandHandler) Fallback(
	_ context.Context,
	_ Command[StandingInstructionCreationRequest],
	err error,
) (StandingInstructionCreateResponse, error) {
	var zero StandingInstructionCreateResponse
	return zero, err
}
