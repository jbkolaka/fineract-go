package domain

// PermissionRepository reads permissions by code.
type PermissionRepository interface {
	FindOneByCode(code string) (*Permission, error)
}
