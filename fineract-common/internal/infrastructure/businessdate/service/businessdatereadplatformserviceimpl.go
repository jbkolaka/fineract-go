package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	businessdateData "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/mapper"
)

type BusinessDateReadPlatformServiceImpl struct {
	repository    domain.BusinessDateRepository
	mapper        mapper.BusinessDateMapper
	configuration BusinessDateConfiguration
	tenantDate    TenantDateProvider
}

func NewBusinessDateReadPlatformService(
	repository domain.BusinessDateRepository,
	dateMapper mapper.BusinessDateMapper,
	configuration BusinessDateConfiguration,
	tenantDate TenantDateProvider,
) (*BusinessDateReadPlatformServiceImpl, error) {
	if repository == nil || configuration == nil || tenantDate == nil {
		return nil, fmt.Errorf("business date repository, configuration and tenant date provider are required")
	}
	return &BusinessDateReadPlatformServiceImpl{
		repository: repository, mapper: dateMapper, configuration: configuration, tenantDate: tenantDate,
	}, nil
}

func (s *BusinessDateReadPlatformServiceImpl) FindAll(ctx context.Context) ([]businessdateData.BusinessDateDTO, error) {
	entities, err := s.repository.FindAllBusinessDates(ctx)
	if err != nil {
		return nil, err
	}
	return s.mapper.MapEntities(entities), nil
}

func (s *BusinessDateReadPlatformServiceImpl) FindByType(ctx context.Context, value string) (businessdateData.BusinessDateDTO, error) {
	dateType, ok := domain.BusinessDateTypeFromString(value)
	if !ok {
		return businessdateData.BusinessDateDTO{}, exception.BusinessDateNotExist(value, nil)
	}
	entity, err := s.repository.FindByType(ctx, dateType)
	if err != nil {
		if errors.Is(err, domain.ErrBusinessDateNotFound) {
			return businessdateData.BusinessDateDTO{}, exception.BusinessDateNotFound(value)
		}
		return businessdateData.BusinessDateDTO{}, err
	}
	if entity == nil {
		return businessdateData.BusinessDateDTO{}, exception.BusinessDateNotFound(value)
	}
	return s.mapper.MapEntity(entity), nil
}

func (s *BusinessDateReadPlatformServiceImpl) GetBusinessDates(ctx context.Context) (map[domain.BusinessDateType]time.Time, error) {
	tenantDate, err := s.tenantDate(ctx)
	if err != nil {
		return nil, err
	}
	dates := map[domain.BusinessDateType]time.Time{
		domain.BusinessDateTypeBusinessDate: dateOnly(tenantDate),
		domain.BusinessDateTypeCOBDate:      dateOnly(tenantDate),
	}
	enabled, err := s.configuration.IsBusinessDateEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return dates, nil
	}
	businessDates, err := s.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, businessDate := range businessDates {
		dates[businessDate.Type] = dateOnly(businessDate.Date)
	}
	return dates, nil
}
