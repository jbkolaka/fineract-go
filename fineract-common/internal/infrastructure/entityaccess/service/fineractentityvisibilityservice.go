package service

import "context"

type FineractEntityVisibilityService interface {
	FilterVisibleToOfficeIfGlobalConfigEnabled(
		ctx context.Context,
		accessType *FineractEntityAccessType,
		officeID *int64,
		entities []any,
		idExtractor func(any) int64,
	) ([]any, error)

	IsVisibleToOfficeIfGlobalConfigEnabled(
		ctx context.Context,
		accessType *FineractEntityAccessType,
		officeID *int64,
		entityID int64,
	) (bool, error)

	CheckConfigurationAndAddProductRestrictionsForUserOffice(
		ctx context.Context,
		fineractEntityAccessType *FineractEntityAccessType,
		productOrChargeID int64,
	) error
}
