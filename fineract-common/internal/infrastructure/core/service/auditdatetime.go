package service

import "time"

// GetAuditOffsetDateTime returns the current time in UTC for auditing.
func GetAuditOffsetDateTime() time.Time {
	return time.Now().UTC()
}

// GetLocalDateTimeOfSystem returns the current local time of the system.
func GetLocalDateTimeOfSystem() time.Time {
	return time.Now()
}
