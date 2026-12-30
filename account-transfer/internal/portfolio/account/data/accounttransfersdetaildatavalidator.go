package data

type AccountTransfersDetailDataValidator struct{}

func NewAccountTransfersDetailDataValidator() *AccountTransfersDetailDataValidator {
	return &AccountTransfersDetailDataValidator{}
}

func (v *AccountTransfersDetailDataValidator) Validate(payload map[string]any, builder *DataValidatorBuilder) {
	validateMandatoryPositiveInt64(payload, builder, "fromOfficeId")
	validateMandatoryPositiveInt64(payload, builder, "fromClientId")
	validateMandatoryPositiveInt64(payload, builder, "fromAccountId")
	validateMandatoryAccountType(payload, builder, "fromAccountType")

	validateMandatoryPositiveInt64(payload, builder, "toOfficeId")
	validateMandatoryPositiveInt64(payload, builder, "toClientId")
	validateMandatoryPositiveInt64(payload, builder, "toAccountId")
	validateMandatoryAccountType(payload, builder, "toAccountType")
}

func validateMandatoryPositiveInt64(payload map[string]any, builder *DataValidatorBuilder, paramName string) {
	rawVal, exists := payload[paramName]
	if !exists || rawVal == nil {
		builder.Parameter(paramName).AddError(
			"validation.msg.accounttransfer."+paramName+".cannot.be.blank",
			"The parameter "+paramName+" is mandatory.",
			nil,
		)
		return
	}

	if _, ok := parsePositiveInt64(rawVal); !ok {
		builder.Parameter(paramName).AddError(
			"validation.msg.accounttransfer."+paramName+".not.greater.than.zero",
			"The parameter "+paramName+" must be greater than 0.",
			rawVal,
		)
	}
}

func validateMandatoryAccountType(payload map[string]any, builder *DataValidatorBuilder, paramName string) {
	rawVal, exists := payload[paramName]
	if !exists || rawVal == nil {
		builder.Parameter(paramName).AddError(
			"validation.msg.accounttransfer."+paramName+".cannot.be.blank",
			"The parameter "+paramName+" is mandatory.",
			nil,
		)
		return
	}

	val, ok := parsePositiveInt64(rawVal)
	if !ok || (val != 1 && val != 2) {
		builder.Parameter(paramName).AddError(
			"validation.msg.accounttransfer."+paramName+".is.not.within.expected.range",
			"The parameter "+paramName+" must be one of [1, 2].",
			rawVal,
		)
	}
}
