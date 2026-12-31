package service

import "time"

const (
	DefaultDateFormatter     = "2006-01-02"
	DefaultDateTimeFormatter  = "2006-01-02 15:04:05"
)

func GetLocalDateOfTenant() time.Time { return time.Now().UTC() }
func GetLocalDateTimeOfTenant() time.Time { return time.Now().UTC() }
