package condition

// ProfileCondition is the base for conditions that match based on active
// profiles.
type ProfileCondition interface {
	Matches() bool
}

// ProfileConditionMatches resolves the active profiles and delegates to the
// profile-based match function.
func ProfileConditionMatches(activeProfiles []string, matches func([]string) bool) bool {
	return matches(activeProfiles)
}
