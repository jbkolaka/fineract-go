package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	businessdateData "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/exception"
)

type BusinessDateWritePlatformServiceImpl struct {
	repository    domain.BusinessDateRepository
	configuration BusinessDateConfiguration
	tenantDate    TenantDateProvider
}

func NewBusinessDateWritePlatformService(
	repository domain.BusinessDateRepository,
	configuration BusinessDateConfiguration,
	tenantDate TenantDateProvider,
) (*BusinessDateWritePlatformServiceImpl, error) {
	if repository == nil || configuration == nil || tenantDate == nil {
		return nil, fmt.Errorf("business date repository, configuration and tenant date provider are required")
	}
	return &BusinessDateWritePlatformServiceImpl{
		repository: repository, configuration: configuration, tenantDate: tenantDate,
	}, nil
}

func (s *BusinessDateWritePlatformServiceImpl) UpdateBusinessDate(
	ctx context.Context,
	businessDate businessdateData.BusinessDateDTO,
) (businessdateData.BusinessDateDTO, error) {
	err := s.repository.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.adjustDate(txCtx, &businessDate)
	})
	if err != nil {
		return businessdateData.BusinessDateDTO{}, err
	}
	return businessDate, nil
}

func (s *BusinessDateWritePlatformServiceImpl) IncreaseDateByTypeByOneDay(
	ctx context.Context,
	dateType domain.BusinessDateType,
) error {
	return s.repository.WithinTransaction(ctx, func(txCtx context.Context) error {
		businessDate, err := s.repository.FindByType(txCtx, dateType)
		switch {
		case err == nil && businessDate != nil:
			businessDate.Date = dateOnly(businessDate.Date)
		case errors.Is(err, domain.ErrBusinessDateNotFound) || (err == nil && businessDate == nil):
			date, dateErr := s.tenantDate(txCtx)
			if dateErr != nil {
				return dateErr
			}
			businessDate = &domain.BusinessDate{Type: dateType, Date: dateOnly(date)}
		case err != nil:
			return err
		}
		dto := businessdateData.BusinessDateDTO{
			Type: dateType, Description: dateType.Description(), Date: businessDate.Date.AddDate(0, 0, 1),
		}
		return s.adjustDate(txCtx, &dto)
	})
}

func (s *BusinessDateWritePlatformServiceImpl) adjustDate(ctx context.Context, businessDate *businessdateData.BusinessDateDTO) error {
	if businessDate == nil {
		return fmt.Errorf("business date is nil")
	}
	if !businessDate.Type.Valid() || businessDate.Date.IsZero() {
		return fmt.Errorf("business date type and date are required")
	}
	businessDate.Description = businessDate.Type.Description()
	enabled, err := s.configuration.IsBusinessDateEnabled(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return &exception.BusinessDateActionException{
			ViolationCode: "business.date.is.not.enabled",
			Message:       "Business date functionality is not enabled",
		}
	}
	businessDate.Date = dateOnly(businessDate.Date)
	if err := s.updateOrCreateBusinessDate(ctx, businessDate); err != nil {
		return err
	}
	adjustCOB, err := s.configuration.IsCOBDateAdjustmentEnabled(ctx)
	if err != nil {
		return err
	}
	if adjustCOB && businessDate.Type == domain.BusinessDateTypeBusinessDate {
		cobDate := businessdateData.BusinessDateDTO{
			Type: domain.BusinessDateTypeCOBDate, Description: domain.BusinessDateTypeCOBDate.Description(),
			Date: businessDate.Date.AddDate(0, 0, -1),
		}
		if err := s.updateOrCreateBusinessDate(ctx, &cobDate); err != nil {
			return err
		}
		businessDate.AddAllChanges(cobDate.Changes)
	}
	return nil
}

func (s *BusinessDateWritePlatformServiceImpl) updateOrCreateBusinessDate(
	ctx context.Context,
	dto *businessdateData.BusinessDateDTO,
) error {
	entity, err := s.repository.FindByType(ctx, dto.Type)
	if err != nil && !errors.Is(err, domain.ErrBusinessDateNotFound) {
		return err
	}
	if errors.Is(err, domain.ErrBusinessDateNotFound) || entity == nil {
		entity, err = domain.NewBusinessDate(dto.Type, dto.Date)
		if err != nil {
			return err
		}
		entity, err = s.repository.Save(ctx, entity)
		if err != nil {
			return err
		}
		dto.AddChange(dto.Type, entity.Date)
		return nil
	}
	if !dateOnly(entity.Date).Equal(dateOnly(dto.Date)) {
		if err := entity.SetDate(dto.Date); err != nil {
			return err
		}
		entity, err = s.repository.Save(ctx, entity)
		if err != nil {
			return err
		}
		dto.AddChange(entity.Type, entity.Date)
	}
	return nil
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
