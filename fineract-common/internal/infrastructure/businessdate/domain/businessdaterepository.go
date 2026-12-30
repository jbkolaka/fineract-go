package domain

import (
	"context"
	"errors"
)

var ErrBusinessDateNotFound = errors.New("business date not found")

type BusinessDateRepository interface {
	WithinTransaction(context.Context, func(context.Context) error) error
	FindByType(context.Context, BusinessDateType) (*BusinessDate, error)
	FindAllBusinessDates(context.Context) ([]BusinessDate, error)
	Save(context.Context, *BusinessDate) (*BusinessDate, error)
}
