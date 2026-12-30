package cache

import (
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CacheTypeEnumOptionData returns an EnumOptionData for the cache type id.
func CacheTypeEnumOptionData(id int) *data.EnumOptionData {
	return cacheTypeEnumOptionData(cachedomain.CacheTypeFromInt(id))
}

// CacheTypeAsEnumOptionData returns an EnumOptionData for the given CacheType.
func CacheTypeAsEnumOptionData(cacheType cachedomain.CacheType) *data.EnumOptionData {
	return cacheTypeEnumOptionData(cacheType)
}

func cacheTypeEnumOptionData(cacheType cachedomain.CacheType) *data.EnumOptionData {
	switch cacheType {
	case cachedomain.CacheTypeInvalid:
		return data.NewEnumOptionData(int64(cachedomain.CacheTypeInvalid.Value()), cachedomain.CacheTypeInvalid.Code(), "Invalid")
	case cachedomain.CacheTypeNoCache:
		return data.NewEnumOptionData(int64(cachedomain.CacheTypeNoCache.Value()), cachedomain.CacheTypeNoCache.Code(), "No cache")
	case cachedomain.CacheTypeSingleNode:
		return data.NewEnumOptionData(int64(cachedomain.CacheTypeSingleNode.Value()), cachedomain.CacheTypeSingleNode.Code(), "Single node")
	case cachedomain.CacheTypeMultiNode:
		return data.NewEnumOptionData(int64(cachedomain.CacheTypeMultiNode.Value()), cachedomain.CacheTypeMultiNode.Code(), "Multi node")
	}
	return data.NewEnumOptionData(int64(cachedomain.CacheTypeInvalid.Value()), cachedomain.CacheTypeInvalid.Code(), "Invalid")
}
