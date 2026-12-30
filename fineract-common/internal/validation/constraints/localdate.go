package constraints

const LocalDateDefaultMessage = "{org.apache.fineract.validation.local-date}"

type LocalDate struct {
	DateField   string
	FormatField string
	LocaleField string
	Message     string
}
