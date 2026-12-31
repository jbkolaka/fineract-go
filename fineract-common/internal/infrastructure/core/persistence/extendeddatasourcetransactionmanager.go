package persistence

import "context"

// ExtendedDataSourceTransactionManager is the JDBC transaction manager, made to
// recognise the JPA transaction it shares its DataSource with.
//
// In Java this extends Spring's DataSourceTransactionManager and overrides
// isExistingTransaction/useSavepointForNestedTransaction/doBegin/doCommit/
// doSetRollbackOnly/doCleanupAfterCompletion to recognise the JPA transaction's
// foreign connection holder. Go has no Spring DataSourceTransactionManager —
// the Go equivalent is your sql.Tx management: a transaction manager that can
// participate in an existing transaction (e.g. a context-carried *sql.Tx) vs
// begin its own.
type ExtendedDataSourceTransactionManager struct {
	lifecycleCallbacks []TransactionLifecycleCallback
	readOnly           bool
}

func NewExtendedDataSourceTransactionManager(readOnly bool) *ExtendedDataSourceTransactionManager {
	return &ExtendedDataSourceTransactionManager{readOnly: readOnly}
}

func (m *ExtendedDataSourceTransactionManager) IsReadOnly() bool {
	return m.readOnly
}

func (m *ExtendedDataSourceTransactionManager) IsExistingTransaction(transaction interface{}) bool {
	return m.isForeignTransactionBound()
}

func (m *ExtendedDataSourceTransactionManager) UseSavepointForNestedTransaction() bool {
	return !m.isForeignTransactionBound()
}

func (m *ExtendedDataSourceTransactionManager) DoBegin(transaction interface{}, definition TransactionDefinition) error {
	if m.isForeignTransactionBound() {
		return NewIllegalTransactionStateException("Cannot begin a JDBC transaction on the connection of a transaction this manager did not open (typically a JPA one); NESTED is not supported across the JPA and JDBC transaction managers")
	}
	// super.doBegin(transaction, definition) — your begin logic
	if m.readOnly {
		// setEnforceReadOnly(true)
	}
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterBegin() })
	return nil
}

func (m *ExtendedDataSourceTransactionManager) DoCommit(status TransactionStatus) error {
	// super.doCommit(status) — your commit logic
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterCommit() })
	return nil
}

func (m *ExtendedDataSourceTransactionManager) DoSetRollbackOnly(status TransactionStatus) {
	if m.isForeignTransactionBound() {
		// The JPA transaction decides its outcome from the EntityTransaction, not
		// from the connection holder.
		markJpaTransactionsRollbackOnly()
	}
}

func (m *ExtendedDataSourceTransactionManager) DoCleanupAfterCompletion(transaction interface{}) {
	// super.doCleanupAfterCompletion(transaction) — your cleanup logic
	m.invokeLifecycleCallbacks(func(c TransactionLifecycleCallback) { c.AfterCompletion() })
	// The connection is released by now; see AfterTransactionWork.
	RunReadyWork(context.Background())
}

// isForeignTransactionBound: a connection holder bound to this manager's
// DataSource that this manager did not open.
func (m *ExtendedDataSourceTransactionManager) isForeignTransactionBound() bool {
	// TransactionSynchronizationManager.isActualTransactionActive() &&
	// TransactionSynchronizationManager.getResource(obtainDataSource()) is a
	// ConnectionHolder that is not synchronized with the transaction.
	return false
}

func markJpaTransactionsRollbackOnly() {
	// TransactionSynchronizationManager.getResourceMap().values() — the
	// EntityManagerHolders — setRollbackOnly + the EntityTransaction setRollbackOnly
}

func (m *ExtendedDataSourceTransactionManager) invokeLifecycleCallbacks(f func(TransactionLifecycleCallback)) {
	for _, callback := range m.lifecycleCallbacks {
		f(callback)
	}
}

func (m *ExtendedDataSourceTransactionManager) SetLifecycleCallbacks(lifecycleCallbacks []TransactionLifecycleCallback) {
	m.lifecycleCallbacks = append(m.lifecycleCallbacks, lifecycleCallbacks...)
}
