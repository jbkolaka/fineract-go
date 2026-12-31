package config

// FineractCorsConfiguration configures CORS.
type FineractCorsConfiguration struct {
	fineractProperties *FineractProperties
}

func NewFineractCorsConfiguration(fineractProperties *FineractProperties) *FineractCorsConfiguration {
	return &FineractCorsConfiguration{fineractProperties: fineractProperties}
}

// CorsConfigurationSource returns the CORS configuration source.
//
// @ConditionalOnMissingBean(CorsConfigurationSource.class) — in Go, only create
// this if no other CORS configuration source is registered.
func (c *FineractCorsConfiguration) CorsConfigurationSource() CorsConfigurationSource {
	cfg := NewCorsConfiguration()
	corsConfiguration := c.fineractProperties.Security.Cors
	cfg.SetAllowedOriginPatterns(corsConfiguration.AllowedOriginPatterns)
	cfg.SetAllowedMethods(corsConfiguration.AllowedMethods)
	cfg.SetAllowedHeaders(corsConfiguration.AllowedHeaders)
	cfg.SetExposedHeaders(corsConfiguration.ExposedHeaders)
	cfg.SetAllowCredentials(corsConfiguration.AllowCredentials)

	source := NewURLBasedCorsConfigurationSource()
	source.RegisterCorsConfiguration("/**", cfg)
	return source
}
