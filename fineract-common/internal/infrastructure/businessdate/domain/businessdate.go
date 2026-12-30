package domain

import (
	"fmt"
	"time"
)

type BusinessDate struct {
	ID      int64
	Type    BusinessDateType
	Date    time.Time
	Version int64
}

func NewBusinessDate(dateType BusinessDateType, date time.Time) (*BusinessDate, error) {
	if !dateType.Valid() {
		return nil, fmt.Errorf("invalid business date type %d", dateType)
	}
	if date.IsZero() {
		return nil, fmt.Errorf("business date must be set")
	}
	return &BusinessDate{Type: dateType, Date: dateOnly(date)}, nil
}

func (d *BusinessDate) SetDate(date time.Time) error {
	if d == nil {
		return fmt.Errorf("business date is nil")
	}
	if date.IsZero() {
		return fmt.Errorf("business date must be set")
	}
	d.Date = dateOnly(date)
	return nil
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
