package exception

// GlobalConfigurationException is thrown when a global configuration name is
// not in the supported format.
type GlobalConfigurationException struct {
	message string
}

func NewGlobalConfigurationException(name string) *GlobalConfigurationException {
	return &GlobalConfigurationException{
		message: "Global configuration with name: '" + name + "' is not in the supported format! Global configuration name can only contains lowercase letters or -, and must start with letters!",
	}
}

func (e *GlobalConfigurationException) Error() string {
	return e.message
}
