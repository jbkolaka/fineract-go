package jpa

import (
	config "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
	jpa "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config/jpa"
)

type FineractProperties = config.FineractProperties

type EntityManagerFactoryCustomizer = jpa.EntityManagerFactoryCustomizer
type PersistenceUnitPostProcessor = jpa.PersistenceUnitPostProcessor
type Session = jpa.Session
type SessionCustomizer = jpa.SessionCustomizer
const (
	SessionLogFineLabel               = jpa.SessionLogFineLabel
	PersistenceUnitPropertiesSessionCustomizer = jpa.PersistenceUnitPropertiesSessionCustomizer
	PersistenceUnitPropertiesLoggingParameters = jpa.PersistenceUnitPropertiesLoggingParameters
	EntityManagerFactoryType          = 0
)
// alias type
type EntityManagerFactoryTypeAlias = interface{}
var _ = EntityManagerFactoryTypeAlias(nil)

func EntityManagerFactoryUtilsGetTransactionalEntityManager(x interface{}) interface{} { return jpa.EntityManagerFactoryUtilsGetTransactionalEntityManager(x) }
func CurrentEntityManagerGetUnitOfWork() interface {
	GetCurrentChanges() interface{}
} { return jpa.CurrentEntityManagerGetUnitOfWork() }
