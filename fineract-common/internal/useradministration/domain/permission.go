package domain

// Permission mirrors the permission entity fields needed by the configuration
// domain service.
type Permission struct {
	ID              int64
	Grouping        string
	Code            string
	EntityName      string
	ActionName      string
	CanMakerChecker bool
}

// HasMakerCheckerEnabled reports whether maker-checker is configured for this
// permission.
func (p *Permission) HasMakerCheckerEnabled() bool {
	return p != nil && p.CanMakerChecker
}
