package config

import commandutil "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/util"

// CommandQueryParam is the query parameter name for commands.
const CommandQueryParam = "command"

// CommandParameterAuthorizationManager authorizes an endpoint where a single
// HTTP method serves several commands selected by the command query parameter,
// against the authority that belongs to the requested command.
type CommandParameterAuthorizationManager struct {
	byCommand      map[string]AuthorizationManager
	unknownCommand AuthorizationManager
}

func newCommandParameterAuthorizationManager(
	byCommand map[string]AuthorizationManager,
	unknownCommand AuthorizationManager,
) *CommandParameterAuthorizationManager {
	copied := make(map[string]AuthorizationManager, len(byCommand))
	for k, v := range byCommand {
		copied[k] = v
	}
	return &CommandParameterAuthorizationManager{
		byCommand:      copied,
		unknownCommand: unknownCommand,
	}
}

func (m *CommandParameterAuthorizationManager) Authorize(authentication interface{}, context RequestAuthorizationContext) AuthorizationResult {
	commandParam := context.Request().URL.Query().Get(CommandQueryParam)
	for command, manager := range m.byCommand {
		if commandutil.Is(commandParam, command) {
			return manager.Authorize(authentication, context)
		}
	}
	return m.unknownCommand.Authorize(authentication, context)
}
