package serialization

import "strings"

type EntityTables int

const entityTablesClient EntityTables = 0

func entityTablesGetEntityNames() []string { return nil }
func entityTablesFromEntityName(name *string) *EntityTables { return nil }
func reservedColumnNamesFor(entityTable *EntityTables) []interface{} { return nil }
func jsonHasAnyParameter(json string) bool { return true }

func isNumeric(s string) bool { return true }
func isBlank(s *string) bool {
	if s == nil {
		return true
	}
	return strings.TrimSpace(*s) == ""
}

