package notifsvc

import (
	"context"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

const (
	EventStatusQueued = "QUEUED"
	EventStatusSent   = "SENT"
	EventStatusDLQ    = "DLQ"

	MaxEventRetries = 5
)

type ExternalEventConfigData struct {
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// EventPublisher abstracts Kafka/ActiveMQ/noop external event publishing.
type EventPublisher interface {
	Publish(ctx context.Context, eventType, schema string, payload []byte, idempotencyKey string) error
}

// NextEventRetryState computes exponential backoff and DLQ transition on publish failure.
func NextEventRetryState(currentRetries, maxRetries int, now time.Time) (nextStatus string, nextRetries int, nextRetryAt *time.Time) {
	if maxRetries <= 0 {
		maxRetries = MaxEventRetries
	}
	nextRetries = currentRetries + 1
	if nextRetries >= maxRetries {
		return EventStatusDLQ, nextRetries, nil
	}
	backoff := time.Duration(1<<uint(min(nextRetries, 6))) * 10 * time.Second
	t := now.UTC().Add(backoff)
	return EventStatusQueued, nextRetries, &t
}

type EventService struct {
	store     *postgres.Store
	publisher EventPublisher
}

func NewEventService(store *postgres.Store, publisher EventPublisher) *EventService {
	return &EventService{store: store, publisher: publisher}
}

func (s *EventService) ListConfigs(ctx context.Context, user *security.AuthenticatedUser) ([]ExternalEventConfigData, error) {
	if err := user.ValidateHasReadPermission("EXTERNAL_EVENT_CONFIGURATION"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListExternalEventConfigs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ExternalEventConfigData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ExternalEventConfigData{Type: r.Type, Enabled: r.Enabled})
	}
	return out, nil
}

func (s *EventService) UpdateConfigs(ctx context.Context, user *security.AuthenticatedUser, configs map[string]bool) error {
	if err := user.ValidateHasUpdatePermission("EXTERNAL_EVENT_CONFIGURATION"); err != nil {
		return err
	}
	return s.store.WithTx(ctx, func(q *postgres.Queries) error {
		for k, enabled := range configs {
			t := strings.TrimSpace(k)
			if t == "" {
				continue
			}
			if err := q.UpsertExternalEventConfig(ctx, postgres.UpsertExternalEventConfigParams{
				Type:    t,
				Enabled: enabled,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *EventService) Enqueue(ctx context.Context, eventType, category, schema, idempotencyKey string, payload []byte, aggregateRootID *int64) (int64, error) {
	if strings.TrimSpace(eventType) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return 0, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.event.required", "eventType and idempotencyKey are required.", "idempotencyKey"),
			},
		}
	}
	var agg pgtype.Int8
	if aggregateRootID != nil && *aggregateRootID > 0 {
		agg = pgtype.Int8{Int64: *aggregateRootID, Valid: true}
	}
	id, err := s.store.Query.EnqueueExternalEvent(ctx, postgres.EnqueueExternalEventParams{
		Type:            strings.TrimSpace(eventType),
		Category:        strings.TrimSpace(category),
		Schema:          strings.TrimSpace(schema),
		Data:            payload,
		IdempotencyKey:  strings.TrimSpace(idempotencyKey),
		AggregateRootID: agg,
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *EventService) DispatchPending(ctx context.Context, batchSize int32) (sent int, failed int, err error) {
	if s.publisher == nil {
		return 0, 0, nil
	}
	if batchSize <= 0 || batchSize > 500 {
		batchSize = 100
	}
	rows, err := s.store.Query.ListQueuedExternalEvents(ctx, batchSize)
	if err != nil {
		return 0, 0, err
	}
	now := time.Now().UTC()
	for _, ev := range rows {
		pubErr := s.publisher.Publish(ctx, ev.Type, ev.Schema, ev.Data, ev.IdempotencyKey)
		if pubErr == nil {
			_ = s.store.Query.MarkExternalEventSent(ctx, ev.ID)
			sent++
			continue
		}
		status, retries, nextAt := NextEventRetryState(int(ev.RetryCount), MaxEventRetries, now)
		var nextRetry pgtype.Timestamptz
		if nextAt != nil {
			nextRetry = postgres.Timestamptz(*nextAt)
		}
		_ = s.store.Query.UpdateExternalEventRetry(ctx, postgres.UpdateExternalEventRetryParams{
			ID:           ev.ID,
			Status:       status,
			RetryCount:   int32(retries),
			NextRetryAt:  nextRetry,
			ErrorMessage: postgres.Text(pubErr.Error()),
		})
		failed++
	}
	return sent, failed, nil
}
