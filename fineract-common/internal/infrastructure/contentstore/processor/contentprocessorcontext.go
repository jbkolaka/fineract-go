package processor

import "io"

// ContentProcessorContext holds the context for a content processor.
type ContentProcessorContext struct {
	InputStream io.Reader
	parameters  map[string]interface{}
	results     map[string]interface{}
}

func NewContentProcessorContext(inputStream io.Reader) *ContentProcessorContext {
	return NewContentProcessorContextWithParameters(inputStream, map[string]interface{}{})
}

func NewContentProcessorContextWithParameters(inputStream io.Reader, parameters map[string]interface{}) *ContentProcessorContext {
	return NewContentProcessorContextWithResults(inputStream, parameters, make(map[string]interface{}))
}

func NewContentProcessorContextWithResults(inputStream io.Reader, parameters, results map[string]interface{}) *ContentProcessorContext {
	return &ContentProcessorContext{
		InputStream: inputStream,
		parameters:  parameters,
		results:     results,
	}
}

func (c *ContentProcessorContext) GetParameter(key string) interface{} {
	return c.parameters[key]
}

func (c *ContentProcessorContext) GetParameterOrDefault(key string, defaultValue interface{}) interface{} {
	if val, ok := c.parameters[key]; ok && val != nil {
		return val
	}
	return defaultValue
}

func (c *ContentProcessorContext) SetResult(key string, value interface{}) {
	c.results[key] = value
}

func (c *ContentProcessorContext) GetResult(key string) interface{} {
	return c.results[key]
}

func (c *ContentProcessorContext) GetResultOrDefault(key string, defaultValue interface{}) interface{} {
	if val, ok := c.results[key]; ok && val != nil {
		return val
	}
	return defaultValue
}

func (c *ContentProcessorContext) Clone(inputStream io.Reader) *ContentProcessorContext {
	return NewContentProcessorContextWithResults(inputStream, c.parameters, c.results)
}
