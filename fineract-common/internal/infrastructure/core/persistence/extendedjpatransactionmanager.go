package persistence

import "context"

// ExtendedJpaTransactionManager is the JPA transaction manager, extended with
// the FlushMode handling for read-only transactions, the after-commit rollback
// reporting, the lifecycle callbacks and the AfterTransactionWork drain.
//
// In Java this extends Spring's JpaTransactionManager; Go has no JPA
// transaction manager — the Go equivalent is your ORM's transaction handling
// (GORM's tx, ent's Tx, database/sql's *sql.Tx). The Java's overrides
// (doBegin's read-only flush mode, doCommit's rollback-exception wrapping,
// doCleanupAfterCompletion's AfterTransactionWork.runReadyWork) map to your
// transaction manager's lifecycle hooks.
type ExtendedJpaTransactionManager struct {
	lifecycleCallbacks []TransactionLifecycleCallback
	readOnly           bool
}

func NewExtendedJpaTransactionManager(readOnly bool) *ExtendedJpaTransactionManager {
	return &ExtendedJpaTransactionManager{readOnly: readOnly}
}

func (m *ExtendedJpaTransactionManager) IsReadOnly() bool {
	return m.readOnly
}

func (m *ExtendedJpaTransactionManager) DoBegin(transaction interface{}, definition TransactionDefinition) error {
	if definition.IsolationLevel() != IsolationDefault {
		return NewInvalidIsolationLevelException("Custom isolation level " + definition.IsolationLevelName() +
			" is not supported by the JPA transaction manager; use the JDBC transaction manager (\"jdbcTransactionManager\") for transactions that require a specific isolation level")
	}
	// super.doBegin(transaction, definition) — your begin logic
	if definition.IsReadOnly() || m.isReadOnlyTx(transaction) || m.readOnly {
		if entityManager := m.getCurrentEntityManager(); entityManager != nil {
			entityManager.SetFlushMode(FlushModeTypeCommit)
		}
	}
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterBegin() })
	return nil
}

func (m *ExtendedJpaTransactionManager) DoCommit(status TransactionStatus) error {
	if m.isReadOnlyTx(status.Transaction()) || m.readOnly {
		if entityManager := m.getCurrentEntityManager(); entityManager != nil {
			entityManager.Clear()
		}
	}
	err := m.doCommitSuper(status)
	if err != nil {
		if isRollbackException(err) {
			// JPA has confirmed rollback. Report it as such to Spring's
			// synchronizations, rather than UNKNOWN, so transactional resources
			// (including Batch's in-memory checkpoint) can restore their state.
			// Keeping `exception` as the cause is load-bearing: it tells a failed
			// commit apart from a deliberate rollback.
			return NewUnexpectedRollbackException("JPA transaction rolled back during commit", err)
		}
		return err
	}
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterCommit() })
	return nil
}

func (m *ExtendedJpaTransactionManager) DoCleanupAfterCompletion(transaction interface{}) {
	// super.doCleanupAfterCompletion(transaction) — your cleanup logic
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterCompletion() })
	// The EntityManager is closed and its connection released by now; see
	// AfterTransactionWork.
	RunReadyWork(context.Background())
}

func (m *ExtendedJpaTransactionManager) isReadOnlyTx(transaction interface{}) bool {
	return false
}

func (m *ExtendedJpaTransactionManager) getCurrentEntityManager() EntityManager {
	// TransactionSynchronizationManager.getResource(obtainEntityManagerFactory())
	return nil
}

func (m *ExtendedJpaTransactionManager) invokeLifecycleCallbacks(f func(TransactionLifecycleCallback)) {
	for _, callback := range m.lifecycleCallbacks {
		f(callback)
	}
}

func (m *ExtendedJpaTransactionManager) SetLifecycleCallbacks(lifecycleCallbacks []TransactionLifecycleCallback) {
	m.lifecycleCallbacks = append(m.lifecycleCallbacks, lifecycleCallbacks...)
}

func (m *ExtendedJpaTransactionManager) SetValidateExistingTransaction(bool) {}
