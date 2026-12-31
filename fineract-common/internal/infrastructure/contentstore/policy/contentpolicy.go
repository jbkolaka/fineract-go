package policy

// ContentPolicy checks content against a policy.
type ContentPolicy interface {
	Check(ctx *ContentPolicyContext) error
}
