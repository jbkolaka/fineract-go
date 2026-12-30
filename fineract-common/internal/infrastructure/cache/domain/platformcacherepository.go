package domain

// PlatformCacheRepository is the repository for PlatformCache.
type PlatformCacheRepository interface {
	JpaRepository[*PlatformCache, int64]
	JpaSpecificationExecutor[*PlatformCache]
}
