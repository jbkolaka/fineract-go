package auditing

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// CustomDateTimeProvider provides the current time for auditing.
type CustomDateTimeProvider struct {
	utc bool
}

var (
	CustomDateTimeProviderInstance = CustomDateTimeProvider{utc: false}
	CustomDateTimeProviderUTC      = CustomDateTimeProvider{utc: true}
)

var allCustomDateTimeProviders = []CustomDateTimeProvider{
	CustomDateTimeProviderInstance,
	CustomDateTimeProviderUTC,
}

func (p CustomDateTimeProvider) Name() string {
	if p.utc {
		return "UTC"
	}
	return "INSTANCE"
}

// GetNow returns the current time according to this provider.
func (p CustomDateTimeProvider) GetNow() *time.Time {
	if p.utc {
		t := service.GetAuditOffsetDateTime()
		return &t
	}
	t := service.GetLocalDateTimeOfSystem()
	return &t
}
