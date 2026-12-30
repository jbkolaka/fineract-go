package service

import "strings"

func isSecretProperty(name string) bool {
	if name == "" {
		return false
	}
	lower := strings.ToLower(name)
	return strings.Contains(lower, "secret") || strings.Contains(lower, "password") || strings.Contains(lower, "token") ||
		strings.HasSuffix(lower, "_key") || lower == SMSTenantAppKey
}
