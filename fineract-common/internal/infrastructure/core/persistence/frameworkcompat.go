package persistence

import (
	"fmt"

	db "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/database"
)

// Database type aliases.
type DatabaseType = db.DatabaseType
type DatabaseTypeResolver = db.DatabaseTypeResolver

var (
	DatabaseTypeMySQL      = db.DatabaseTypeMySQL
	DatabaseTypePostgreSQL = db.DatabaseTypePostgreSQL
)

// PersistenceUnitInfo is a minimal persistence unit info.
type PersistenceUnitInfo interface {
	AddProperty(key, value string)
}

// EntityManager is a minimal JPA EntityManager.
type EntityManager interface {
	GetFlushMode() FlushModeType
	SetFlushMode(mode FlushModeType)
	Clear()
}

// TransactionDefinition is a minimal transaction definition.
type TransactionDefinition interface {
	IsolationLevel() int
	IsolationLevelName() string
	IsReadOnly() bool
}

const IsolationDefault = 0

// TransactionStatus is a minimal transaction status.
type TransactionStatus interface {
	Transaction() interface{}
}

// Exceptions.
func NewIllegalTransactionStateException(msg string) error { return fmt.Errorf("%s", msg) }
func NewInvalidIsolationLevelException(msg string) error   { return fmt.Errorf("%s", msg) }
func NewUnexpectedRollbackException(msg string, cause error) error {
	return fmt.Errorf("%s: %v", msg, cause)
}

// isRollbackException is a stub.
func isRollbackException(err error) bool { return false }

// Transaction synchronization helpers.
func transactionSynchronizationManagerIsSynchronizationActive() bool { return false }
func transactionSynchronizationManagerIsActualTransactionActive() bool { return false }
func transactionSynchronizationManagerIsCurrentTransactionReadOnly() bool { return false }
func transactionSynchronizationManagerGetCurrentTransactionName() string { return "" }
func transactionSynchronizationManagerRegisterSynchronization(f func(int)) {}

// Ready queue helpers.
type readyQueue struct{}
func (q *readyQueue) PushBack(interface{}) {}
func (q *readyQueue) PollFirst() interface{} { return nil }
func (q *readyQueue) IsEmpty() bool { return true }
func readyQueueFromContext(ctx interface{}) *readyQueue { return &readyQueue{} }

// doCommitSuper stub on ExtendedJpaTransactionManager.
func (m *ExtendedJpaTransactionManager) doCommitSuper(status TransactionStatus) error { return nil }
