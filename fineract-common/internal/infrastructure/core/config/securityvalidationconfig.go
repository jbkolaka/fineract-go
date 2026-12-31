package config

// SecurityValidationConfig validates the security configuration.
type SecurityValidationConfig struct {
	basicAuthEnabled *bool
	oauthEnabled     *bool
}

func NewSecurityValidationConfig(basicAuthEnabled, oauthEnabled *bool) *SecurityValidationConfig {
	return &SecurityValidationConfig{basicAuthEnabled: basicAuthEnabled, oauthEnabled: oauthEnabled}
}

// Validate validates the security configuration. In Java this is a @PostConstruct
// method; call it explicitly during startup.
func (c *SecurityValidationConfig) Validate() error {
	// NOTE: avoid NPE if these values are not set
	if !boolPtrTrue(c.basicAuthEnabled) && !boolPtrTrue(c.oauthEnabled) {
		// NOTE: while we are already doing consistency checks we might as well
		// cover this case; should not happen as defaults are set in
		// application.properties
		return newIllegalArgumentException(
			"No authentication scheme selected. Please decide if you want to use basic OR OAuth2 authentication.")
	}
	if boolPtrTrue(c.basicAuthEnabled) && boolPtrTrue(c.oauthEnabled) {
		return newIllegalArgumentException(
			"Too many authentication schemes selected. Please decide if you want to use basic OR OAuth2 authentication.")
	}
	return nil
}

func boolPtrTrue(b *bool) bool {
	return b != nil && *b
}
