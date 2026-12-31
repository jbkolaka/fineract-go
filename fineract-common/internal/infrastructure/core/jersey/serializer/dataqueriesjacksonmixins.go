package serializer

// DataqueriesJSONMixins are the Jackson mixins that make the datatable and
// report parameter data classes serialize their fields, as Gson did. They are
// registered on the application mapper only. Annotating the classes themselves
// would change the generated OpenAPI spec and client models.
//
// In Java a mixin is a separate class carrying Jackson annotations that apply to
// the target class only on the mapper they're registered on (without modifying
// the target class). Go has no mixin mechanism — the Go equivalent is per-field
// struct tags on the DTOs, or a custom MarshalJSON on the DTOs. Since the Java
// uses mixins specifically to keep the annotations off the classes (avoiding
// the OpenAPI/client-model impact), the Go port must ensure the DTOs' field
// visibility matches the Gson serialization (the JSON tags) without adding
// export-only fields that change the API shape.
//
// The Java @JsonAutoDetect(fieldVisibility = ANY, getterVisibility = NONE,
// isGetterVisibility = NONE) makes Jackson serialize all fields (private
// included) and ignore getters — the Gson-style behavior. In Go, all fields
// are exported/private per the struct definition and json tags; the Go JSON
// libraries serialize exported fields by default (matching "fieldVisibility
// ANY" for exported fields, but not private ones — Go has no private-field
// reflection access). If the Java classes have private fields that the mixin's
// ANY visibility includes, the Go DTOs must export those fields (or use
// custom MarshalJSON).
type DataqueriesJSONMixins struct{}

// Mixins maps the DTO types to their mixin types (the Go equivalent is a
// registry of types whose custom MarshalJSON applies — the mixin classes
// themselves are placeholders, since Go's marshaling is per-type methods).
var DataqueriesMixins = map[string]string{
	"DatatableData":             "DatatableDataMixin",
	"ResultsetColumnHeaderData": "ResultsetColumnHeaderDataMixin",
	"ResultsetColumnValueData":  "ResultsetColumnValueDataMixin",
	"ReportParameterData":       "ReportParameterDataMixin",
}
