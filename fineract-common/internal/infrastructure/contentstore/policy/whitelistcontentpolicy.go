package policy

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// WhitelistContentPolicy checks content against regex and mime whitelists.
type WhitelistContentPolicy struct {
	properties     *finconfig.FineractProperties
	regexWhitelist []*regexp.Regexp
}

func NewWhitelistContentPolicy(properties *finconfig.FineractProperties) *WhitelistContentPolicy {
	return &WhitelistContentPolicy{properties: properties}
}

var _ ContentPolicy = (*WhitelistContentPolicy)(nil)

// OnStartup compiles the regex whitelist. In Java this is annotated with
// @EventListener(ApplicationStartedEvent.class); in Go call it explicitly
// during application startup.
func (p *WhitelistContentPolicy) OnStartup() {
	p.regexWhitelist = make([]*regexp.Regexp, 0, len(p.properties.Content.RegexWhitelist))
	for _, regex := range p.properties.Content.RegexWhitelist {
		p.regexWhitelist = append(p.regexWhitelist, regexp.MustCompile("(?i)"+regex))
	}
}

func (p *WhitelistContentPolicy) Check(ctx *ContentPolicyContext) error {
	if p.properties.Content.RegexWhitelistEnabled {
		fileName := filepath.Base(ctx.Path)

		matches := false
		for _, re := range p.regexWhitelist {
			if re.MatchString(fileName) {
				matches = true
				break
			}
		}

		if !matches {
			return contentstoreexception.NewContentPolicyException(
				fmt.Sprintf("File name not allowed: %s", fileName))
		}
	}

	if p.properties.Content.MimeWhitelistEnabled {
		fileName := filepath.Base(ctx.Path)

		if strings.TrimSpace(ctx.MimeType) == "" {
			return contentstoreexception.NewContentPolicyException(
				fmt.Sprintf("Could not detect mime type for filename %s!", fileName))
		}

		if !containsString(p.properties.Content.MimeWhitelist, ctx.MimeType) {
			return contentstoreexception.NewContentPolicyException(
				fmt.Sprintf("Detected mime type %s for filename %s not allowed!", ctx.MimeType, fileName))
		}
	}
	return nil
}

func containsString(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
