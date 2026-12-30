package constraints

const EnumValueDefaultMessage = "{org.apache.fineract.validation.enum}"

type EnumValue struct {
	Values  []string
	Message string
}
