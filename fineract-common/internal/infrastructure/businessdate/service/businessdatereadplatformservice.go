package service

import (
	"context"
	"time"

	businessdateData "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

type BusinessDateReadPlatformService interface {
	FindAll(context.Context) ([]businessdateData.BusinessDateDTO, error)
	FindByType(context.Context, string) (businessdateData.BusinessDateDTO, error)
	GetBusinessDates(context.Context) (map[domain.BusinessDateType]time.Time, error)
}

type BusinessDateConfiguration interface {
	IsBusinessDateEnabled(context.Context) (bool, error)
	IsCOBDateAdjustmentEnabled(context.Context) (bool, error)
}

type TenantDateProvider func(context.Context) (time.Time, error)
