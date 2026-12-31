package httpapi

import (
	"net/http"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// ---- Staff ----

func (s *Server) listStaff(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var loPtr, activePtr *bool
	if raw := strings.TrimSpace(r.URL.Query().Get("loanOfficersOnly")); raw != "" {
		v, err := queryBool(r, "loanOfficersOnly")
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		loPtr = &v
	}
	if status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status"))); status == "active" {
		v := true
		activePtr = &v
	} else if status == "inactive" {
		v := false
		activePtr = &v
	}
	items, err := s.staffService.ListStaff(r.Context(), user, officeID, loPtr, activePtr)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) getStaff(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "staffId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	item, err := s.staffService.GetStaff(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createStaff(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.staffService.CreateStaff(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) updateStaff(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "staffId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.staffService.UpdateStaff(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- Working Days ----

func (s *Server) getWorkingDays(w http.ResponseWriter, r *http.Request, _ *security.AuthenticatedUser) {
	data, err := s.workingDays.Retrieve(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) updateWorkingDays(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.workingDays.Update(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- Groups ----

func (s *Server) listGroups(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	limit, err := queryInt32(r, "limit")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	offset, err := queryInt32(r, "offset")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var lim, off int32
	if limit != nil {
		lim = *limit
	}
	if offset != nil {
		off = *offset
	}
	items, err := s.groupService.ListGroups(r.Context(), user, officeID, r.URL.Query().Get("name"), lim, off)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) getGroup(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "groupId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	g, err := s.groupService.GetGroup(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) createGroup(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.groupService.CreateGroup(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) applyGroupCommand(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "groupId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	command := strings.TrimSpace(r.URL.Query().Get("command"))
	var res *core.CommandProcessingResult
	switch {
	case strings.EqualFold(command, "activate"):
		res, err = s.groupService.ActivateGroup(r.Context(), user, id, cmd)
	case strings.EqualFold(command, "close"):
		res, err = s.groupService.CloseGroup(r.Context(), user, id, cmd)
	case strings.EqualFold(command, "associateClients"):
		res, err = s.groupService.UpdateMembership(r.Context(), user, id, cmd, true)
	case strings.EqualFold(command, "disassociateClients"):
		res, err = s.groupService.UpdateMembership(r.Context(), user, id, cmd, false)
	default:
		err = &core.UnrecognizedQueryParamException{
			Key: "command", Value: command,
			SupportedValues: []any{"activate", "close", "associateClients", "disassociateClients"},
		}
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- Client Identifiers & Notes ----

func (s *Server) listClientIdentifiers(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	clientID, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items, err := s.idNoteService.ListIdentifiers(r.Context(), user, clientID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createClientIdentifier(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	clientID, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.idNoteService.CreateIdentifier(r.Context(), user, clientID, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteClientIdentifier(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	clientID, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	identID, err := pathInt64(r, "identifierId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.idNoteService.DeleteIdentifier(r.Context(), user, clientID, identID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) listClientNotes(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	clientID, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items, err := s.idNoteService.ListClientNotes(r.Context(), user, clientID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createClientNote(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	clientID, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.idNoteService.CreateClientNote(r.Context(), user, clientID, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteClientNote(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	noteID, err := pathInt64(r, "noteId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.idNoteService.DeleteNote(r.Context(), user, noteID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
