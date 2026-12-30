package cache

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/command"
	cachedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/data"
	service "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/service"
)

// CacheApiResource exposes the REST endpoints for cache management.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. Register the routes in your router as:
//
//	GET  /v1/caches
//	PUT  /v1/caches
//
// The class-level description (tag) is documentation only:
//
//	The following settings are possible for cache:
//	No Caching: caching turned off
//	Single node: caching on for single instance deployments of platform
//	(works for multiple tenants but only one tomcat). By default caching is
//	set to No Caching. Switching between caches results in the cache being
//	cleared e.g. from single node to no cache and back again would clear
//	down the single node cache.
type CacheApiResource struct {
	cacheService *service.RuntimeDelegatingCacheManager
	dispatcher   *core.CommandDispatcher
}

func NewCacheApiResource(
	cacheService *service.RuntimeDelegatingCacheManager,
	dispatcher *core.CommandDispatcher,
) *CacheApiResource {
	return &CacheApiResource{
		cacheService: cacheService,
		dispatcher:   dispatcher,
	}
}

// RetrieveAll handles GET /v1/caches and returns the list of cache types.
func (r *CacheApiResource) RetrieveAll() ([]*cachedata.CacheData, error) {
	return r.cacheService.RetrieveAll()
}

// SwitchCache handles PUT /v1/caches and switches the cache to the chosen one.
func (r *CacheApiResource) SwitchCache(request *cachedata.CacheSwitchRequest) (*cachedata.CacheSwitchResponse, error) {
	cmd := command.NewCacheSwitchCommand()
	cmd.SetPayload(request)

	response, err := r.dispatcher.Dispatch(cmd)
	if err != nil {
		return nil, err
	}
	return response.(*cachedata.CacheSwitchResponse), nil
}
