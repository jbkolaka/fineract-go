package samplingsupport

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"

// SamplingEnabledCondition matches when sampling is enabled.
type SamplingEnabledCondition struct {
	properties *config.FineractProperties
}

func NewSamplingEnabledCondition(properties *config.FineractProperties) *SamplingEnabledCondition {
	return &SamplingEnabledCondition{properties: properties}
}

func (c *SamplingEnabledCondition) Matches() bool {
	return c.properties.Sampling.Enabled
}
