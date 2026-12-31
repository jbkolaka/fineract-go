package policy

import finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"

// DefaultDownloadContentPolicy checks content policies for download.
type DefaultDownloadContentPolicy struct {
	traversalContentPolicy *TraversalContentPolicy
	properties             *finconfig.FineractProperties
}

func NewDefaultDownloadContentPolicy(
	traversalContentPolicy *TraversalContentPolicy,
	properties *finconfig.FineractProperties,
) *DefaultDownloadContentPolicy {
	return &DefaultDownloadContentPolicy{
		traversalContentPolicy: traversalContentPolicy,
		properties:             properties,
	}
}

var _ ContentPolicy = (*DefaultDownloadContentPolicy)(nil)

func (p *DefaultDownloadContentPolicy) Check(ctx *ContentPolicyContext) error {
	return p.traversalContentPolicy.Check(ctx)
}
