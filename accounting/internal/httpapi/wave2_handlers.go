package httpapi

import (
	"net/http"

	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func (s *Server) retrieveTrialBalance(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	fromDate, err := queryDate(r, "fromDate")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	toDate, err := queryDate(r, "toDate")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	report, err := s.provService.TrialBalance(r.Context(), user, officeID, fromDate, toDate)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) listProductMappings(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	productID, err := queryInt64(r, "productId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var prodType *int16
	if pt, err := queryInt(r, "productType"); err != nil {
		s.writeError(w, r, err)
		return
	} else if pt != nil {
		v := int16(*pt)
		prodType = &v
	}
	items, err := s.mappingService.List(r.Context(), user, productID, prodType)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createProductMapping(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.mappingService.Create(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteProductMapping(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "mappingId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.mappingService.Delete(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) listProvisioningEntries(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	items, err := s.provService.ListEntries(r.Context(), user)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) getProvisioningEntry(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "entryId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	item, err := s.provService.GetEntry(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createProvisioningEntry(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.provService.CreateEntry(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
