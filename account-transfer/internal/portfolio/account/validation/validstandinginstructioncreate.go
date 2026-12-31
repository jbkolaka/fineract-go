// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/validation/ValidStandingInstructionCreate.java
package validation

// ValidStandingInstructionCreateMessage is the default violation message key matching
// org.apache.fineract.portfolio.account.validation.ValidStandingInstructionCreate.
const ValidStandingInstructionCreateMessage = "{org.apache.fineract.portfolio.account.standinginstruction.invalid}"

// Violation represents a single cross-field constraint violation on a standing instruction request.
type Violation struct {
	Property string
	Template string
}
