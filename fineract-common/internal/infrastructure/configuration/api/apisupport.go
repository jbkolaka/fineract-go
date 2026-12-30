package api

// URIInfo carries query parameters for API resource methods.
type URIInfo struct {
	params map[string]string
}

func (u *URIInfo) QueryParameters() map[string]string {
	if u == nil {
		return nil
	}
	return u.params
}

// AuthenticatedUser is the minimal authenticated-user contract used by the
// configuration API resources.
type AuthenticatedUser interface {
	ValidateHasReadPermission(resourceType string) error
}

// PlatformSecurityContext resolves the authenticated user for the request.
type PlatformSecurityContext interface {
	AuthenticatedUser() AuthenticatedUser
}
