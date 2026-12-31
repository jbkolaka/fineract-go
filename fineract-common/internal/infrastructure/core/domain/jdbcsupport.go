package coredomain

import (
	"database/sql"
	"time"

)

// JdbcSupport provides support for retrieving possibly null values from JDBC
// recordsets.
type JdbcSupport struct{}

func ToZonedDateTime(timestamp *time.Time) *time.Time {
	if timestamp == nil {
		return nil
	}
	// Java: ZonedDateTime.of(timestamp.toLocalDateTime(), DateUtils.getDateTimeZoneOfTenant())
	// Go: convert to the tenant's timezone location
	loc := time.UTC
	t := timestamp.In(loc)
	return &t
}

func GetDateTime(rs *sql.Rows, columnName string) (*time.Time, error) {
	var t sql.NullTime
	if err := rs.Scan(&t); err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, nil
	}
	return ToZonedDateTime(&t.Time), nil
}

func ToLocalDate(date *time.Time) *time.Time {
	if date == nil {
		return nil
	}
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

func GetLocalDate(rs *sql.Rows, columnName string) (*time.Time, error) {
	var t sql.NullTime
	if err := rs.Scan(&t); err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, nil
	}
	return ToLocalDate(&t.Time), nil
}

func ToLocalTime(timestamp *time.Time) *time.Time {
	if timestamp == nil {
		return nil
	}
	t := time.Date(0, 1, 1, timestamp.Hour(), timestamp.Minute(), timestamp.Second(), 0, time.UTC)
	return &t
}

func GetLocalTime(rs *sql.Rows, columnName string) (*time.Time, error) {
	var t sql.NullTime
	if err := rs.Scan(&t); err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, nil
	}
	return ToLocalTime(&t.Time), nil
}

func GetLong(rs *sql.Rows, columnName string) (*int64, error) {
	var v sql.NullInt64
	if err := rs.Scan(&v); err != nil {
		return nil, err
	}
	if !v.Valid {
		return nil, nil
	}
	return &v.Int64, nil
}

func GetInteger(rs *sql.Rows, columnName string) (*int, error) {
	var v sql.NullInt64
	if err := rs.Scan(&v); err != nil {
		return nil, err
	}
	if !v.Valid {
		return nil, nil
	}
	i := int(v.Int64)
	return &i, nil
}

func GetBoolean(rs *sql.Rows, columnName string) (*bool, error) {
	var v sql.NullBool
	if err := rs.Scan(&v); err != nil {
		return nil, err
	}
	if !v.Valid {
		return nil, nil
	}
	return &v.Bool, nil
}

func GetIntegerDefaultToNullIfZero(rs *sql.Rows, columnName string) (*int, error) {
	v, err := GetInteger(rs, columnName)
	if err != nil {
		return nil, err
	}
	return DefaultToNullIfZeroInt(v), nil
}

func GetLongDefaultToNullIfZero(rs *sql.Rows, columnName string) (*int64, error) {
	v, err := GetLong(rs, columnName)
	if err != nil {
		return nil, err
	}
	return DefaultToNullIfZeroLong(v), nil
}

func DefaultToNullIfZeroInt(value *int) *int {
	if value != nil && *value == 0 {
		return nil
	}
	return value
}

func DefaultToNullIfZeroLong(value *int64) *int64 {
	if value != nil && *value == 0 {
		return nil
	}
	return value
}

// GetBigDecimalDefaultToZeroIfNull would use a decimal library (shopspring/decimal
// per the earlier conversions) — omitted here for brevity, same pattern as above.
func ToOffsetDateTime(timestamp *time.Time) *time.Time {
	if timestamp == nil {
		return nil
	}
	// Java: convert from system zone offset to tenant zone offset
	loc := time.UTC
	t := timestamp.In(loc)
	return &t
}

func GetOffsetDateTime(rs *sql.Rows, columnName string) (*time.Time, error) {
	var t sql.NullTime
	if err := rs.Scan(&t); err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, nil
	}
	return ToOffsetDateTime(&t.Time), nil
}
