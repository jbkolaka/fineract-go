package policy

import finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"

// DefaultDeleteContentPolicy checks content policies for deletion.
type DefaultDeleteContentPolicy struct {
	traversalContentPolicy *TraversalContentPolicy
	properties             *finconfig.FineractProperties
}

func NewDefaultDeleteContentPolicy(
	traversalContentPolicy *TraversalContentPolicy,
	properties *finconfig.FineractProperties,
) *DefaultDeleteContentPolicy {
	return &DefaultDeleteContentPolicy{
		traversalContentPolicy: traversalContentPolicy,
		properties:             properties,
	}
}

var _ ContentPolicy = (*DefaultDeleteContentPolicy)(nil)

func (p *DefaultDeleteContentPolicy) Check(ctx *ContentPolicyContext) error {
	return p.traversalContentPolicy.Check(ctx)
}
