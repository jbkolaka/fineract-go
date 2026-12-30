package api

// ParameterListInclusionStrategy includes only fields whose names are in the
// set (skips all others).
type ParameterListInclusionStrategy struct {
	parameterNamesToInclude map[string]struct{}
}

func NewParameterListInclusionStrategy(parameterNamesToInclude map[string]struct{}) *ParameterListInclusionStrategy {
	return &ParameterListInclusionStrategy{parameterNamesToInclude: parameterNamesToInclude}
}

// ShouldSkipField reports whether the field should be skipped.
func (s *ParameterListInclusionStrategy) ShouldSkipField(fieldName string) bool {
	_, ok := s.parameterNamesToInclude[fieldName]
	return !ok
}

func (s *ParameterListInclusionStrategy) ShouldSkipClass(className string) bool {
	return false
}
