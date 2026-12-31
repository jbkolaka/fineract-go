package commandutil

import "strings"

const (
	CreateCommandValue = "create"
	UpdateCommandValue = "update"
	DeleteCommandValue = "delete"
	ExecuteCommandValue = "execute"
)

// Is compares a command value case-insensitively.
func Is(value, command string) bool {
	return strings.EqualFold(strings.TrimSpace(value), command)
}
