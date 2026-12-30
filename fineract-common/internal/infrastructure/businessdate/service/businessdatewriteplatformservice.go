package service

import (
	"context"

	businessdateData "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

type BusinessDateWritePlatformService interface {
	UpdateBusinessDate(context.Context, businessdateData.BusinessDateDTO) (businessdateData.BusinessDateDTO, error)
	IncreaseDateByTypeByOneDay(context.Context, domain.BusinessDateType) error
}
