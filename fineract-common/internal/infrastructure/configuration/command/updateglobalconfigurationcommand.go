package command

// UpdateGlobalConfigurationCommand is an immutable command for updating global
// configuration settings.
type UpdateGlobalConfigurationCommand struct {
	globalConfiguration map[string]bool
}

func NewUpdateGlobalConfigurationCommand(globalConfigurationMap map[string]bool) *UpdateGlobalConfigurationCommand {
	return &UpdateGlobalConfigurationCommand{
		globalConfiguration: globalConfigurationMap,
	}
}

func (c *UpdateGlobalConfigurationCommand) GlobalConfiguration() map[string]bool {
	return c.globalConfiguration
}
