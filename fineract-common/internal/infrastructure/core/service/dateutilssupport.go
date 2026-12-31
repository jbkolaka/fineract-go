package service

import (
	"time"

	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// GetDateTimeZoneOfTenant returns the timezone of the current tenant, falling
// back to the local timezone when no tenant timezone is configured.
func GetDateTimeZoneOfTenant() *time.Location {
	tenant := GetTenant()
	if tenant != nil {
		tz := tenant.TimeZone
		if tz == "" {
			tz = tenant.TimezoneID
		}
		if tz != "" {
			if loc, err := time.LoadLocation(tz); err == nil {
				return loc
			}
		}
	}
	return time.Local
}

// GetExactDifferenceInDays returns the number of whole days between two dates.
func GetExactDifferenceInDays(startDate, endDate *time.Time) int {
	return coredomain.GetExactDifferenceInDays(startDate, endDate)
}

// IsBefore reports whether a is before b.
func IsBefore(a, b *time.Time) bool {
	return coredomain.IsBefore(a, b)
}

// IsAfter reports whether a is after b.
func IsAfter(a, b *time.Time) bool {
	return coredomain.IsAfter(a, b)
}

// IsEqual reports whether a and b are the same instant.
func IsEqual(a, b time.Time) bool {
	return coredomain.IsEqual(a, b)
}
