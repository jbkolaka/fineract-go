package api

const (
	loanProductIDParamName  = "loanProductId"
	attributeKeyParamName   = "attributeKey"
	attributeValueParamName = "attributeValue"
	id                      = "id"
)

// ResponseDataParameters are the parameters that match the class-level
// parameters of ExternalAssetOwnerLoanProductAttributes. Where possible,
// response parameters match request parameters.
var ResponseDataParameters = map[string]struct{}{
	id:                      {},
	loanProductIDParamName:  {},
	attributeKeyParamName:   {},
	attributeValueParamName: {},
}
