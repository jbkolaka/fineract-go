package coredomain

import "time"

func GetExactDifferenceInDays(startDate, endDate *time.Time) int {
	if startDate == nil || endDate == nil {
		return 0
	}
	return int(endDate.Sub(*startDate).Hours() / 24)
}

func IsBefore(a, b *time.Time) bool {
	if a == nil || b == nil {
		return false
	}
	return a.Before(*b)
}

func IsAfter(a, b *time.Time) bool {
	if a == nil || b == nil {
		return false
	}
	return a.After(*b)
}

func IsEqual(a, b time.Time) bool {
	return a.Equal(b)
}
