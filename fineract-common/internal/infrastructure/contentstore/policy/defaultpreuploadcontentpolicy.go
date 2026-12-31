package policy

// DefaultPreUploadContentPolicy checks content policies for pre-upload.
type DefaultPreUploadContentPolicy struct {
	whitelistContentPolicy *WhitelistContentPolicy
	traversalContentPolicy *TraversalContentPolicy
}

func NewDefaultPreUploadContentPolicy(
	whitelistContentPolicy *WhitelistContentPolicy,
	traversalContentPolicy *TraversalContentPolicy,
) *DefaultPreUploadContentPolicy {
	return &DefaultPreUploadContentPolicy{
		whitelistContentPolicy: whitelistContentPolicy,
		traversalContentPolicy: traversalContentPolicy,
	}
}

var _ ContentPolicy = (*DefaultPreUploadContentPolicy)(nil)

func (p *DefaultPreUploadContentPolicy) Check(ctx *ContentPolicyContext) error {
	if err := p.traversalContentPolicy.Check(ctx); err != nil {
		return err
	}
	return p.whitelistContentPolicy.Check(ctx)
}
