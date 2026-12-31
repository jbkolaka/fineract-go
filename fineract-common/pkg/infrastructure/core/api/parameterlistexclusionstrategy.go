package api

// ParameterListExclusionStrategy excludes fields whose names are in the set.
type ParameterListExclusionStrategy struct {
	parameterNamesToSkip map[string]struct{}
}

func NewParameterListExclusionStrategy(parameterNamesToSkip map[string]struct{}) *ParameterListExclusionStrategy {
	return &ParameterListExclusionStrategy{parameterNamesToSkip: parameterNamesToSkip}
}

// ShouldSkipField reports whether the field should be skipped.
func (s *ParameterListExclusionStrategy) ShouldSkipField(fieldName string) bool {
	_, ok := s.parameterNamesToSkip[fieldName]
	return ok
}

func (s *ParameterListExclusionStrategy) ShouldSkipClass(className string) bool {
	return false
}
