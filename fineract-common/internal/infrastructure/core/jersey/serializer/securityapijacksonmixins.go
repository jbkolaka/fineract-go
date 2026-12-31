package serializer

// SecurityAPIJSONMixins are runtime-only field visibility mixins: they keep the
// Gson response fields without adding them to the OpenAPI models.
//
// In Java the mixin @JsonAutoDetect(fieldVisibility = ANY, getterVisibility =
// NONE, isGetterVisibility = NONE) makes Jackson serialize all fields of the
// target classes (private included) and ignore getters — matching the Gson
// output while keeping the annotations off the classes (so the OpenAPI spec and
// client models are unaffected).
//
// Go has no mixins — the Go equivalent is custom MarshalJSON on the DTOs or
// struct-tag conventions: the JSON tags on the DTO structs control what's
// serialized (exported fields by default; private fields are not reachable via
// reflection for serialization — if the Java includes private fields via
// ANY visibility, the Go DTOs must export them or implement MarshalJSON).
type SecurityAPIJSONMixins struct{}

var SecurityAPIMixins = map[string]string{
	"AppUserData":                  "Fields",
	"PermissionData":               "Fields",
	"RoleData":                     "Fields",
	"RolePermissionsData":          "Fields",
	"PasswordValidationPolicyData": "Fields",
	"AuthenticatedUserData":        "Fields",
	"AuthenticatedOauthUserData":   "Fields",
}
