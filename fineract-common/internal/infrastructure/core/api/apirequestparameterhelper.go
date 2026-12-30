package api

// RequestParameterSettings holds parsed API request parameters.
type RequestParameterSettings struct {
	template bool
}

func (s *RequestParameterSettings) IsTemplate() bool {
	return s != nil && s.template
}

// ApiRequestParameterHelper mirrors ApiRequestParameterHelper.Process.
type ApiRequestParameterHelper struct{}

func NewApiRequestParameterHelper() *ApiRequestParameterHelper {
	return &ApiRequestParameterHelper{}
}

// Process interprets request parameters, including the template flag.
func (h *ApiRequestParameterHelper) Process(params map[string]string) *RequestParameterSettings {
	settings := &RequestParameterSettings{}
	if params != nil {
		if v, ok := params["template"]; ok && (v == "true" || v == "1") {
			settings.template = true
		}
	}
	return settings
}
