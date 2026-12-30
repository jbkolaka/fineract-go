package handler

import (
	"log"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	cachedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/data"
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	cacheservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/service"
)

// CacheSwitchCommandHandler handles the cache switch command.
type CacheSwitchCommandHandler struct {
	cacheService cacheservice.CacheWritePlatformService
}

func NewCacheSwitchCommandHandler(cacheService cacheservice.CacheWritePlatformService) *CacheSwitchCommandHandler {
	return &CacheSwitchCommandHandler{cacheService: cacheService}
}

var _ core.CommandHandler[*cachedata.CacheSwitchRequest, *cachedata.CacheSwitchResponse] = (*CacheSwitchCommandHandler)(nil)

// Handle processes the cache switch command.
//
// In Java this is annotated with @Retry(name = "commandCacheSwitch", fallbackMethod = "fallback")
// and @Transactional. Go has no annotation-based retry or transaction management;
// the retry policy and transaction boundary are managed by the caller (e.g. the
// command dispatcher or a middleware), so they are not represented here.
func (h *CacheSwitchCommandHandler) Handle(command *core.Command[*cachedata.CacheSwitchRequest]) (*cachedata.CacheSwitchResponse, error) {
	request := command.Payload()
	cacheTypeValue := 0
	if request.CacheType != nil {
		cacheTypeValue = *request.CacheType
	}
	cacheType := cachedomain.CacheTypeFromInt(cacheTypeValue)
	changes, err := h.cacheService.SwitchToCache(cacheType)
	if err != nil {
		return h.Fallback(command, err)
	}

	return &cachedata.CacheSwitchResponse{
		CacheType: request.CacheType,
		Changes:   changes,
	}, nil
}

// Fallback handles errors from Handle, matching the Java fallbackMethod.
// Note: the fallback method needs to be on the same type.
func (h *CacheSwitchCommandHandler) Fallback(command *core.Command[*cachedata.CacheSwitchRequest], t error) (*cachedata.CacheSwitchResponse, error) {
	log.Printf("warn: Cache switch command failed, applying fallback: %v", t)
	return nil, t
}
