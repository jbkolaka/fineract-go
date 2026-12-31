package auditing

import (
	"context"
	"reflect"
	"strings"
	"time"
)

// CustomAuditingHandler marks entities as created or modified with the
// appropriate audit timestamps.
//
// In Java this extends Spring Data's AuditingHandler and overrides markCreated
// and markModified to select the DateTimeProvider per entity (local vs UTC
// timestamps). Go has no Spring Data AuditingHandler; this becomes a plain
// struct with MarkCreated/MarkModified methods that set the audit fields.
type CustomAuditingHandler struct {
	auditorAware AuditorAware
}

func NewCustomAuditingHandler(auditorAware AuditorAware) *CustomAuditingHandler {
	return &CustomAuditingHandler{auditorAware: auditorAware}
}

// AuditorAware provides the current auditor.
type AuditorAware interface {
	GetCurrentAuditor() (interface{}, error)
}

// MarkCreated marks the given entity as created (sets CreatedBy/CreatedOn).
//
// In Java this is annotated with @Override and the return type is the entity T.
// In Go this sets the audit fields on the entity (via an AuditMetadata
// interface) and returns the entity.
func (h *CustomAuditingHandler) MarkCreated(ctx context.Context, source AuditMetadata) (AuditMetadata, error) {
	if source == nil {
		return nil, errNilSource
	}
	provider := fetchDateTimeProvider(source)
	previous := DateTimeProviderFromContext(ctx)
	nextCtx := WithDateTimeProvider(ctx, provider)
	defer func() { _ = previous }()

	now := provider.GetNow()
	auditor, err := h.auditorAware.GetCurrentAuditor()
	if err != nil {
		return nil, err
	}
	source.SetCreatedBy(auditor)
	source.SetCreatedOn(*now)
	source.SetLastModifiedBy(auditor)
	source.SetLastModifiedOn(*now)
	_ = nextCtx
	return source, nil
}

// MarkModified marks the given entity as modified (sets LastModifiedBy/LastModifiedOn).
func (h *CustomAuditingHandler) MarkModified(ctx context.Context, source AuditMetadata) (AuditMetadata, error) {
	if source == nil {
		return nil, errNilSource
	}
	provider := fetchDateTimeProvider(source)
	now := provider.GetNow()
	auditor, err := h.auditorAware.GetCurrentAuditor()
	if err != nil {
		return nil, err
	}
	source.SetLastModifiedBy(auditor)
	source.SetLastModifiedOn(*now)
	return source, nil
}

// AuditMetadata is the interface for entities that carry audit metadata.
type AuditMetadata interface {
	SetCreatedBy(auditor interface{})
	SetCreatedOn(t time.Time)
	SetLastModifiedBy(auditor interface{})
	SetLastModifiedOn(t time.Time)
}

// fetchDateTimeProvider selects the DateTimeProvider for the entity.
func fetchDateTimeProvider(bean AuditMetadata) DateTimeProvider {
	if bean != nil && strings.Contains(reflect.TypeOf(bean).String(), "AbstractAuditableWithUTCDateTimeCustom") {
		return CustomDateTimeProviderUTC
	}
	return CustomDateTimeProviderInstance
}

var errNilSource = &auditingError{"Source entity must not be null"}

type auditingError struct{ message string }

func (e *auditingError) Error() string { return e.message }
