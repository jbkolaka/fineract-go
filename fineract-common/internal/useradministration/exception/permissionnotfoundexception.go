package exception

// PermissionNotFoundException is returned when a permission code does not exist.
type PermissionNotFoundException struct {
	Code string
}

func NewPermissionNotFoundException(code string) *PermissionNotFoundException {
	return &PermissionNotFoundException{Code: code}
}

func (e *PermissionNotFoundException) Error() string {
	return "Permission with code " + e.Code + " does not exist"
}
