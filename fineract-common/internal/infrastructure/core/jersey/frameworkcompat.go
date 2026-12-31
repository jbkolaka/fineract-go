package jersey

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

type ApplicationContext = config.ApplicationContext

type Router interface {
	RegisterMultipart()
}
type JSONSerializer interface{}
type JSONDeserializer interface{}
type JSONMapper struct {
	serializers    []JSONSerializer
	deserializers  []JSONDeserializer
}

func NewJSONMapper() *JSONMapper { return &JSONMapper{} }
func (m *JSONMapper) SetSerializers(s []JSONSerializer) {}
func (m *JSONMapper) SetDeserializers(s []JSONDeserializer) {}
func (m *JSONMapper) SetConverters(s []interface{}) {}

type ResourceInfo struct{}
