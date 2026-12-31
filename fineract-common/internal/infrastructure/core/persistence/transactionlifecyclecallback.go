package persistence

// TransactionLifecycleCallback is called at the transaction lifecycle points.
//
// In Java this is an interface with default no-op methods; Go interfaces have
// no default method bodies — implementations must provide all three methods.
// Embed LifecycleCallbackBase to inherit the no-op defaults.
type TransactionLifecycleCallback interface {
	AfterBegin()
	AfterCommit()
	AfterCompletion()
}

// LifecycleCallbackBase provides the no-op defaults for TransactionLifecycleCallback.
// Embed it in concrete callbacks to override only the methods needed.
type LifecycleCallbackBase struct{}

func (LifecycleCallbackBase) AfterBegin()      {}
func (LifecycleCallbackBase) AfterCommit()     {}
func (LifecycleCallbackBase) AfterCompletion() {}
