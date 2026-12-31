package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// withAuth translates PlatformSecurityContext.authenticatedUser: it verifies the bearer token
// issued by identity-access and passes the AuthenticatedUser to the handler.
func (s *Server) withAuth(next func(http.ResponseWriter, *http.Request, *security.AuthenticatedUser)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		if header == "" {
			s.writeError(w, r, &core.UnAuthenticatedUserException{})
			return
		}
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			s.writeError(w, r, &core.UnAuthenticatedUserException{})
			return
		}
		user, err := s.security.AuthenticatedUser(parts[1])
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		next(w, r, user)
	}
}

func errorsAsHTTPError(err error) (core.HTTPError, bool) {
	var he core.HTTPError
	if errors.As(err, &he) {
		return he, true
	}
	return core.ToHTTPError(err)
}
