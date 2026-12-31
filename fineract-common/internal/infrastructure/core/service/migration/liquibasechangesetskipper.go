package migration

import (
	"fmt"
	"log/slog"
	"strings"
)

const (
	PropertyNameSkipChangesets = "fineract.liquibase.skip-changesets"

	separator       = "::"
	classpathPrefix = "classpath:"
)

type PreconditionContainer struct {
	OnFail              string
	OnFailMessage       string
	NestedPreconditions []Precondition
}

type ChangeSet struct {
	ID             string
	Author         string
	StoredFilePath string
	Preconditions  *PreconditionContainer
}

type DatabaseChangeLog struct {
	PhysicalFilePath string
	ChangeSets       []*ChangeSet
}

type LiquibaseChangeSetSkipper struct {
	changeSetKeys map[string]struct{}
	orderedKeys   []string
}

func NewLiquibaseChangeSetSkipper(entries []string) (*LiquibaseChangeSetSkipper, error) {
	keys := make(map[string]struct{})
	var ordered []string

	for _, entry := range entries {
		if strings.TrimSpace(entry) != "" {
			parsed, err := parseEntry(entry)
			if err != nil {
				return nil, err
			}
			if _, exists := keys[parsed]; !exists {
				keys[parsed] = struct{}{}
				ordered = append(ordered, parsed)
			}
		}
	}

	return &LiquibaseChangeSetSkipper{
		changeSetKeys: keys,
		orderedKeys:   ordered,
	}, nil
}

func (s *LiquibaseChangeSetSkipper) IsEmpty() bool {
	return len(s.changeSetKeys) == 0
}

func (s *LiquibaseChangeSetSkipper) GetChangeSetKeys() []string {
	result := make([]string, len(s.orderedKeys))
	copy(result, s.orderedKeys)
	return result
}

func (s *LiquibaseChangeSetSkipper) Apply(changeLog *DatabaseChangeLog) {
	if s.IsEmpty() {
		return
	}

	foundKeys := make(map[string]struct{})
	for _, changeSet := range changeLog.ChangeSets {
		key := toKey(changeSet.StoredFilePath, changeSet.ID, changeSet.Author)
		if _, ok := s.changeSetKeys[key]; ok {
			changeSet.Preconditions = createSkipPreconditions()
			foundKeys[key] = struct{}{}
			slog.Debug("Liquibase changeset will be marked as ran without execution if it did not run before", "key", key)
		}
	}

	for _, key := range s.orderedKeys {
		if _, found := foundKeys[key]; !found {
			slog.Warn("Liquibase changeset is not in changelog",
				"key", key,
				"property", PropertyNameSkipChangesets,
				"changelog", changeLog.PhysicalFilePath,
			)
		}
	}
}

func createSkipPreconditions() *PreconditionContainer {
	return &PreconditionContainer{
		OnFail:              "MARK_RAN",
		OnFailMessage:       "The changeset is skipped by " + PropertyNameSkipChangesets,
		NestedPreconditions: []Precondition{newSkippedChangeSetPrecondition()},
	}
}

func parseEntry(entry string) (string, error) {
	parts := strings.Split(strings.TrimSpace(entry), separator)
	if len(parts) != 3 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
		return "", fmt.Errorf("invalid entry '%s' in %s. Use the format <file path>::<changeset id>::<author>", entry, PropertyNameSkipChangesets)
	}
	return toKey(parts[0], parts[1], parts[2]), nil
}

func toKey(filePath, id, author string) string {
	return normalizePath(filePath) + separator + strings.TrimSpace(id) + separator + strings.TrimSpace(author)
}

func normalizePath(filePath string) string {
	path := strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/")
	path = strings.TrimPrefix(path, classpathPrefix)
	path = strings.TrimLeft(path, "/")
	return path
}
