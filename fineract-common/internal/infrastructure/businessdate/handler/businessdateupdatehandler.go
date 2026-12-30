package handler

import (
	"context"
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/mapper"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/service"
)

type BusinessDateUpdateHandler struct {
	writeService service.BusinessDateWritePlatformService
	mapper       mapper.BusinessDateMapper
}

func NewBusinessDateUpdateHandler(
	writeService service.BusinessDateWritePlatformService,
	dateMapper mapper.BusinessDateMapper,
) (*BusinessDateUpdateHandler, error) {
	if writeService == nil {
		return nil, fmt.Errorf("business date write service is required")
	}
	return &BusinessDateUpdateHandler{writeService: writeService, mapper: dateMapper}, nil
}

func (h *BusinessDateUpdateHandler) Handle(
	ctx context.Context,
	request *api.BusinessDateUpdateRequest,
) (api.BusinessDateUpdateResponse, error) {
	dto, err := h.mapper.MapUpdateRequest(request)
	if err != nil {
		return api.BusinessDateUpdateResponse{}, err
	}
	dto, err = h.writeService.UpdateBusinessDate(ctx, dto)
	if err != nil {
		return api.BusinessDateUpdateResponse{}, err
	}
	return h.mapper.MapUpdateResponse(dto), nil
}
