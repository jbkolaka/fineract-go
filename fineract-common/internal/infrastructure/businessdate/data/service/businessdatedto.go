package service

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

type BusinessDateDTO struct {
	Description string
	Type        domain.BusinessDateType
	Date        time.Time
	Changes     map[domain.BusinessDateType]time.Time
}

func (dto *BusinessDateDTO) AddChange(dateType domain.BusinessDateType, date time.Time) {
	if dto.Changes == nil {
		dto.Changes = make(map[domain.BusinessDateType]time.Time)
	}
	dto.Changes[dateType] = dateOnly(date)
}

func (dto *BusinessDateDTO) AddAllChanges(changes map[domain.BusinessDateType]time.Time) {
	for dateType, date := range changes {
		dto.AddChange(dateType, date)
	}
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
