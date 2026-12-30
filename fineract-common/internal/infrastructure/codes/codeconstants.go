package codes

// CodevalueJSONinputParams represents the JSON input parameters for code values.
type CodevalueJSONinputParams struct {
	value string
}

var (
	CodevalueJSONinputParamsCodevalueID = CodevalueJSONinputParams{value: "id"}
	CodevalueJSONinputParamsName        = CodevalueJSONinputParams{value: "name"}
	CodevalueJSONinputParamsPosition    = CodevalueJSONinputParams{value: "position"}
	CodevalueJSONinputParamsDescription = CodevalueJSONinputParams{value: "description"}
	CodevalueJSONinputParamsIsActive    = CodevalueJSONinputParams{value: "isActive"}
	CodevalueJSONinputParamsIsMandatory = CodevalueJSONinputParams{value: "isMandatory"}
)

var allCodevalueJSONinputParams = []CodevalueJSONinputParams{
	CodevalueJSONinputParamsCodevalueID,
	CodevalueJSONinputParamsName,
	CodevalueJSONinputParamsPosition,
	CodevalueJSONinputParamsDescription,
	CodevalueJSONinputParamsIsActive,
	CodevalueJSONinputParamsIsMandatory,
}

func (p CodevalueJSONinputParams) GetValue() string {
	return p.value
}

func (p CodevalueJSONinputParams) String() string {
	return p.name()
}

func (p CodevalueJSONinputParams) name() string {
	switch p {
	case CodevalueJSONinputParamsCodevalueID:
		return "CODEVALUE_ID"
	case CodevalueJSONinputParamsName:
		return "NAME"
	case CodevalueJSONinputParamsPosition:
		return "POSITION"
	case CodevalueJSONinputParamsDescription:
		return "DESCRIPTION"
	case CodevalueJSONinputParamsIsActive:
		return "IS_ACTIVE"
	case CodevalueJSONinputParamsIsMandatory:
		return "IS_MANDATORY"
	default:
		return ""
	}
}

// CodevalueJSONinputParamsGetAllValues returns all JSON input parameter names.
func CodevalueJSONinputParamsGetAllValues() map[string]struct{} {
	values := make(map[string]struct{}, len(allCodevalueJSONinputParams))
	for _, p := range allCodevalueJSONinputParams {
		values[p.value] = struct{}{}
	}
	return values
}
