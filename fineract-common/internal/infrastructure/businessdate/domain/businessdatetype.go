package domain

import (
	"encoding/json"
	"fmt"
)

type BusinessDateType uint8

const (
	BusinessDateTypeBusinessDate BusinessDateType = iota + 1
	BusinessDateTypeCOBDate
)

func BusinessDateTypeFromInt(value int) (BusinessDateType, bool) {
	switch value {
	case int(BusinessDateTypeBusinessDate), int(BusinessDateTypeCOBDate):
		return BusinessDateType(value), true
	default:
		return 0, false
	}
}

func BusinessDateTypeFromString(value string) (BusinessDateType, bool) {
	switch value {
	case "BUSINESS_DATE":
		return BusinessDateTypeBusinessDate, true
	case "COB_DATE":
		return BusinessDateTypeCOBDate, true
	default:
		return 0, false
	}
}

func (t BusinessDateType) String() string {
	switch t {
	case BusinessDateTypeBusinessDate:
		return "BUSINESS_DATE"
	case BusinessDateTypeCOBDate:
		return "COB_DATE"
	default:
		return ""
	}
}

func (t BusinessDateType) Description() string {
	switch t {
	case BusinessDateTypeBusinessDate:
		return "Business Date"
	case BusinessDateTypeCOBDate:
		return "Close of Business Date"
	default:
		return ""
	}
}

func (t BusinessDateType) Valid() bool {
	return t == BusinessDateTypeBusinessDate || t == BusinessDateTypeCOBDate
}

func (t BusinessDateType) MarshalJSON() ([]byte, error) {
	if !t.Valid() {
		return nil, fmt.Errorf("invalid business date type %d", t)
	}
	return json.Marshal(t.String())
}

func (t *BusinessDateType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	parsed, ok := BusinessDateTypeFromString(value)
	if !ok {
		return fmt.Errorf("unknown business date type %q", value)
	}
	*t = parsed
	return nil
}

func (t BusinessDateType) MarshalText() ([]byte, error) {
	if !t.Valid() {
		return nil, fmt.Errorf("invalid business date type %d", t)
	}
	return []byte(t.String()), nil
}
