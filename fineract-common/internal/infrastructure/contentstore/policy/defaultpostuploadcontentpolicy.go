package policy

// DefaultPostUploadContentPolicy checks content policies for post-upload.
type DefaultPostUploadContentPolicy struct {
	mimeContentPolicy *MimeContentPolicy
}

func NewDefaultPostUploadContentPolicy(mimeContentPolicy *MimeContentPolicy) *DefaultPostUploadContentPolicy {
	return &DefaultPostUploadContentPolicy{mimeContentPolicy: mimeContentPolicy}
}

var _ ContentPolicy = (*DefaultPostUploadContentPolicy)(nil)

func (p *DefaultPostUploadContentPolicy) Check(ctx *ContentPolicyContext) error {
	return p.mimeContentPolicy.Check(ctx)
}
