package persistence

// FlushModeHandler executes code with a temporary JPA flush mode.
//
// In Java this is a Spring @Component with a @PersistenceContext EntityManager;
// Go has no JPA EntityManager — the Go equivalent depends on your ORM:
//   - GORM: the `gorm.Session{SkipDefaultTransaction: ...}` / `Flush` / `Exec`
//     controls, or a transaction-scoped session;
//   - ent: the client's `Flush`/`Commit` semantics;
//   - or the `FlushMode` concept doesn't exist (Go ORMs typically flush at the
//     transaction commit or explicitly).
//
// The Go version keeps the "with temporary setting, restore after" structure.
type FlushModeHandler struct {
	entityManager EntityManager
}

func NewFlushModeHandler(entityManager EntityManager) *FlushModeHandler {
	return &FlushModeHandler{entityManager: entityManager}
}

// WithFlushModeRunnable executes the runnable with the given flush mode, then
// restores the original flush mode.
func (h *FlushModeHandler) WithFlushModeRunnable(flushMode FlushModeType, runnable func()) {
	h.WithFlushMode(flushMode, func() interface{} {
		runnable()
		return nil
	})
}

// WithFlushMode executes the supplier with the given flush mode, then restores
// the original flush mode.
func (h *FlushModeHandler) WithFlushMode(flushMode FlushModeType, supplier func() interface{}) interface{} {
	original := h.entityManager.GetFlushMode()
	defer h.entityManager.SetFlushMode(original)
	h.entityManager.SetFlushMode(flushMode)
	return supplier()
}

// FlushModeType is the flush mode (the JPA FlushModeType equivalent —
// COMMIT/AUTO).
type FlushModeType struct {
	name string
}

var (
	FlushModeTypeAuto   = FlushModeType{name: "AUTO"}
	FlushModeTypeCommit = FlushModeType{name: "COMMIT"}
)
