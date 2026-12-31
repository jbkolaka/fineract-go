package filter

import (
	"encoding/json"
	"net/http"
	"strings"
)

type FineractModeProperties struct {
	ReadEnabled         bool
	WriteEnabled        bool
	BatchWorkerEnabled  bool
	BatchManagerEnabled bool
}

type FineractProperties struct {
	Mode *FineractModeProperties
}

type ApiGlobalErrorResponse struct {
	DeveloperMessage         string `json:"developerMessage"`
	HTTPStatusCode           string `json:"httpStatusCode"`
	DefaultUserMessage       string `json:"defaultUserMessage"`
	UserMessageGlobalisation string `json:"userMessageGlobalisationCode"`
}

func InvalidInstanceTypeMethod(method string) ApiGlobalErrorResponse {
	return ApiGlobalErrorResponse{
		DeveloperMessage:         "Invalid instance type for method " + method,
		HTTPStatusCode:           "405",
		DefaultUserMessage:       "Invalid instance type for method " + method,
		UserMessageGlobalisation: "error.msg.invalid.instance.type.method",
	}
}

func (e ApiGlobalErrorResponse) ToJSON() string {
	b, err := json.Marshal(e)
	if err != nil {
		return "{}"
	}
	return string(b)
}

type ExceptionListItem struct {
	ModeFunction func(*FineractModeProperties) bool
	PathFunction func(string) bool
}

func newExceptionListItem(
	modeFunction func(*FineractModeProperties) bool,
	pathFunction func(string) bool,
) ExceptionListItem {
	return ExceptionListItem{
		ModeFunction: modeFunction,
		PathFunction: pathFunction,
	}
}

var exceptionList = []ExceptionListItem{
	newExceptionListItem(func(m *FineractModeProperties) bool { return m.BatchManagerEnabled }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/jobs") }),
	newExceptionListItem(func(m *FineractModeProperties) bool { return m.BatchManagerEnabled }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/scheduler") }),
	newExceptionListItem(func(m *FineractModeProperties) bool { return m.BatchManagerEnabled }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/loans/catch-up") }),
	newExceptionListItem(func(m *FineractModeProperties) bool { return m.BatchManagerEnabled }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/loans/is-catch-up-running") }),
	newExceptionListItem(func(m *FineractModeProperties) bool { return true }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/instance-mode") }),
	// Batches with all GET requests need to be allowed in read-only instances, hence this check will be
	// moved under the Api Resource.
	newExceptionListItem(func(m *FineractModeProperties) bool { return true }, func(pi string) bool { return strings.HasPrefix(pi, "/v1/batches") }),
}

type FineractInstanceModeApiFilter struct {
	fineractProperties *FineractProperties
}

func NewFineractInstanceModeApiFilter(fineractProperties *FineractProperties) *FineractInstanceModeApiFilter {
	return &FineractInstanceModeApiFilter{
		fineractProperties: fineractProperties,
	}
}

func (f *FineractInstanceModeApiFilter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.doFilterInternal(w, r, next)
	})
}

func (f *FineractInstanceModeApiFilter) doFilterInternal(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if f.isOnExceptionList(r) || f.isActuatorAPI(r) {
		f.proceed(next, w, r)
	} else {
		if f.isPathOnExceptionList(r) {
			f.reject(w, r)
		} else {
			if f.fineractProperties.Mode.ReadEnabled && f.isReadMethod(r) {
				f.proceed(next, w, r)
			} else if f.fineractProperties.Mode.WriteEnabled {
				f.proceed(next, w, r)
			} else {
				f.reject(w, r)
			}
		}
	}
}

func (f *FineractInstanceModeApiFilter) isActuatorAPI(r *http.Request) bool {
	if strings.TrimSpace(r.URL.Path) == "" {
		return false
	}
	return strings.HasPrefix(r.URL.Path, "/actuator")
}

func (f *FineractInstanceModeApiFilter) proceed(next http.Handler, w http.ResponseWriter, r *http.Request) {
	next.ServeHTTP(w, r)
}

func (f *FineractInstanceModeApiFilter) reject(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	errorResponse := InvalidInstanceTypeMethod(r.Method)
	_, _ = w.Write([]byte(errorResponse.ToJSON()))
}

func (f *FineractInstanceModeApiFilter) isPathOnExceptionList(r *http.Request) bool {
	if strings.TrimSpace(r.URL.Path) == "" {
		return false
	}
	for _, item := range exceptionList {
		if item.PathFunction(r.URL.Path) {
			return true
		}
	}
	return false
}

func (f *FineractInstanceModeApiFilter) isOnExceptionList(r *http.Request) bool {
	if strings.TrimSpace(r.URL.Path) == "" {
		return false
	}
	for _, item := range exceptionList {
		if item.ModeFunction(f.fineractProperties.Mode) && item.PathFunction(r.URL.Path) {
			return true
		}
	}
	return false
}

func (f *FineractInstanceModeApiFilter) isReadMethod(r *http.Request) bool {
	return r.Method == http.MethodGet
}
