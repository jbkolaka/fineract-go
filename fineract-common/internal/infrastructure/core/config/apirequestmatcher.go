package config

import (
	"net/http"
	"strings"
)

// APIRequestMatcher matches API requests the way the JAX-RS runtime resolves
// them to resources: path normalization, case-insensitive matching and GET
// covering HEAD.
type APIRequestMatcher struct {
	method  string
	pattern *PathPattern
	patternString string
}

func NewAPIRequestMatcher(method, pattern string) *APIRequestMatcher {
	return &APIRequestMatcher{
		method:        method,
		pattern:       parsePathPattern(pattern),
		patternString: pattern,
	}
}

func (m *APIRequestMatcher) Matches(requestMethod, pathWithinApplication string) bool {
	if !m.matchesMethod(requestMethod) {
		return false
	}
	return m.pattern.Matches(normalizePath(pathWithinApplication))
}

func (m *APIRequestMatcher) matchesMethod(requestMethod string) bool {
	if m.method == "" || strings.EqualFold(m.method, requestMethod) {
		return true
	}
	return m.method == http.MethodGet && strings.EqualFold(requestMethod, http.MethodHead)
}

// normalizePath removes empty, "." and ".." segments and the trailing slash.
func normalizePath(path string) string {
	segments := make([]string, 0)
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." {
			continue
		}
		if segment == ".." {
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
			continue
		}
		segments = append(segments, segment)
	}
	return "/" + strings.Join(segments, "/")
}

func (m *APIRequestMatcher) String() string {
	method := "*"
	if m.method != "" {
		method = m.method
	}
	return "APIRequestMatcher [" + method + " " + m.patternString + "]"
}
