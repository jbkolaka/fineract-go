package service

import "time"

// GetBusinessLocalDate returns the current business date.
func GetBusinessLocalDate() time.Time {
	return time.Now().UTC()
}
