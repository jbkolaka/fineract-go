package service

import (
	"time"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/entityaccess/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/entityaccess/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/entityaccess/exception"
)

type FineractEntityRelationData = data.FineractEntityRelationData
type FineractEntityToEntityMappingData = data.FineractEntityToEntityMappingData
type FineractEntityType = domain.FineractEntityType
type FineractEntityAccessType = domain.FineractEntityAccessType
type FineractOfficeEntityAccessData = data.FineractOfficeEntityAccessData

type FineractEntityRelationRepositoryWrapper = domain.FineractEntityRelationRepositoryWrapper
type FineractEntityRelationRepository = domain.FineractEntityRelationRepository
type FineractEntityToEntityMappingRepository = domain.FineractEntityToEntityMappingRepository

var NewFineractOfficeEntityAccessDataFrom = data.NewFineractOfficeEntityAccessDataFrom
var NewMap = domain.NewMap
var GetMappingTypes = data.GetMappingTypes
var GetRelatedEntitiesFull = data.GetRelatedEntitiesFull
var GetRelatedEntities = data.GetRelatedEntities
type FineractEntityToEntityMappingRepositoryWrapper = domain.FineractEntityToEntityMappingRepositoryWrapper
type FineractEntityDataValidator = data.FineractEntityDataValidator
type FineractEntityToEntityMapping = domain.FineractEntityToEntityMapping
type FineractEntityToEntityMappingIdsView = data.FineractEntityToEntityMappingIdsView
type LocalDateArray = data.LocalDateArray

var NewFineractEntityToEntityMappingDateError = exception.NewFineractEntityToEntityMappingDateError

func isDateBefore(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()
	t1 := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return t1.Before(t2)
}
