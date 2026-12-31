package httpapi

import (
	"net/http"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func (s *Server) loanRoot(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	switch r.Method {
	case http.MethodGet:
		s.retrieveLoans(w, r, user)
	case http.MethodPost:
		s.createLoan(w, r, user)
	default:
		s.writeError(w, r, &apiError{status: http.StatusMethodNotAllowed, resp: core.NewGlobalErrorResponse(http.StatusMethodNotAllowed,
			"error.msg.method.not.allowed", "Method not allowed", "Method not allowed", nil)})
	}
}

func (s *Server) loanSubpath(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(segments) < 3 {
		s.writeError(w, r, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.loan.id.invalid", DefaultUserMessage: "Loan path is invalid."})
		return
	}
	rest := segments[2:]
	if rest[0] == "template" && len(rest) == 1 && r.Method == http.MethodGet {
		s.retrieveLoanTemplate(w, r, user)
		return
	}
	if rest[0] == "external-id" && len(rest) >= 2 {
		r.SetPathValue("loanExternalId", rest[1])
		if len(rest) == 2 {
			switch r.Method {
			case http.MethodGet:
				s.retrieveLoanByExternalID(w, r, user)
			case http.MethodPut:
				s.updateLoanByExternalID(w, r, user)
			case http.MethodDelete:
				s.deleteLoanByExternalID(w, r, user)
			case http.MethodPost:
				s.commandLoanByExternalID(w, r, user)
			default:
				s.methodNotAllowed(w, r)
			}
			return
		}
		if rest[2] == "transactions" {
			if len(rest) == 3 {
				switch r.Method {
				case http.MethodGet:
					s.retrieveLoanTransactionsByExternalID(w, r, user)
				case http.MethodPost:
					s.commandLoanTransactionByExternalID(w, r, user)
				default:
					s.methodNotAllowed(w, r)
				}
				return
			}
			if len(rest) == 4 && r.Method == http.MethodGet {
				r.SetPathValue("transactionId", rest[3])
				s.retrieveLoanTransactionByExternalID(w, r, user)
				return
			}
		}
		s.loanNotFound(w, r)
		return
	}
	r.SetPathValue("loanId", rest[0])
	switch {
	case len(rest) == 1:
		switch r.Method {
		case http.MethodGet:
			s.retrieveLoan(w, r, user)
		case http.MethodPut:
			s.updateLoan(w, r, user)
		case http.MethodDelete:
			s.deleteLoan(w, r, user)
		case http.MethodPost:
			s.commandLoan(w, r, user)
		default:
			s.methodNotAllowed(w, r)
		}
	case len(rest) == 2 && rest[1] == "transactions":
		switch r.Method {
		case http.MethodGet:
			s.retrieveLoanTransactions(w, r, user)
		case http.MethodPost:
			s.commandLoanTransaction(w, r, user)
		default:
			s.methodNotAllowed(w, r)
		}
	case len(rest) == 3 && rest[1] == "transactions" && r.Method == http.MethodGet:
		r.SetPathValue("transactionId", rest[2])
		s.retrieveLoanTransaction(w, r, user)
	default:
		s.loanNotFound(w, r)
	}
}

func (s *Server) methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	s.writeError(w, r, &apiError{status: http.StatusMethodNotAllowed, resp: core.NewGlobalErrorResponse(http.StatusMethodNotAllowed,
		"error.msg.method.not.allowed", "Method not allowed", "Method not allowed", nil)})
}

func (s *Server) loanNotFound(w http.ResponseWriter, r *http.Request) {
	s.writeError(w, r, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.loan.id.invalid",
		DefaultUserMessage: "The requested loan path does not exist."})
}

