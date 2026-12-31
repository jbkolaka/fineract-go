package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const ProfileTest = "test"

type FineractModeProperties struct {
	ReadEnabled         bool
	WriteEnabled        bool
	BatchWorkerEnabled  bool
	BatchManagerEnabled bool
}

type FineractProperties struct {
	Mode *FineractModeProperties
}

type InstanceModeApiResource struct {
	fineractProperties *FineractProperties
}

func NewInstanceModeApiResource(fineractProperties *FineractProperties) *InstanceModeApiResource {
	return &InstanceModeApiResource{
		fineractProperties: fineractProperties,
	}
}

func (res *InstanceModeApiResource) AfterPropertiesSet() error {
	slog.Warn("------------------------------------------------------------")
	slog.Warn("                                                            ")
	slog.Warn("DO NOT USE THIS IN PRODUCTION!")
	slog.Warn("Instance type changing feature is enabled")
	slog.Warn("DO NOT USE THIS IN PRODUCTION!")
	slog.Warn("                                                            ")
	slog.Warn("------------------------------------------------------------")
	return nil
}

// RegisterRoutes registers the endpoint only when the "test" profile is active
func (res *InstanceModeApiResource) RegisterRoutes(mux *http.ServeMux, activeProfiles []string) {
	isTestProfile := false
	for _, profile := range activeProfiles {
		if profile == ProfileTest {
			isTestProfile = true
			break
		}
	}
	if !isTestProfile {
		return
	}

	mux.HandleFunc("PUT /v1/instance-mode", res.ChangeMode)
}

func (res *InstanceModeApiResource) ChangeMode(w http.ResponseWriter, r *http.Request) {
	var request ChangeInstanceModeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	slog.Warn("------------------------------------------------------------")
	slog.Warn("                                                            ")
	slog.Warn("Changing instance mode according to the request parameters", "request", request)
	slog.Warn("                                                            ")
	slog.Warn("------------------------------------------------------------")

	res.fineractProperties.Mode.ReadEnabled = request.ReadEnabled
	res.fineractProperties.Mode.WriteEnabled = request.WriteEnabled
	res.fineractProperties.Mode.BatchWorkerEnabled = request.BatchWorkerEnabled
	res.fineractProperties.Mode.BatchManagerEnabled = request.BatchManagerEnabled

	w.WriteHeader(http.StatusOK)
}
