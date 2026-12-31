package jpa

import (
	config "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	persistence "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/persistence"
)

type FineractProperties = config.FineractProperties

// PersistenceUnitPostProcessor is a no-op post processor interface.
type PersistenceUnitPostProcessor interface{}

// Session and related helpers.
type Session struct{}
func (s *Session) GetDescriptors() []*descriptor { return nil }
type descriptor struct{}
func (d *descriptor) GetQueryManager() *queryManager { return nil }
type queryManager struct{}
func (q *queryManager) SetExpressionQueryCacheMaxSize(int) {}
func (q *queryManager) SetUpdateCallCacheSize(int) {}

type SessionCustomizer func(*Session)

const (
	SessionLogFineLabel = "FINE"
	PersistenceUnitPropertiesSessionCustomizer = "eclipselink.session.customizer"
	PersistenceUnitPropertiesLoggingParameters = "eclipselink.logging.parameters"
)

type EntityManagerFactoryType = interface{}

func EntityManagerFactoryUtilsGetTransactionalEntityManager(interface{}) interface{} { return nil }
func CurrentEntityManagerGetUnitOfWork() interface {
	GetCurrentChanges() interface{}
} { return nil }

// Transaction types alias to config/persistence.
type PlatformTransactionManager = config.PlatformTransactionManager
type TransactionTemplate = config.TransactionTemplate
type TransactionManagerCustomizersProvider = config.TransactionManagerCustomizersProvider
type TransactionLifecycleCallback = config.TransactionLifecycleCallback
const PropagationRequiresNew = config.PropagationRequiresNew

func NewExtendedJpaTransactionManager(readOnly bool) *persistence.ExtendedJpaTransactionManager {
	return persistence.NewExtendedJpaTransactionManager(readOnly)
}
func NewTransactionTemplate(manager PlatformTransactionManager) *TransactionTemplate {
	return config.NewTransactionTemplate(manager)
}
