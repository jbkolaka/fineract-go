package policy

import (
	"fmt"
	"regexp"

	contentstoreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/exception"
	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

var overwriteSiblingsPattern = regexp.MustCompile(`.*((\.)?\./+)+(/+)?.*`)

// TraversalContentPolicy checks that the path does not attempt a directory
// traversal to overwrite a sibling file.
type TraversalContentPolicy struct {
	properties *finconfig.FineractProperties
}

func NewTraversalContentPolicy(properties *finconfig.FineractProperties) *TraversalContentPolicy {
	return &TraversalContentPolicy{properties: properties}
}

var _ ContentPolicy = (*TraversalContentPolicy)(nil)

func (p *TraversalContentPolicy) Check(ctx *ContentPolicyContext) error {
	if overwriteSiblingsPattern.MatchString(ctx.Path) {
		return contentstoreexception.NewContentPolicyException(
			fmt.Sprintf("Trying to overwrite a sibling file: %s", ctx.Path))
	}
	return nil
}
