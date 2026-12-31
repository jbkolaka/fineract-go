package component

// FetcherRule is a condition/action pair: when Matches returns true, Execute
// performs the action.
type FetcherRule[P, R any] struct {
	condition func(P) bool
	action    func(P) R
}

func NewFetcherRule[P, R any](condition func(P) bool, action func(P) R) *FetcherRule[P, R] {
	return &FetcherRule[P, R]{
		condition: condition,
		action:    action,
	}
}

// Matches reports whether the rule's condition is satisfied for the params.
func (r *FetcherRule[P, R]) Matches(params P) bool {
	return r.condition(params)
}

// Execute applies the rule's action to the params.
func (r *FetcherRule[P, R]) Execute(params P) R {
	return r.action(params)
}
