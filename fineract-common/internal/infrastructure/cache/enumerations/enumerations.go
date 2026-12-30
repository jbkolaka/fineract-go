package enumerations

import (
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CacheTypeEnumOptionData returns an EnumOptionData for the given cache type.
func CacheTypeEnumOptionData(cacheType cachedomain.CacheType) *data.EnumOptionData {
	return cacheTypeEnumOptionData(cacheType)
}

// CacheTypeAsEnumOptionData returns an EnumOptionData for the given cache type.
func CacheTypeAsEnumOptionData(cacheType cachedomain.CacheType) *data.EnumOptionData {
	return cacheTypeEnumOptionData(cacheType)
}

func cacheTypeEnumOptionData(cacheType cachedomain.CacheType) *data.EnumOptionData {
	switch cacheType {
	case cachedomain.CacheTypeNoCache:
		return data.NewEnumOptionData(int64(cacheType.Value()), cacheType.Code(), "No cache")
	case cachedomain.CacheTypeSingleNode:
		return data.NewEnumOptionData(int64(cacheType.Value()), cacheType.Code(), "Single node")
	case cachedomain.CacheTypeMultiNode:
		return data.NewEnumOptionData(int64(cacheType.Value()), cacheType.Code(), "Multi node")
	default:
		return data.NewEnumOptionData(int64(cachedomain.CacheTypeInvalid.Value()), cachedomain.CacheTypeInvalid.Code(), "Invalid")
	}
}
