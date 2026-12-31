package serialization

type GoogleGsonSerializerHelper struct{}

func NewGoogleGsonSerializerHelper() *GoogleGsonSerializerHelper { return &GoogleGsonSerializerHelper{} }

func (h *GoogleGsonSerializerHelper) CreateGsonBuilderForPartialResponseFiltering(responseParameters map[string]struct{}) *Gson {
	return nil
}

func (h *GoogleGsonSerializerHelper) CreateGsonBuilderWithParameterExclusionSerializationStrategy(supportedParameters, responseParameters map[string]struct{}) *Gson {
	return nil
}

func (h *GoogleGsonSerializerHelper) SerializedJSONFrom(serializer *Gson, dataObjects ...interface{}) string {
	return ""
}