func queryAssociations(r *http.Request) []string {
	raw := strings.TrimSpace(r.URL.Query().Get("associations"))
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func (s *Server) retrieveLoans(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.RetrieveAllLoans(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.Template(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createLoan(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.CreateLoanApplication(r.Context(), cmd, user.Data.UserID, user.Data.OfficeID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoan(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.RetrieveLoan(r.Context(), id, queryAssociations(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.RetrieveLoanByExternalID(r.Context(), r.PathValue("loanExternalId"), queryAssociations(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateLoan(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.UpdateLoanApplication(r.Context(), id, cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateLoanByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.UpdateLoanApplicationByExternalID(r.Context(), r.PathValue("loanExternalId"), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteLoan(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.DeleteLoanApplication(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteLoanByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.DeleteLoanApplicationByExternalID(r.Context(), r.PathValue("loanExternalId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) commandLoan(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.executeLoanCommand(w, r, user, &id, nil)
}

func (s *Server) commandLoanByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	externalID := r.PathValue("loanExternalId")
	s.executeLoanCommand(w, r, user, nil, &externalID)
}

func (s *Server) executeLoanCommand(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser, id *int64, externalID *string) {
	command := strings.TrimSpace(r.URL.Query().Get("command"))
	var (
		permission string
		run        func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error)
	)
	switch strings.ToLower(command) {
	case "approve":
		permission = "APPROVE_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.ApproveLoanApplication(r.Context(), id, externalID, cmd, user.Data.UserID)
		}
	case "reject":
		permission = "REJECT_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.RejectLoanApplication(r.Context(), id, externalID, cmd, user.Data.UserID)
		}
	case "withdrawnbyapplicant", "withdrawbyapplicant":
		permission = "WITHDRAW_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.WithdrawLoanApplication(r.Context(), id, externalID, cmd, user.Data.UserID)
		}
	case "undoapproval":
		permission = "UNDO_APPROVAL_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.UndoLoanApplicationApproval(r.Context(), id, externalID, cmd, user.Data.UserID)
		}
	case "disburse":
		permission = "DISBURSE_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.DisburseLoan(r.Context(), id, externalID, cmd, user.Data.UserID)
		}
	case "undodisbursal":
		permission = "UNDO_DISBURSAL_LOAN"
		run = func(cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
			return s.loanAccountService.UndoLoanDisbursal(r.Context(), id, externalID, user.Data.UserID)
		}
	default:
		s.writeError(w, r, &core.UnrecognizedQueryParamException{
			Key: "command", Value: command,
			SupportedValues: []any{"approve", "reject", "withdrawnByApplicant", "undoapproval", "disburse", "undodisbursal"},
		})
		return
	}
	if err := user.ValidateHasPermissionTo(permission); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := run(cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanTransactions(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.ListLoanTransactions(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanTransactionsByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.ListLoanTransactionsByExternalID(r.Context(), r.PathValue("loanExternalId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func pathTransactionID(r *http.Request) (int64, error) {
	return pathInt64(r, "transactionId")
}

func (s *Server) retrieveLoanTransaction(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	loanID, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	txID, err := pathTransactionID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.GetLoanTransaction(r.Context(), loanID, txID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanTransactionByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(loanPermissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	txID, err := pathTransactionID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.GetLoanTransactionByExternalID(r.Context(), r.PathValue("loanExternalId"), txID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) commandLoanTransaction(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "loanId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.executeLoanTransactionCommand(w, r, user, &id, nil)
}

func (s *Server) commandLoanTransactionByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	externalID := r.PathValue("loanExternalId")
	s.executeLoanTransactionCommand(w, r, user, nil, &externalID)
}

func (s *Server) executeLoanTransactionCommand(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser, id *int64, externalID *string) {
	command := strings.TrimSpace(r.URL.Query().Get("command"))
	if !strings.EqualFold(command, "repayment") {
		s.writeError(w, r, &core.UnrecognizedQueryParamException{
			Key: "command", Value: command, SupportedValues: []any{"repayment"},
		})
		return
	}
	if err := user.ValidateHasPermissionTo("REPAYMENT_LOAN"); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanAccountService.MakeRepayment(r.Context(), id, externalID, cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
