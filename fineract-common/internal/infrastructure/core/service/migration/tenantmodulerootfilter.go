package migration

import "strings"

type IncludeAllFilter interface {
	Include(changeLogPath string) bool
}

type TenantModuleRootFilter struct{}

func NewTenantModuleRootFilter() *TenantModuleRootFilter {
	return &TenantModuleRootFilter{}
}

func (f *TenantModuleRootFilter) Include(changeLogPath string) bool {
	return strings.HasSuffix(changeLogPath, "module-changelog-master.xml")
}
