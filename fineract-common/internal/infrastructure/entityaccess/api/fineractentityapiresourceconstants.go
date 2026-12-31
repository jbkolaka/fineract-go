package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

type AppUser interface {
	ValidateHasReadPermission(resourceName string) error
}

type PlatformSecurityContext interface {
	AuthenticatedUser(ctx context.Context) (AppUser, error)
}

type FineractEntityRelationData struct {
	// Fields populated by FineractEntityAccessReadService
}

type FineractEntityToEntityMappingData struct {
	// Fields populated by FineractEntityAccessReadService
}

type CommandProcessingResult struct {
	// Fields populated by PortfolioCommandSourceWritePlatformService
}

type CommandWrapper struct {
	// Command metadata and JSON payload
}

type CommandWrapperBuilder interface {
	CreateMap(relId int64) CommandWrapperBuilder
	UpdateMap(mapId int64) CommandWrapperBuilder
	DeleteMap(mapId int64) CommandWrapperBuilder
	WithJson(jsonBody string) CommandWrapperBuilder
	Build() CommandWrapper
}

type FineractEntityAccessReadService interface {
	RetrieveAllSupportedMappingTypes(ctx context.Context) ([]FineractEntityRelationData, error)
	RetrieveOneMapping(ctx context.Context, mapId int64) ([]FineractEntityToEntityMappingData, error)
	RetrieveEntityToEntityMappings(ctx context.Context, mapId, fromId, toId int64) ([]FineractEntityToEntityMappingData, error)
}

type PortfolioCommandSourceWritePlatformService interface {
	LogCommandSource(ctx context.Context, commandRequest CommandWrapper) (CommandProcessingResult, error)
}

type FineractEntityApiResource struct {
	context                            PlatformSecurityContext
	readPlatformService                FineractEntityAccessReadService
	commandsSourceWritePlatformService PortfolioCommandSourceWritePlatformService
	newCommandWrapperBuilder           func() CommandWrapperBuilder
}

func NewFineractEntityApiResource(
	context PlatformSecurityContext,
	readPlatformService FineractEntityAccessReadService,
	commandsSourceWritePlatformService PortfolioCommandSourceWritePlatformService,
	newCommandWrapperBuilder func() CommandWrapperBuilder,
) *FineractEntityApiResource {
	return &FineractEntityApiResource{
		context:                            context,
		readPlatformService:                readPlatformService,
		commandsSourceWritePlatformService: commandsSourceWritePlatformService,
		newCommandWrapperBuilder:           newCommandWrapperBuilder,
	}
}

func (res *FineractEntityApiResource) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/entitytoentitymapping", res.RetrieveAll)
	mux.HandleFunc("GET /v1/entitytoentitymapping/{mapId}", res.RetrieveOne)
	mux.HandleFunc("GET /v1/entitytoentitymapping/{mapId}/{fromId}/{toId}", res.GetEntityToEntityMappings)
	mux.HandleFunc("POST /v1/entitytoentitymapping/{relId}", res.CreateMap)
	mux.HandleFunc("PUT /v1/entitytoentitymapping/{mapId}", res.UpdateMap)
	mux.HandleFunc("DELETE /v1/entitytoentitymapping/{mapId}", res.Delete)
}

func (res *FineractEntityApiResource) RetrieveAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, err := res.context.AuthenticatedUser(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if err := user.ValidateHasReadPermission(EntityMappingResourceName); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	result, err := res.readPlatformService.RetrieveAllSupportedMappingTypes(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (res *FineractEntityApiResource) RetrieveOne(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mapId, err := strconv.ParseInt(r.PathValue("mapId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid mapId", http.StatusBadRequest)
		return
	}

	user, err := res.context.AuthenticatedUser(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if err := user.ValidateHasReadPermission(EntityMappingResourceName); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	result, err := res.readPlatformService.RetrieveOneMapping(ctx, mapId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (res *FineractEntityApiResource) GetEntityToEntityMappings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mapId, err := strconv.ParseInt(r.PathValue("mapId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid mapId", http.StatusBadRequest)
		return
	}
	fromId, err := strconv.ParseInt(r.PathValue("fromId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid fromId", http.StatusBadRequest)
		return
	}
	toId, err := strconv.ParseInt(r.PathValue("toId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid toId", http.StatusBadRequest)
		return
	}

	user, err := res.context.AuthenticatedUser(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if err := user.ValidateHasReadPermission(EntityMappingResourceName); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	result, err := res.readPlatformService.RetrieveEntityToEntityMappings(ctx, mapId, fromId, toId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (res *FineractEntityApiResource) CreateMap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	relId, err := strconv.ParseInt(r.PathValue("relId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid relId", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	commandRequest := res.newCommandWrapperBuilder().
		CreateMap(relId).
		WithJson(string(bodyBytes)).
		Build()

	result, err := res.commandsSourceWritePlatformService.LogCommandSource(ctx, commandRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (res *FineractEntityApiResource) UpdateMap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mapId, err := strconv.ParseInt(r.PathValue("mapId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid mapId", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	commandRequest := res.newCommandWrapperBuilder().
		UpdateMap(mapId).
		WithJson(string(bodyBytes)).
		Build()

	result, err := res.commandsSourceWritePlatformService.LogCommandSource(ctx, commandRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (res *FineractEntityApiResource) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	mapId, err := strconv.ParseInt(r.PathValue("mapId"), 10, 64)
	if err != nil {
		http.Error(w, "invalid mapId", http.StatusBadRequest)
		return
	}

	commandRequest := res.newCommandWrapperBuilder().
		DeleteMap(mapId).
		Build()

	result, err := res.commandsSourceWritePlatformService.LogCommandSource(ctx, commandRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
