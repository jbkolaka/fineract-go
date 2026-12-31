package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	bdapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/mapper"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/service"
)

const businessDatePath = "/v1/businessdate"

type BusinessDateAPIResource struct {
	readService service.BusinessDateReadPlatformService
	update      *handler.BusinessDateUpdateHandler
	mapper      mapper.BusinessDateMapper
}

func NewBusinessDateAPIResource(
	readService service.BusinessDateReadPlatformService,
	updateHandler *handler.BusinessDateUpdateHandler,
	dateMapper mapper.BusinessDateMapper,
) (*BusinessDateAPIResource, error) {
	if readService == nil || updateHandler == nil {
		return nil, fmt.Errorf("business date read and update services are required")
	}
	return &BusinessDateAPIResource{readService: readService, update: updateHandler, mapper: dateMapper}, nil
}

func (a *BusinessDateAPIResource) RegisterRoutes(mux *http.ServeMux) error {
	if mux == nil {
		return fmt.Errorf("HTTP mux is required")
	}
	mux.HandleFunc("GET "+businessDatePath, a.list)
	mux.HandleFunc("GET "+businessDatePath+"/{type}", a.get)
	mux.HandleFunc("POST "+businessDatePath, a.updateBusinessDate)
	return nil
}

func (a *BusinessDateAPIResource) list(w http.ResponseWriter, r *http.Request) {
	dates, err := a.readService.FindAll(r.Context())
	if err != nil {
		writeBusinessDateError(w, err)
		return
	}
	writeBusinessDateJSON(w, http.StatusOK, a.mapper.MapFetchResponses(dates))
}

func (a *BusinessDateAPIResource) get(w http.ResponseWriter, r *http.Request) {
	result, err := a.readService.FindByType(r.Context(), r.PathValue("type"))
	if err != nil {
		writeBusinessDateError(w, err)
		return
	}
	writeBusinessDateJSON(w, http.StatusOK, a.mapper.MapFetchResponse(result))
}

func (a *BusinessDateAPIResource) updateBusinessDate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request bdapi.BusinessDateUpdateRequest
	if err := decoder.Decode(&request); err != nil {
		writeBusinessDateError(w, &core.InvalidJsonException{})
		return
	}
	if err := ensureJSONEnd(decoder); err != nil {
		writeBusinessDateError(w, &core.InvalidJsonException{})
		return
	}
	response, err := a.update.Handle(r.Context(), &request)
	if err != nil {
		writeBusinessDateError(w, err)
		return
	}
	writeBusinessDateJSON(w, http.StatusOK, response)
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return fmt.Errorf("request contains more than one JSON value")
	}
	return err
}

func writeBusinessDateError(w http.ResponseWriter, err error) {
	if httpError, ok := core.ToHTTPError(err); ok {
		writeBusinessDateJSON(w, httpError.Status(), httpError.GlobalErrorResponse())
		return
	}
	response := core.NewGlobalErrorResponse(http.StatusInternalServerError, "error.msg.internal.server.error",
		"Internal server error.", "An unexpected error occurred.", nil)
	writeBusinessDateJSON(w, http.StatusInternalServerError, response)
}

func writeBusinessDateJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "failed to encode business date response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Error("failed to write business date response", "error", err)
	}
}
