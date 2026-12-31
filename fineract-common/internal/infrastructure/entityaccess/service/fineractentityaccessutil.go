package service

import (
	"context"
	"time"
)

const (
	OfficeSpecificProductsEnabled = "office-specific-products-enabled"
	RestrictProductsToUserOffice  = "restrict-products-to-user-office"
)

type GlobalConfigurationPropertyData struct {
	Enabled bool
}

type GlobalConfigurationRepositoryWrapper interface {
	FindOneByNameWithNotFoundDetection(ctx context.Context, name string) (GlobalConfigurationPropertyData, error)
}

type CodeValueReadPlatformService interface{}

type CodeValueRepositoryWrapper interface{}

type FineractEntityAccessUtil struct {
	context                                 PlatformSecurityContext
	globalConfigurationRepository           GlobalConfigurationRepositoryWrapper
	codeValueReadPlatformService            CodeValueReadPlatformService
	codeValueRepository                     CodeValueRepositoryWrapper
	fineractEntityAccessReadService         FineractEntityAccessReadService
	fineractEntityRelationRepositoryWrapper FineractEntityRelationRepositoryWrapper
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository
	cache                                   CacheStore
}

func NewFineractEntityAccessUtil(
	context PlatformSecurityContext,
	globalConfigurationRepository GlobalConfigurationRepositoryWrapper,
	codeValueReadPlatformService CodeValueReadPlatformService,
	codeValueRepository CodeValueRepositoryWrapper,
	fineractEntityAccessReadService FineractEntityAccessReadService,
	fineractEntityRelationRepositoryWrapper FineractEntityRelationRepositoryWrapper,
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository,
	cache CacheStore,
) *FineractEntityAccessUtil {
	return &FineractEntityAccessUtil{
		context:                                 context,
		globalConfigurationRepository:           globalConfigurationRepository,
		codeValueReadPlatformService:            codeValueReadPlatformService,
		codeValueRepository:                     codeValueRepository,
		fineractEntityAccessReadService:         fineractEntityAccessReadService,
		fineractEntityRelationRepositoryWrapper: fineractEntityRelationRepositoryWrapper,
		fineractEntityToEntityMappingRepository: fineractEntityToEntityMappingRepository,
		cache:                                   cache,
	}
}

func (u *FineractEntityAccessUtil) CheckConfigurationAndAddProductRestrictionsForUserOffice(
	ctx context.Context,
	fineractEntityAccessType *FineractEntityAccessType,
	productOrChargeID int64,
) error {
	if u.cache != nil {
		defer u.cache.EvictAll(OfficeEntityAccessCacheName)
	}

	thisUser, err := u.context.AuthenticatedUser(ctx)
	if err != nil {
		return err
	}

	property, err := u.globalConfigurationRepository.FindOneByNameWithNotFoundDetection(ctx, OfficeSpecificProductsEnabled)
	if err != nil {
		return err
	}

	if property.Enabled {
		restrictToUserOfficeProperty, err := u.globalConfigurationRepository.FindOneByNameWithNotFoundDetection(ctx, RestrictProductsToUserOffice)
		if err != nil {
			return err
		}

		if restrictToUserOfficeProperty.Enabled {
			officeID := thisUser.GetOffice().ID
			var startDateForMapping *time.Time = nil
			var endDateForMapping *time.Time = nil

			fineractEntityRelation, err := u.fineractEntityRelationRepositoryWrapper.FindOneByCodeName(ctx, fineractEntityAccessType.Str)
			if err != nil {
				return err
			}

			relID := fineractEntityRelation.ID
			mapID, err := u.fineractEntityRelationRepositoryWrapper.FindOneWithNotFoundDetection(ctx, relID)
			if err != nil {
				return err
			}

			newMap := NewMap(mapID, &officeID, &productOrChargeID, startDateForMapping, endDateForMapping)
			if err := u.fineractEntityToEntityMappingRepository.Save(ctx, newMap); err != nil {
				return err
			}
		}
	}

	return nil
}

func FilterVisibleToOfficeIfGlobalConfigEnabled[T any](
	ctx context.Context,
	u *FineractEntityAccessUtil,
	accessType *FineractEntityAccessType,
	officeID *int64,
	entities []T,
	idExtractor func(T) int64,
) ([]T, error) {
	property, err := u.globalConfigurationRepository.FindOneByNameWithNotFoundDetection(ctx, OfficeSpecificProductsEnabled)
	if err != nil {
		return nil, err
	}
	if !property.Enabled {
		result := make([]T, len(entities))
		copy(result, entities)
		return result, nil
	}

	var access FineractOfficeEntityAccessData
	if officeID != nil {
		access, err = u.fineractEntityAccessReadService.RetrieveOfficeEntityAccess(ctx, accessType, *officeID, false)
	} else {
		user, userErr := u.context.AuthenticatedUser(ctx)
		if userErr != nil {
			return nil, userErr
		}
		access, err = u.fineractEntityAccessReadService.RetrieveOfficeEntityAccess(ctx, accessType, user.GetOffice().ID, true)
	}
	if err != nil {
		return nil, err
	}

	var filtered []T
	for _, entity := range entities {
		if access.IsVisible(idExtractor(entity)) {
			filtered = append(filtered, entity)
		}
	}
	return filtered, nil
}

func (u *FineractEntityAccessUtil) IsVisibleToOfficeIfGlobalConfigEnabled(
	ctx context.Context,
	accessType *FineractEntityAccessType,
	officeID *int64,
	entityID int64,
) (bool, error) {
	visible, err := FilterVisibleToOfficeIfGlobalConfigEnabled(
		ctx,
		u,
		accessType,
		officeID,
		[]int64{entityID},
		func(id int64) int64 { return id },
	)
	if err != nil {
		return false, err
	}
	return len(visible) > 0, nil
}
