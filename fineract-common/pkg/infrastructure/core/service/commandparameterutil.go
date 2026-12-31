// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/CommandParameterUtil.java
package service

import "strings"

const (
	CommandParameterGenerateCollectionSheet = "generateCollectionSheet"
	CommandParameterSaveCollectionSheet    = "saveCollectionSheet"
	CommandParameterIntermediarySale       = "intermediarySale"
	CommandParameterSale                   = "sale"
	CommandParameterBuyBack                = "buyback"
	CommandParameterCancel                 = "cancel"
	CommandParameterUpdate                 = "update"
	CommandParameterDelete                 = "delete"
	CommandParameterCreate                 = "create"
)

// CommandParameterUtil mirrors CommandParameterUtil.java.
type CommandParameterUtil struct{}

// Is reports whether commandParam matches commandValue (case-insensitive, trimmed).
func (CommandParameterUtil) Is(commandParam, commandValue string) bool {
	return strings.TrimSpace(commandParam) != "" && strings.EqualFold(strings.TrimSpace(commandParam), commandValue)
}