package diagnosticssecurity

import (
	"log"
	"strings"
)

// SecurityFilterChainDiagnostics logs the security filter chains.
//
// In Java this is a @Component with @Profile("diagnostics") implementing
// InitializingBean. Go has no Spring profiles or InitializingBean — gate
// registration on the diagnostics profile/mode in your app wiring, and call
// AfterPropertiesSet explicitly during startup.
type SecurityFilterChainDiagnostics struct {
	filterChains []SecurityFilterChain
}

func NewSecurityFilterChainDiagnostics(filterChains []SecurityFilterChain) *SecurityFilterChainDiagnostics {
	return &SecurityFilterChainDiagnostics{filterChains: filterChains}
}

// AfterPropertiesSet prints the security filter chains. In Java this is the
// InitializingBean lifecycle hook; call it explicitly during startup.
func (d *SecurityFilterChainDiagnostics) AfterPropertiesSet() error {
	for _, filterChain := range d.filterChains {
		d.printFilterChain(filterChain)
	}
	return nil
}

func (d *SecurityFilterChainDiagnostics) printFilterChain(filterChain SecurityFilterChain) {
	if defaultChain, ok := filterChain.(*DefaultSecurityFilterChain); ok {
		d.printDefaultFilterChain(defaultChain)
	} else {
		d.printUnknownFilterChain(filterChain)
	}
}

func (d *SecurityFilterChainDiagnostics) printDefaultFilterChain(filterChain *DefaultSecurityFilterChain) {
	log.Printf("info: \nFilter chain matcher: %v\nFilters in order:\n%s\n",
		filterChain.RequestMatcher(), d.getFormattedFilters(filterChain))
}

func (d *SecurityFilterChainDiagnostics) getFormattedFilters(filterChain *DefaultSecurityFilterChain) string {
	var result strings.Builder
	for _, f := range filterChain.Filters() {
		result.WriteString("- ")
		result.WriteString(f.Name())
		result.WriteString("\n")
	}
	return result.String()
}

func (d *SecurityFilterChainDiagnostics) printUnknownFilterChain(filterChain SecurityFilterChain) {
	log.Printf("info: \nFilter chain:\n%v\n", filterChain)
}
