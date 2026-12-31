package openapi3

type T struct {
	Paths *Paths
}

type Paths struct {
	m map[string]*PathItem
}

func (p *Paths) Map() map[string]*PathItem {
	if p == nil {
		return nil
	}
	if p.m == nil {
		p.m = map[string]*PathItem{}
	}
	return p.m
}

type PathItem struct {
	ops map[string]*Operation
}

func (pi *PathItem) Operations() map[string]*Operation {
	if pi == nil {
		return nil
	}
	if pi.ops == nil {
		pi.ops = map[string]*Operation{}
	}
	return pi.ops
}

type Operation struct {
	OperationID string
	Extensions  map[string]any
}

type Parameter struct {
	Schema *SchemaRef
}

type SchemaRef struct {
	Ref   string
	Value interface{}
}

func NewSchemaRef(ref string, schema interface{}) *SchemaRef {
	return &SchemaRef{Ref: ref, Value: schema}
}

func NewStringSchema() interface{} { return nil }