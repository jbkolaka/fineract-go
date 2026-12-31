package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/data"
	"github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanaccount/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/serialization"
	loanproductdomain "github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanproduct/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/store/postgres"

	"github.com/jackc/pgx/v5"
)

type LoanAccountService struct {
	store *postgres.Store
}

func NewLoanAccountService(store *postgres.Store) *LoanAccountService {
	return &LoanAccountService{store: store}
}

func today() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func ptr[T any](v T) *T { return &v }

func copyString(v *string) *string {
	if v == nil {
		return nil
	}
	x := *v
	return &x
}
func copyFloat(v *float64) *float64 {
	if v == nil {
		return nil
	}
	x := *v
	return &x
}
func copyInt(v *int) *int {
	if v == nil {
		return nil
	}
	x := *v
	return &x
}
func copyInt64(v *int64) *int64 {
	if v == nil {
		return nil
	}
	x := *v
	return &x
}
func (s *LoanAccountService) notFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.loan.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Loan with identifier %d does not exist", id),
		Args:                     []any{id},
	}
}

func (s *LoanAccountService) notFoundExternal(externalID string) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.loan.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Loan with external identifier %s does not exist", externalID),
		Args:                     []any{externalID},
	}
}

func (s *LoanAccountService) findByID(ctx context.Context, id int64) (*domain.Loan, error) {
	row, err := s.store.Query.GetLoanByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, s.notFound(id)
	}
	if err != nil {
		return nil, err
	}
	return rowToLoan(row), nil
}

func (s *LoanAccountService) findByExternalID(ctx context.Context, externalID string) (*domain.Loan, error) {
	row, err := s.store.Query.GetLoanByExternalID(ctx, postgres.TextPtr(&externalID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, s.notFoundExternal(externalID)
	}
	if err != nil {
		return nil, err
	}
	return rowToLoan(row), nil
}

func (s *LoanAccountService) resolveID(ctx context.Context, id *int64, externalID *string) (int64, error) {
	if id != nil {
		return *id, nil
	}
	if externalID != nil {
		loan, err := s.findByExternalID(ctx, *externalID)
		if err != nil {
			return 0, err
		}
		return loan.ID, nil
	}
	return 0, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
		core.GeneralError("validation.msg.loan.id.required", "Loan identifier is required."),
	}}
}

func (s *LoanAccountService) product(ctx context.Context, id int64) (postgres.MProductLoan, error) {
	row, err := s.store.Query.GetLoanProductByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.loanproduct.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("Loan product with identifier %d does not exist", id),
			Args:                     []any{id},
		}
	}
	return row, err
}

// ---------- application create / update / delete ----------

func (s *LoanAccountService) CreateLoanApplication(ctx context.Context, cmd *core.JsonCommand, userID, officeID int64) (*core.CommandProcessingResult, error) {
	c, err := serialization.ParseLoanApplicationCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanApplication(c, false); err != nil {
		return nil, err
	}
	p, err := s.product(ctx, *c.ProductID)
	if err != nil {
		return nil, err
	}
	loan := &domain.Loan{
		OfficeID:          officeID,
		ProductID:         *c.ProductID,
		Status:            domain.LoanStatusSubmittedAndPending,
		LoanType:          *c.LoanType,
		CreatedOnUtc:      time.Now().UTC(),
		LastModifiedOnUtc: time.Now().UTC(),
	}
	applyLoanCommand(loan, c)
	if loan.AccountNo == "" {
		loan.AccountNo = randomAccountNo(19)
	}
	applyProductDefaults(loan, p)
	if c.AllowPartialPeriodInterestCalculation == nil {
		loan.AllowPartialPeriodInterestCalculation = p.AllowPartialPeriodInterestCalculation
	}
	if err := validateProductConstraints(loan, p); err != nil {
		return nil, err
	}
	if err := validateProductDates(loan, p); err != nil {
		return nil, err
	}
	if err := checkProductImplemented(p); err != nil {
		return nil, err
	}
	loan.AnnualInterestRate = annualRate(loan.InterestRatePerPeriod, loan.InterestRateFrequencyType)
	if strategy, ok := loanproductdomain.FindStrategy(loan.TransactionProcessingStrategyCode); ok {
		loan.TransactionProcessingStrategyName = strategy.Name
	}
	id, err := s.store.Query.CreateLoan(ctx, toCreateLoanParams(loan, userID))
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.loan.duplicate.account.number",
				DefaultUserMessage:       fmt.Sprintf("Loan account with account number `%s` already exists", loan.AccountNo),
				ParameterName:            "accountNo",
				Args:                     []any{loan.AccountNo},
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: ptr(id), LoanID: ptr(id)}, nil
}

func (s *LoanAccountService) UpdateLoanApplication(ctx context.Context, id int64, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loan, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.updateLoanApplication(ctx, loan, cmd, userID)
}

func (s *LoanAccountService) UpdateLoanApplicationByExternalID(ctx context.Context, externalID string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loan, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	return s.updateLoanApplication(ctx, loan, cmd, userID)
}

func (s *LoanAccountService) updateLoanApplication(ctx context.Context, loan *domain.Loan, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	if loan.Status != domain.LoanStatusSubmittedAndPending {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.cannot.modify.loan.in.its.present.state",
			DefaultUserMessage:       fmt.Sprintf("Loan application with identifier %d cannot be modified in its current state", loan.ID),
			Args:                     []any{loan.ID},
		}
	}
	c, err := serialization.ParseLoanApplicationCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanApplication(c, true); err != nil {
		return nil, err
	}
	changes := map[string]any{}
	applyLoanCommandWithChanges(loan, c, changes)
	p, err := s.product(ctx, loan.ProductID)
	if err != nil {
		return nil, err
	}
	if err := validateProductConstraints(loan, p); err != nil {
		return nil, err
	}
	if err := validateProductDates(loan, p); err != nil {
		return nil, err
	}
	if err := checkProductImplemented(p); err != nil {
		return nil, err
	}
	loan.AnnualInterestRate = annualRate(loan.InterestRatePerPeriod, loan.InterestRateFrequencyType)
	if strategy, ok := loanproductdomain.FindStrategy(loan.TransactionProcessingStrategyCode); ok {
		loan.TransactionProcessingStrategyName = strategy.Name
	}
	if _, err := s.store.Query.UpdateLoanApplication(ctx, toUpdateLoanParams(loan, userID)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.loan.cannot.modify.loan.in.its.present.state",
				DefaultUserMessage:       fmt.Sprintf("Loan application with identifier %d cannot be modified in its current state", loan.ID),
				Args:                     []any{loan.ID},
			}
		}
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.loan.duplicate.account.number",
				DefaultUserMessage:       fmt.Sprintf("Loan account with account number `%s` already exists", loan.AccountNo),
				ParameterName:            "accountNo",
				Args:                     []any{loan.AccountNo},
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: ptr(loan.ID), LoanID: ptr(loan.ID), Changes: changes}, nil
}

func (s *LoanAccountService) DeleteLoanApplication(ctx context.Context, id int64) (*core.CommandProcessingResult, error) {
	return s.deleteLoan(ctx, id)
}

func (s *LoanAccountService) DeleteLoanApplicationByExternalID(ctx context.Context, externalID string) (*core.CommandProcessingResult, error) {
	loan, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	return s.deleteLoan(ctx, loan.ID)
}

func (s *LoanAccountService) deleteLoan(ctx context.Context, id int64) (*core.CommandProcessingResult, error) {
	loan, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusSubmittedAndPending {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.cannot.delete.loan.in.its.present.state",
			DefaultUserMessage:       fmt.Sprintf("Loan with identifier %d cannot be deleted in its current state", id),
			Args:                     []any{id},
		}
	}
	if err := s.store.Query.DeleteLoan(ctx, id); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: ptr(id), LoanID: ptr(id)}, nil
}

// ---------- lifecycle commands ----------

func (s *LoanAccountService) ApproveLoanApplication(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	c, err := serialization.ParseLoanApprovalCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanApproval(c); err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusSubmittedAndPending {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.GeneralError("error.msg.loan.approve.account.is.not.submitted.pending.approval.state",
				"Loan application cannot be approved. Loan Account is not in Submitted and Pending approval state."),
		}}
	}
	approvedOn := dateOnly(*c.ApprovedOnDate)
	if approvedOn.Before(dateOnly(loan.SubmittedOnDate)) {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.approve.cannot.be.before.submittal.date",
			DefaultUserMessage:       "Loan application approval date cannot be before the submittal date.",
			Args:                     []any{approvedOn.Format("2006-01-02"), loan.SubmittedOnDate.Format("2006-01-02")},
		}
	}
	approvedAmount := loan.Principal
	if c.ApprovedLoanAmount != nil {
		approvedAmount = *c.ApprovedLoanAmount
	}
	expected := loan.ExpectedDisbursementDate
	if c.ExpectedDisbursementDate != nil {
		expected = *c.ExpectedDisbursementDate
	}
	if c.ExpectedDisbursementDate != nil {
		expected = dateOnly(expected)
	}
	_, err = s.store.Query.ApproveLoan(ctx, postgres.ApproveLoanParams{
		ApprovedPrincipal:        postgres.NumericFromFloat64(approvedAmount),
		ApprovedOnDate:           postgres.DatePtr(&approvedOn),
		ExpectedDisbursementDate: postgres.DatePtr(&expected),
		ApprovedBy:               postgres.Int8Ptr(&userID),
		LastModifiedBy:           postgres.Int8Ptr(&userID),
		ID:                       loanID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.GeneralError("error.msg.loan.approve.account.is.not.submitted.pending.approval.state",
					"Loan application cannot be approved. Loan Account is not in Submitted and Pending approval state."),
			}}
		}
		return nil, err
	}
	changes := map[string]any{
		"approvedOnDate":           approvedOn.Format("2006-01-02"),
		"approvedPrincipal":        approvedAmount,
		"expectedDisbursementDate": expected.Format("2006-01-02"),
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID, Changes: changes,
	}, nil
}

func (s *LoanAccountService) RejectLoanApplication(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	c, err := serialization.ParseLoanRejectionCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanRejection(c); err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusSubmittedAndPending {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.GeneralError("error.msg.loan.reject.account.is.not.submitted.pending.approval.state",
				"Loan application cannot be rejected. Loan Account is not in Submitted and Pending approval state."),
		}}
	}
	rejectedOn := dateOnly(*c.RejectedOnDate)
	if err := validateStateDate(rejectedOn, loan.SubmittedOnDate, "reject"); err != nil {
		return nil, err
	}
	_, err = s.store.Query.RejectLoan(ctx, postgres.RejectLoanParams{
		RejectedOnDate: postgres.DatePtr(&rejectedOn),
		RejectedBy:     postgres.Int8Ptr(&userID),
		LastModifiedBy: postgres.Int8Ptr(&userID),
		ID:             loanID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.GeneralError("error.msg.loan.reject.account.is.not.submitted.pending.approval.state",
					"Loan application cannot be rejected. Loan Account is not in Submitted and Pending approval state."),
			}}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
		Changes: map[string]any{"rejectedOnDate": rejectedOn.Format("2006-01-02")},
	}, nil
}

func (s *LoanAccountService) WithdrawLoanApplication(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	c, err := serialization.ParseLoanWithdrawalCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanWithdrawal(c); err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusSubmittedAndPending {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.withdraw.cannot.withdraw",
			DefaultUserMessage:       "Only the loan applications with status 'Submitted and pending approval' are allowed to be withdrawn by applicant.",
			Args:                     []any{loanID},
		}
	}
	withdrawnOn := dateOnly(*c.WithdrawnOnDate)
	if err := validateStateDate(withdrawnOn, loan.SubmittedOnDate, "withdraw"); err != nil {
		return nil, err
	}
	_, err = s.store.Query.WithdrawLoan(ctx, postgres.WithdrawLoanParams{
		WithdrawnOnDate: postgres.DatePtr(&withdrawnOn),
		WithdrawnBy:     postgres.Int8Ptr(&userID),
		LastModifiedBy:  postgres.Int8Ptr(&userID),
		ID:              loanID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.loan.withdraw.cannot.withdraw",
				DefaultUserMessage:       "Only the loan applications with status 'Submitted and pending approval' are allowed to be withdrawn by applicant.",
				Args:                     []any{loanID},
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
		Changes: map[string]any{"withdrawnOnDate": withdrawnOn.Format("2006-01-02")},
	}, nil
}

func validateStateDate(actionDate, submittedOn time.Time, action string) error {
	if actionDate.Before(dateOnly(submittedOn)) {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan." + action + ".cannot.be.before.submittal.date",
			DefaultUserMessage:       "Loan application " + action + " date cannot be before the submittal date.",
			Args:                     []any{actionDate.Format("2006-01-02"), submittedOn.Format("2006-01-02")},
		}
	}
	if actionDate.After(today()) {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan." + action + ".cannot.be.a.future.date",
			DefaultUserMessage:       "Loan application " + action + " date cannot be a future date.",
			Args:                     []any{actionDate.Format("2006-01-02")},
		}
	}
	return nil
}

func (s *LoanAccountService) UndoLoanApplicationApproval(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusApproved {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.approval.undo.cannot.undo",
			DefaultUserMessage:       "Loan application cannot be undone. Loan Account is not in Approved state.",
			Args:                     []any{loanID},
		}
	}
	_, err = s.store.Query.UndoLoanApproval(ctx, postgres.UndoLoanApprovalParams{
		LastModifiedBy: postgres.Int8Ptr(&userID),
		ID:             loanID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.loan.approval.undo.cannot.undo",
				DefaultUserMessage:       "Loan application cannot be undone. Loan Account is not in Approved state.",
				Args:                     []any{loanID},
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
	}, nil
}

func (s *LoanAccountService) DisburseLoan(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	c, err := serialization.ParseLoanDisbursementCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanDisbursement(c); err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusApproved {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.GeneralError("error.msg.loan.disbursal.account.is.not.approve.not.disbursed.state",
				"Loan Disbursal is not allowed. Loan Account is not in approved and not disbursed state."),
		}}
	}
	actualDate := dateOnly(*c.ActualDisbursementDate)
	disbursedAmount := loan.ApprovedPrincipal
	if disbursedAmount <= 0 {
		disbursedAmount = loan.Principal
	}
	if c.TransactionAmount != nil {
		disbursedAmount = *c.TransactionAmount
	}
	netDisbursal := disbursedAmount
	if c.NetDisbursalAmount != nil {
		netDisbursal = *c.NetDisbursalAmount
	}
	scheduleLoan := *loan
	if scheduleLoan.ApprovedPrincipal > 0 {
		scheduleLoan.Principal = scheduleLoan.ApprovedPrincipal
	}
	installments := domain.GenerateSchedule(&scheduleLoan, actualDate)

	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		_, err := q.DisburseLoan(ctx, postgres.DisburseLoanParams{
			DisbursedAmount:  postgres.NumericFromFloat64(disbursedAmount),
			DisbursementDate: postgres.DatePtr(&actualDate),
			DisbursedBy:      postgres.Int8Ptr(&userID),
			LastModifiedBy:   postgres.Int8Ptr(&userID),
			ID:               loanID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
					core.GeneralError("error.msg.loan.disbursal.account.is.not.approve.not.disbursed.state",
						"Loan Disbursal is not allowed. Loan Account is not in approved and not disbursed state."),
				}}
			}
			return err
		}
		if err := q.DeleteScheduleInstallments(ctx, loanID); err != nil {
			return err
		}
		for _, inst := range installments {
			if _, err := q.CreateScheduleInstallment(ctx, postgres.CreateScheduleInstallmentParams{
				LoanID:          loanID,
				Installment:     int32(inst.Installment),
				FromDate:        postgres.DatePtr(&inst.FromDate),
				DueDate:         postgres.DatePtr(&inst.DueDate),
				DaysInPeriod:    int32(inst.DaysInPeriod),
				PrincipalAmount: postgres.NumericFromFloat64(inst.PrincipalAmount),
				InterestAmount:  postgres.NumericFromFloat64(inst.InterestAmount),
			}); err != nil {
				return err
			}
		}
		_, err = q.CreateLoanTransaction(ctx, postgres.CreateLoanTransactionParams{
			LoanID:                        loanID,
			OfficeID:                      loan.OfficeID,
			ExternalID:                    postgres.TextPtr(c.ExternalID),
			TransactionTypeEnum:           domain.TransactionTypeDisbursement,
			TransactionDate:               postgres.DatePtr(&actualDate),
			SubmittedOnDate:               postgres.DatePtr(&actualDate),
			CurrencyCode:                  loan.CurrencyCode,
			Amount:                        postgres.NumericFromFloat64(disbursedAmount),
			PrincipalPortionDerived:       postgres.NumericFromFloat64(disbursedAmount),
			InterestPortionDerived:        postgres.NumericFromFloat64(0),
			FeeChargesPortionDerived:      postgres.NumericFromFloat64(0),
			PenaltyChargesPortionDerived:  postgres.NumericFromFloat64(0),
			OverpaymentPortionDerived:     postgres.NumericFromFloat64(0),
			OutstandingLoanBalanceDerived: postgres.NumericFromFloat64(disbursedAmount),
			NetDisbursalAmount:            postgres.NumericFromFloat64(netDisbursal),
			Note:                          postgres.TextPtr(c.Note),
			CreatedBy:                     postgres.Int8Ptr(&userID),
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
	}, nil
}

func (s *LoanAccountService) UndoLoanDisbursal(ctx context.Context, id *int64, externalID *string, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusActive {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.disbursal.cannot.be.undone",
			DefaultUserMessage:       "Loan disbursal cannot be undone. Loan Account is not active.",
			Args:                     []any{loanID},
		}
	}
	count, err := s.store.Query.CountNonDisbursementTransactions(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.disbursal.cannot.be.undone",
			DefaultUserMessage:       "Loan disbursal cannot be undone as transactions exist against the loan account.",
			Args:                     []any{loanID},
		}
	}
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		if _, err := q.UndoLoanDisbursal(ctx, postgres.UndoLoanDisbursalParams{
			LastModifiedBy: postgres.Int8Ptr(&userID), ID: loanID,
		}); err != nil {
			return err
		}
		if err := q.DeleteScheduleInstallments(ctx, loanID); err != nil {
			return err
		}
		return q.DeleteLoanTransactions(ctx, loanID)
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(loanID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
	}, nil
}

// ---------- repayments ----------

func (s *LoanAccountService) MakeRepayment(ctx context.Context, id *int64, externalID *string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	loanID, err := s.resolveID(ctx, id, externalID)
	if err != nil {
		return nil, err
	}
	c, err := serialization.ParseLoanRepaymentCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := serialization.ValidateLoanRepayment(c); err != nil {
		return nil, err
	}
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != domain.LoanStatusActive {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.repayment.account.is.not.active",
			DefaultUserMessage:       "Loan repayment is not allowed. Loan Account is not active.",
			Args:                     []any{loanID},
		}
	}
	txDate := dateOnly(*c.TransactionDate)
	if txDate.After(today()) {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.transaction.cannot.be.a.future.date",
			DefaultUserMessage:       "The transaction date cannot be a future date.",
			Args:                     []any{txDate.Format("2006-01-02")},
		}
	}
	if loan.DisbursementDate != nil && txDate.Before(dateOnly(*loan.DisbursementDate)) {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.transaction.cannot.be.before.disbursement.date",
			DefaultUserMessage:       "The transaction date cannot be before the disbursement date.",
			Args:                     []any{txDate.Format("2006-01-02"), loan.DisbursementDate.Format("2006-01-02")},
		}
	}
	amount := *c.TransactionAmount

	var txID int64
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		rows, err := q.ListScheduleInstallments(ctx, loanID)
		if err != nil {
			return err
		}
		installments := make([]domain.RepaymentScheduleInstallment, 0, len(rows))
		for _, r := range rows {
			installments = append(installments, rowToInstallment(r))
		}
		remaining := domain.NumericRound2(amount)
		principalPortion := 0.0
		interestPortion := 0.0
		principalFirst := strings.EqualFold(loan.TransactionProcessingStrategyCode, "mifos-standard-strategy-principal-first") ||
			strings.EqualFold(loan.TransactionProcessingStrategyCode, "RBI-standard-strategy")

		for i := range installments {
			inst := &installments[i]
			if remaining <= 0 {
				break
			}
			changed := false
			if principalFirst {
				payPrincipal := minFloat(remaining, inst.PrincipalOutstanding())
				if payPrincipal > 0 {
					inst.PrincipalPaid = domain.NumericRound2(inst.PrincipalPaid + payPrincipal)
					principalPortion = domain.NumericRound2(principalPortion + payPrincipal)
					remaining = domain.NumericRound2(remaining - payPrincipal)
					changed = true
				}
				payInterest := minFloat(remaining, inst.InterestOutstanding())
				if payInterest > 0 {
					inst.InterestPaid = domain.NumericRound2(inst.InterestPaid + payInterest)
					interestPortion = domain.NumericRound2(interestPortion + payInterest)
					remaining = domain.NumericRound2(remaining - payInterest)
					changed = true
				}
			} else {
				payInterest := minFloat(remaining, inst.InterestOutstanding())
				if payInterest > 0 {
					inst.InterestPaid = domain.NumericRound2(inst.InterestPaid + payInterest)
					interestPortion = domain.NumericRound2(interestPortion + payInterest)
					remaining = domain.NumericRound2(remaining - payInterest)
					changed = true
				}
				payPrincipal := minFloat(remaining, inst.PrincipalOutstanding())
				if payPrincipal > 0 {
					inst.PrincipalPaid = domain.NumericRound2(inst.PrincipalPaid + payPrincipal)
					principalPortion = domain.NumericRound2(principalPortion + payPrincipal)
					remaining = domain.NumericRound2(remaining - payPrincipal)
					changed = true
				}
			}
			if changed {
				var metDate *time.Time
				if inst.Complete() {
					metDate = &txDate
					inst.ObligationsMetOnDate = &txDate
				} else {
					metDate = inst.ObligationsMetOnDate
				}
				if err := q.UpdateScheduleInstallment(ctx, postgres.UpdateScheduleInstallmentParams{
					PrincipalCompletedDerived: postgres.NumericFromFloat64(inst.PrincipalPaid),
					InterestCompletedDerived:  postgres.NumericFromFloat64(inst.InterestPaid),
					ObligationsMetOnDate:      postgres.DatePtr(metDate),
					ID:                        inst.ID,
				}); err != nil {
					return err
				}
			}
		}
		overpayment := remaining
		outstandingPrincipal := 0.0
		allComplete := true
		for _, inst := range installments {
			outstandingPrincipal = domain.NumericRound2(outstandingPrincipal + inst.PrincipalOutstanding())
			if !inst.Complete() {
				allComplete = false
			}
		}
		txID, err = q.CreateLoanTransaction(ctx, postgres.CreateLoanTransactionParams{
			LoanID:                        loanID,
			OfficeID:                      loan.OfficeID,
			ExternalID:                    postgres.TextPtr(c.ExternalID),
			TransactionTypeEnum:           domain.TransactionTypeRepayment,
			TransactionDate:               postgres.DatePtr(&txDate),
			SubmittedOnDate:               postgres.DatePtr(&txDate),
			CurrencyCode:                  loan.CurrencyCode,
			Amount:                        postgres.NumericFromFloat64(amount),
			PrincipalPortionDerived:       postgres.NumericFromFloat64(principalPortion),
			InterestPortionDerived:        postgres.NumericFromFloat64(interestPortion),
			FeeChargesPortionDerived:      postgres.NumericFromFloat64(0),
			PenaltyChargesPortionDerived:  postgres.NumericFromFloat64(0),
			OverpaymentPortionDerived:     postgres.NumericFromFloat64(overpayment),
			OutstandingLoanBalanceDerived: postgres.NumericFromFloat64(outstandingPrincipal),
			PaymentTypeID:                 postgres.Int8Ptr(c.PaymentTypeID),
			AccountNumber:                 postgres.TextPtr(c.AccountNumber),
			CheckNumber:                   postgres.TextPtr(c.CheckNumber),
			ReceiptNumber:                 postgres.TextPtr(c.ReceiptNumber),
			BankNumber:                    postgres.TextPtr(c.BankNumber),
			RoutingCode:                   postgres.TextPtr(c.RoutingCode),
			Note:                          postgres.TextPtr(c.Note),
			CreatedBy:                     postgres.Int8Ptr(&userID),
		})
		if err != nil {
			return err
		}
		if allComplete {
			status := domain.LoanStatusClosedObligationsMet
			if overpayment > 0 {
				status = domain.LoanStatusOverpaid
			}
			if _, err := q.CloseLoan(ctx, postgres.CloseLoanParams{
				LoanStatusEnum: int16(status),
				ClosedOnDate:   postgres.DatePtr(&txDate),
				ClosedBy:       postgres.Int8Ptr(&userID),
				TotalOverpaid:  postgres.NumericFromFloat64(overpayment),
				LastModifiedBy: postgres.Int8Ptr(&userID),
				ID:             loanID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{
		ResourceID: ptr(txID), LoanID: ptr(loanID), OfficeID: ptr(loan.OfficeID),
		ClientID: loan.ClientID, GroupID: loan.GroupID,
	}, nil
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// ---------- queries ----------

func (s *LoanAccountService) RetrieveAllLoans(ctx context.Context) ([]data.LoanData, error) {
	rows, err := s.store.Query.ListLoans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]data.LoanData, 0, len(rows))
	for _, row := range rows {
		loan := rowToLoan(row)
		d, err := s.toData(ctx, loan, false, false)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *LoanAccountService) RetrieveLoan(ctx context.Context, id int64, associations []string) (*data.LoanData, error) {
	loan, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.retrieveLoan(ctx, loan, associations)
}

func (s *LoanAccountService) RetrieveLoanByExternalID(ctx context.Context, externalID string, associations []string) (*data.LoanData, error) {
	loan, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	return s.retrieveLoan(ctx, loan, associations)
}

func (s *LoanAccountService) retrieveLoan(ctx context.Context, loan *domain.Loan, associations []string) (*data.LoanData, error) {
	withSchedule := false
	withTransactions := false
	for _, a := range associations {
		switch strings.ToLower(strings.TrimSpace(a)) {
		case "repaymentschedule":
			withSchedule = true
		case "transactions":
			withTransactions = true
		case "all":
			withSchedule, withTransactions = true, true
		}
	}
	d, err := s.toData(ctx, loan, withSchedule, withTransactions)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *LoanAccountService) ListLoanTransactions(ctx context.Context, id int64) ([]data.LoanTransactionData, error) {
	loan, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.transactionData(ctx, loan)
}

func (s *LoanAccountService) ListLoanTransactionsByExternalID(ctx context.Context, externalID string) ([]data.LoanTransactionData, error) {
	loan, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	return s.transactionData(ctx, loan)
}

func (s *LoanAccountService) transactionData(ctx context.Context, loan *domain.Loan) ([]data.LoanTransactionData, error) {
	rows, err := s.store.Query.ListLoanTransactions(ctx, loan.ID)
	if err != nil {
		return nil, err
	}
	out := make([]data.LoanTransactionData, 0, len(rows))
	for _, row := range rows {
		out = append(out, transactionToData(rowToTransaction(row), loan))
	}
	return out, nil
}

func (s *LoanAccountService) GetLoanTransaction(ctx context.Context, loanID int64, transactionID int64) (*data.LoanTransactionData, error) {
	loan, err := s.findByID(ctx, loanID)
	if err != nil {
		return nil, err
	}
	row, err := s.store.Query.GetLoanTransactionByID(ctx, postgres.GetLoanTransactionByIDParams{LoanID: loanID, ID: transactionID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.loan.transaction.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("Loan transaction with identifier %d does not exist", transactionID),
			Args:                     []any{transactionID},
		}
	}
	if err != nil {
		return nil, err
	}
	d := transactionToData(rowToTransaction(row), loan)
	return &d, nil
}

func (s *LoanAccountService) GetLoanTransactionByExternalID(ctx context.Context, loanExternalID string, transactionID int64) (*data.LoanTransactionData, error) {
	loan, err := s.findByExternalID(ctx, loanExternalID)
	if err != nil {
		return nil, err
	}
	return s.GetLoanTransaction(ctx, loan.ID, transactionID)
}

// ---------- data mapping ----------

func (s *LoanAccountService) toData(ctx context.Context, loan *domain.Loan, withSchedule, withTransactions bool) (data.LoanData, error) {
	currency := data.CurrencyData{Code: loan.CurrencyCode, DecimalPlaces: loan.DigitsAfterDecimal, InMultiplesOf: loan.InMultiplesOf}
	if row, err := s.store.Query.GetCurrencyByCode(ctx, loan.CurrencyCode); err == nil {
		currency.Name = row.Name
		currency.DisplaySymbol = postgres.StringValue(row.DisplaySymbol)
		currency.NameCode = row.InternationalizedNameCode
		currency.InMultiplesOf = postgres.Int16Value(row.CurrencyMultiplesof)
		if loan.InMultiplesOf != nil {
			currency.InMultiplesOf = loan.InMultiplesOf
		}
	}
	productName := ""
	if p, err := s.store.Query.GetLoanProductByID(ctx, loan.ProductID); err == nil {
		productName = p.Name
	}
	d := data.LoanData{
		ID:              loan.ID,
		AccountNo:       loan.AccountNo,
		ExternalID:      loan.ExternalID,
		Status:          domain.Status(loan.Status),
		ClientID:        loan.ClientID,
		GroupID:         loan.GroupID,
		OfficeID:        loan.OfficeID,
		LoanProductID:   loan.ProductID,
		LoanProductName: productName,
		LoanType:        domain.LoanType(loan.LoanType),

		Currency:           currency,
		Principal:          loan.Principal,
		ApprovedPrincipal:  loan.ApprovedPrincipal,
		ProposedPrincipal:  loan.Principal,
		NetDisbursalAmount: loan.NetDisbursalAmount,

		TermFrequency:                         loan.LoanTermFrequency,
		TermPeriodFrequencyType:               domain.PeriodFrequencyType(loan.LoanTermFrequencyType),
		NumberOfRepayments:                    loan.NumberOfRepayments,
		RepaymentEvery:                        loan.RepaymentEvery,
		FirstRepaymentDayOfMonth:              loan.FirstRepaymentDayOfMonth,
		SecondRepaymentDayOfMonth:             loan.SecondRepaymentDayOfMonth,
		FixedLength:                           loan.FixedLength,
		RepaymentFrequencyType:                domain.PeriodFrequencyType(loan.RepaymentFrequencyType),
		InterestRatePerPeriod:                 loan.InterestRatePerPeriod,
		InterestRateFrequencyType:             domain.InterestRateFrequencyType(loan.InterestRateFrequencyType),
		AnnualInterestRate:                    loan.AnnualInterestRate,
		AmortizationType:                      domain.AmortizationType(loan.AmortizationType),
		InterestType:                          domain.InterestType(loan.InterestType),
		InterestCalculationPeriodType:         domain.InterestCalculationPeriodType(loan.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: loan.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    loan.InArrearsTolerance,
		TransactionProcessingStrategyCode:     loan.TransactionProcessingStrategyCode,
		TransactionProcessingStrategyName:     loan.TransactionProcessingStrategyName,
		GraceOnPrincipalPayment:               loan.GraceOnPrincipalPayment,
		RecurringMoratoriumOnPrincipalPeriods: loan.RecurringMoratoriumOnPrincipalPeriods,
		GraceOnInterestPayment:                loan.GraceOnInterestPayment,
		GraceOnInterestCharged:                loan.GraceOnInterestCharged,
		GraceOnArrearsAgeing:                  loan.GraceOnArrearsAgeing,

		Timeline: &data.LoanTimelineData{
			SubmittedOnDate:          domain.DateString(&loan.SubmittedOnDate),
			RejectedOnDate:           domain.DateString(loan.RejectedOnDate),
			WithdrawnOnDate:          domain.DateString(loan.WithdrawnOnDate),
			ApprovedOnDate:           domain.DateString(loan.ApprovedOnDate),
			ExpectedDisbursementDate: domain.DateString(&loan.ExpectedDisbursementDate),
			ActualDisbursementDate:   domain.DateString(loan.DisbursementDate),
			ClosedOnDate:             domain.DateString(loan.ClosedOnDate),
		},
	}
	if row, err := s.store.Query.GetLoanByID(ctx, loan.ID); err == nil {
		d.Timeline.SubmittedOnDate = domain.DateString(postgres.DateValue(row.SubmittedOnDate))
		d.Timeline.RejectedOnDate = domain.DateString(postgres.DateValue(row.RejectedOnDate))
		d.Timeline.WithdrawnOnDate = domain.DateString(postgres.DateValue(row.WithdrawnOnDate))
		d.Timeline.ApprovedOnDate = domain.DateString(postgres.DateValue(row.ApprovedOnDate))
		d.Timeline.ExpectedDisbursementDate = domain.DateString(postgres.DateValue(row.ExpectedDisbursementDate))
		d.Timeline.ActualDisbursementDate = domain.DateString(postgres.DateValue(row.DisbursementDate))
		d.Timeline.ClosedOnDate = domain.DateString(postgres.DateValue(row.ClosedOnDate))
	}
	summary, schedule, txns, err := s.assembleLoanDetails(ctx, loan)
	if err != nil {
		return d, err
	}
	if loan.Status != domain.LoanStatusSubmittedAndPending && loan.Status != domain.LoanStatusApproved {
		d.Summary = &summary
	}
	if withSchedule && schedule != nil {
		d.RepaymentSchedule = schedule
	}
	if withTransactions && txns != nil {
		d.Transactions = txns
	}
	return d, nil
}

func (s *LoanAccountService) assembleLoanDetails(ctx context.Context, loan *domain.Loan) (data.LoanSummaryData, *data.LoanScheduleData, []data.LoanTransactionData, error) {
	currency := data.CurrencyData{Code: loan.CurrencyCode, DecimalPlaces: loan.DigitsAfterDecimal, InMultiplesOf: loan.InMultiplesOf}
	rows, err := s.store.Query.ListScheduleInstallments(ctx, loan.ID)
	if err != nil {
		return data.LoanSummaryData{}, nil, nil, err
	}
	txRows, err := s.store.Query.ListLoanTransactions(ctx, loan.ID)
	if err != nil {
		return data.LoanSummaryData{}, nil, nil, err
	}
	installments := make([]domain.RepaymentScheduleInstallment, 0, len(rows))
	for _, r := range rows {
		installments = append(installments, rowToInstallment(r))
	}
	summary := data.LoanSummaryData{Currency: currency}
	disbursed := 0.0
	for _, r := range txRows {
		tx := rowToTransaction(r)
		if tx.Type == domain.TransactionTypeDisbursement {
			disbursed = domain.NumericRound2(disbursed + tx.Amount)
		}
	}
	principalExpected := 0.0
	interestCharged := 0.0
	principalPaid := 0.0
	interestPaid := 0.0
	principalOutstanding := 0.0
	interestOutstanding := 0.0
	totalOutstanding := 0.0
	totalOverdue := 0.0
	todayDate := today()

	schedule := &data.LoanScheduleData{Currency: currency, TotalPrincipalDisbursed: disbursed}
	runningBalance := disbursed
	firstDate := time.Time{}
	lastDate := time.Time{}
	if loan.DisbursementDate != nil {
		firstDate = dateOnly(*loan.DisbursementDate)
	}
	for _, inst := range installments {
		principalExpected = domain.NumericRound2(principalExpected + inst.PrincipalAmount)
		interestCharged = domain.NumericRound2(interestCharged + inst.InterestAmount)
		principalPaid = domain.NumericRound2(principalPaid + inst.PrincipalPaid)
		interestPaid = domain.NumericRound2(interestPaid + inst.InterestPaid)
		principalOutstanding = domain.NumericRound2(principalOutstanding + inst.PrincipalOutstanding())
		interestOutstanding = domain.NumericRound2(interestOutstanding + inst.InterestOutstanding())
		instOutstanding := inst.TotalOutstanding()
		totalOutstanding = domain.NumericRound2(totalOutstanding + instOutstanding)
		instOverdue := 0.0
		if instOutstanding > 0 && inst.DueDate.Before(todayDate) {
			instOverdue = instOutstanding
			totalOverdue = domain.NumericRound2(totalOverdue + instOutstanding)
		}
		runningBalance = domain.NumericRound2(runningBalance - inst.PrincipalAmount)
		if runningBalance < 0 {
			runningBalance = 0
		}
		if firstDate.IsZero() || inst.FromDate.Before(firstDate) {
			firstDate = inst.FromDate
		}
		if inst.DueDate.After(lastDate) {
			lastDate = inst.DueDate
		}
		totalActual := domain.NumericRound2(inst.InterestPaid)
		totalDue := domain.NumericRound2(inst.PrincipalAmount + inst.InterestAmount)
		period := data.LoanSchedulePeriodData{
			Period:                          inst.Installment,
			FromDate:                        inst.FromDate.Format("2006-01-02"),
			DueDate:                         inst.DueDate.Format("2006-01-02"),
			ObligationsMetOnDate:            domain.DateString(inst.ObligationsMetOnDate),
			Complete:                        inst.Complete(),
			DaysInPeriod:                    inst.DaysInPeriod,
			PrincipalOriginalDue:            inst.PrincipalAmount,
			PrincipalDue:                    inst.PrincipalAmount,
			PrincipalPaid:                   inst.PrincipalPaid,
			PrincipalOutstanding:            inst.PrincipalOutstanding(),
			PrincipalLoanBalanceOutstanding: runningBalance,
			InterestOriginalDue:             inst.InterestAmount,
			InterestDue:                     inst.InterestAmount,
			InterestPaid:                    inst.InterestPaid,
			InterestOutstanding:             inst.InterestOutstanding(),
			TotalOriginalDueForPeriod:       totalDue,
			TotalDueForPeriod:               totalDue,
			TotalPaidForPeriod:              domain.NumericRound2(inst.PrincipalPaid + inst.InterestPaid),
			TotalPaidInAdvanceForPeriod:     0,
			TotalPaidLateForPeriod:          0,
			TotalOutstandingForPeriod:       instOutstanding,
			TotalOverdue:                    instOverdue,
			TotalActualCostOfLoanForPeriod:  totalActual,
			TotalInstallmentAmountForPeriod: totalDue,
		}
		schedule.Periods = append(schedule.Periods, period)
	}
	if disbursed == 0 && (loan.Status == domain.LoanStatusActive || loan.Status == domain.LoanStatusClosedObligationsMet || loan.Status == domain.LoanStatusOverpaid) {
		disbursed = loan.ApprovedPrincipal
		if disbursed <= 0 {
			disbursed = loan.Principal
		}
		schedule.TotalPrincipalDisbursed = disbursed
	}
	termDays := 0
	if !firstDate.IsZero() && !lastDate.IsZero() {
		termDays = int(lastDate.Sub(firstDate).Hours() / 24)
	}
	totalRepayment := domain.NumericRound2(principalPaid + interestPaid)
	for _, r := range txRows {
		tx := rowToTransaction(r)
		if tx.Type == domain.TransactionTypeRepayment {
			totalRepayment = domain.NumericRound2(totalRepayment + tx.OverpaymentPortion)
		}
	}
	schedule.LoanTermInDays = termDays
	schedule.TotalPrincipalExpected = principalExpected
	schedule.TotalPrincipalPaid = principalPaid
	schedule.TotalInterestCharged = interestCharged
	schedule.TotalRepaymentExpected = domain.NumericRound2(principalExpected + interestCharged)
	schedule.TotalRepayment = totalRepayment
	schedule.TotalOutstanding = totalOutstanding

	summary.PrincipalDisbursed = disbursed
	summary.PrincipalPaid = principalPaid
	summary.PrincipalOutstanding = principalOutstanding
	summary.InterestCharged = interestCharged
	summary.InterestPaid = interestPaid
	summary.InterestOutstanding = interestOutstanding
	summary.TotalExpectedRepayment = schedule.TotalRepaymentExpected
	summary.TotalRepayment = totalRepayment
	summary.TotalExpectedCostOfLoan = interestCharged
	summary.TotalCostOfLoan = interestPaid
	summary.TotalOutstanding = totalOutstanding
	summary.TotalOverdue = totalOverdue
	summary.TotalWaived = 0
	summary.TotalWrittenOff = 0
	summary.PrincipalOverdue = 0
	summary.InterestOverdue = 0
	for _, inst := range installments {
		if inst.TotalOutstanding() > 0 && inst.DueDate.Before(todayDate) {
			summary.PrincipalOverdue = domain.NumericRound2(summary.PrincipalOverdue + inst.PrincipalOutstanding())
			summary.InterestOverdue = domain.NumericRound2(summary.InterestOverdue + inst.InterestOutstanding())
		}
	}

	txns := make([]data.LoanTransactionData, 0, len(txRows))
	for _, r := range txRows {
		txns = append(txns, transactionToData(rowToTransaction(r), loan))
	}
	return summary, schedule, txns, nil
}

func transactionToData(tx domain.LoanTransaction, loan *domain.Loan) data.LoanTransactionData {
	enum := domain.TransactionType(tx.Type)
	d := data.LoanTransactionData{
		ID:       tx.ID,
		LoanID:   tx.LoanID,
		OfficeID: tx.OfficeID,
		Type: data.LoanTransactionTypeData{
			ID: enum.ID, Code: enum.Code, Value: enum.Value,
			Disbursement: tx.Type == domain.TransactionTypeDisbursement,
			Repayment:    tx.Type == domain.TransactionTypeRepayment,
		},
		Date:                   tx.Date.Format("2006-01-02"),
		Currency:               data.CurrencyData{Code: tx.CurrencyCode, DecimalPlaces: loan.DigitsAfterDecimal},
		Amount:                 tx.Amount,
		NetDisbursalAmount:     tx.NetDisbursalAmount,
		PrincipalPortion:       tx.PrincipalPortion,
		InterestPortion:        tx.InterestPortion,
		FeeChargesPortion:      tx.FeeChargesPortion,
		PenaltyChargesPortion:  tx.PenaltyChargesPortion,
		OverpaymentPortion:     tx.OverpaymentPortion,
		OutstandingLoanBalance: tx.OutstandingLoanBalance,
		ExternalID:             tx.ExternalID,
		SubmittedOnDate:        tx.SubmittedOnDate.Format("2006-01-02"),
		ManuallyReversed:       tx.ManuallyReversed,
		Note:                   tx.Note,
		PaymentTypeID:          tx.PaymentTypeID,
		AccountNumber:          tx.AccountNumber,
		CheckNumber:            tx.CheckNumber,
		ReceiptNumber:          tx.ReceiptNumber,
		BankNumber:             tx.BankNumber,
		RoutingCode:            tx.RoutingCode,
	}
	return d
}

// ---------- DB mapping ----------

func rowToLoan(r postgres.MLoan) *domain.Loan {
	l := &domain.Loan{
		ID: r.ID, AccountNo: r.AccountNo, ExternalID: postgres.StringPtr(r.ExternalID),
		ClientID: postgres.Int64Value(r.ClientID), GroupID: postgres.Int64Value(r.GroupID),
		OfficeID: r.OfficeID, ProductID: r.ProductID,
		LoanType: int(r.LoanTypeEnum), Status: int(r.LoanStatusEnum),
		CurrencyCode: r.CurrencyCode, DigitsAfterDecimal: int(r.DigitsAfterDecimal),
		InMultiplesOf:      postgres.Int16Value(r.InMultiplesOf),
		Principal:          postgres.NumericFloat64Value(r.PrincipalAmount),
		ApprovedPrincipal:  postgres.NumericFloat64Value(r.ApprovedPrincipal),
		NetDisbursalAmount: postgres.NumericFloat64(r.NetDisbursalAmount),
		LoanTermFrequency:  int(r.LoanTermFrequency), LoanTermFrequencyType: int(r.LoanTermFrequencyType),
		NumberOfRepayments: int(r.NumberOfRepayments), RepaymentEvery: int(r.RepaymentEvery),
		RepaymentFrequencyType:    int(r.RepaymentFrequencyType),
		FirstRepaymentDayOfMonth:  postgres.Int16Value(r.FirstRepaymentDayOfMonth),
		SecondRepaymentDayOfMonth: postgres.Int16Value(r.SecondRepaymentDayOfMonth),
		FixedLength:               postgres.Int32Value(r.FixedLength),
		InterestRatePerPeriod:     postgres.NumericFloat64Value(r.InterestRatePerPeriod),
		InterestRateFrequencyType: int(r.InterestRateFrequencyType),
		AnnualInterestRate:        postgres.NumericFloat64Value(r.AnnualInterestRate),
		AmortizationType:          int(r.AmortizationType), InterestType: int(r.InterestType),
		InterestCalculationPeriodType:         int(r.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: r.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    postgres.NumericFloat64(r.InArrearsTolerance),
		TransactionProcessingStrategyCode:     r.TransactionProcessingStrategyCode,
		TransactionProcessingStrategyName:     postgres.StringValue(r.TransactionProcessingStrategyName),
		GraceOnPrincipalPayment:               int(r.GraceOnPrincipalPayment),
		RecurringMoratoriumOnPrincipalPeriods: int(r.RecurringMoratoriumOnPrincipalPeriods),
		GraceOnInterestPayment:                int(r.GraceOnInterestPayment),
		GraceOnInterestCharged:                int(r.GraceOnInterestCharged),
		GraceOnArrearsAgeing:                  int(r.GraceOnArrearsAgeing),
		DaysInMonthType:                       int(r.DaysInMonthType), DaysInYearType: int(r.DaysInYearType),
		SubmittedByUserID: postgres.Int64Value(r.SubmittedByUserid),
		ApprovedBy:        postgres.Int64Value(r.ApprovedBy), RejectedBy: postgres.Int64Value(r.RejectedBy),
		WithdrawnBy: postgres.Int64Value(r.WithdrawnBy), DisbursedBy: postgres.Int64Value(r.DisbursedBy),
		ClosedBy:      postgres.Int64Value(r.ClosedBy),
		LoanOfficerID: postgres.Int64Value(r.LoanOfficerID),
		LoanPurposeID: postgres.Int64Value(r.LoanPurposeID),
		FundID:        postgres.Int64Value(r.FundID),
		TotalOverpaid: postgres.NumericFloat64Value(r.TotalOverpaid),
	}
	if d := postgres.DateValue(r.ExpectedDisbursementDate); d != nil {
		l.ExpectedDisbursementDate = *d
	}
	if d := postgres.DateValue(r.SubmittedOnDate); d != nil {
		l.SubmittedOnDate = *d
	}
	l.DisbursementDate = postgres.DateValue(r.DisbursementDate)
	l.ApprovedOnDate = postgres.DateValue(r.ApprovedOnDate)
	l.RejectedOnDate = postgres.DateValue(r.RejectedOnDate)
	l.WithdrawnOnDate = postgres.DateValue(r.WithdrawnOnDate)
	l.ClosedOnDate = postgres.DateValue(r.ClosedOnDate)
	if r.CreatedOnUtc.Valid {
		l.CreatedOnUtc = r.CreatedOnUtc.Time
	}
	if r.LastModifiedOnUtc.Valid {
		l.LastModifiedOnUtc = r.LastModifiedOnUtc.Time
	}
	return l
}

func rowToInstallment(r postgres.MLoanRepaymentSchedule) domain.RepaymentScheduleInstallment {
	i := domain.RepaymentScheduleInstallment{
		ID: r.ID, LoanID: r.LoanID, Installment: int(r.Installment),
		ObligationsMetOnDate: postgres.DateValue(r.ObligationsMetOnDate),
		DaysInPeriod:         int(r.DaysInPeriod),
		PrincipalAmount:      postgres.NumericFloat64Value(r.PrincipalAmount),
		PrincipalPaid:        postgres.NumericFloat64Value(r.PrincipalCompletedDerived),
		InterestAmount:       postgres.NumericFloat64Value(r.InterestAmount),
		InterestPaid:         postgres.NumericFloat64Value(r.InterestCompletedDerived),
		FeeChargesAmount:     postgres.NumericFloat64Value(r.FeeChargesAmount),
		PenaltyChargesAmount: postgres.NumericFloat64Value(r.PenaltyChargesAmount),
	}
	if d := postgres.DateValue(r.FromDate); d != nil {
		i.FromDate = *d
	}
	if d := postgres.DateValue(r.DueDate); d != nil {
		i.DueDate = *d
	}
	return i
}

func rowToTransaction(r postgres.MLoanTransaction) domain.LoanTransaction {
	tx := domain.LoanTransaction{
		ID: r.ID, LoanID: r.LoanID, OfficeID: r.OfficeID,
		ExternalID:             postgres.StringPtr(r.ExternalID),
		Type:                   int(r.TransactionTypeEnum),
		CurrencyCode:           r.CurrencyCode,
		Amount:                 postgres.NumericFloat64Value(r.Amount),
		PrincipalPortion:       postgres.NumericFloat64Value(r.PrincipalPortionDerived),
		InterestPortion:        postgres.NumericFloat64Value(r.InterestPortionDerived),
		FeeChargesPortion:      postgres.NumericFloat64Value(r.FeeChargesPortionDerived),
		PenaltyChargesPortion:  postgres.NumericFloat64Value(r.PenaltyChargesPortionDerived),
		OverpaymentPortion:     postgres.NumericFloat64Value(r.OverpaymentPortionDerived),
		OutstandingLoanBalance: postgres.NumericFloat64Value(r.OutstandingLoanBalanceDerived),
		NetDisbursalAmount:     postgres.NumericFloat64(r.NetDisbursalAmount),
		PaymentTypeID:          postgres.Int64Value(r.PaymentTypeID),
		AccountNumber:          postgres.StringPtr(r.AccountNumber),
		CheckNumber:            postgres.StringPtr(r.CheckNumber),
		ReceiptNumber:          postgres.StringPtr(r.ReceiptNumber),
		BankNumber:             postgres.StringPtr(r.BankNumber),
		RoutingCode:            postgres.StringPtr(r.RoutingCode),
		Note:                   postgres.StringPtr(r.Note),
		ManuallyReversed:       r.ManuallyReversed,
	}
	if d := postgres.DateValue(r.TransactionDate); d != nil {
		tx.Date = *d
	}
	if d := postgres.DateValue(r.SubmittedOnDate); d != nil {
		tx.SubmittedOnDate = *d
	}
	if r.CreatedOnUtc.Valid {
		tx.CreatedOnUtc = r.CreatedOnUtc.Time
	}
	return tx
}

func toCreateLoanParams(l *domain.Loan, userID int64) postgres.CreateLoanParams {
	return postgres.CreateLoanParams{
		AccountNo: l.AccountNo, ExternalID: postgres.TextPtr(l.ExternalID),
		ClientID: postgres.Int8Ptr(l.ClientID), GroupID: postgres.Int8Ptr(l.GroupID),
		OfficeID: l.OfficeID, ProductID: l.ProductID,
		LoanTypeEnum: int16(l.LoanType), LoanStatusEnum: int16(l.Status),
		CurrencyCode: l.CurrencyCode, DigitsAfterDecimal: int16(l.DigitsAfterDecimal),
		InMultiplesOf:      postgres.Int2Ptr(l.InMultiplesOf),
		PrincipalAmount:    postgres.NumericFromFloat64(l.Principal),
		ApprovedPrincipal:  postgres.NumericFromFloat64(l.ApprovedPrincipal),
		NetDisbursalAmount: postgres.NumericFromFloat64Ptr(l.NetDisbursalAmount),
		LoanTermFrequency:  int32(l.LoanTermFrequency), LoanTermFrequencyType: int16(l.LoanTermFrequencyType),
		NumberOfRepayments: int32(l.NumberOfRepayments), RepaymentEvery: int32(l.RepaymentEvery),
		RepaymentFrequencyType:    int16(l.RepaymentFrequencyType),
		FirstRepaymentDayOfMonth:  postgres.Int2Ptr(l.FirstRepaymentDayOfMonth),
		SecondRepaymentDayOfMonth: postgres.Int2Ptr(l.SecondRepaymentDayOfMonth),
		FixedLength:               postgres.Int4Ptr(l.FixedLength),
		InterestRatePerPeriod:     postgres.NumericFromFloat64(l.InterestRatePerPeriod),
		InterestRateFrequencyType: int16(l.InterestRateFrequencyType),
		AnnualInterestRate:        postgres.NumericFromFloat64(l.AnnualInterestRate),
		AmortizationType:          int16(l.AmortizationType), InterestType: int16(l.InterestType),
		InterestCalculationPeriodType:         int16(l.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: l.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    postgres.NumericFromFloat64Ptr(l.InArrearsTolerance),
		TransactionProcessingStrategyCode:     l.TransactionProcessingStrategyCode,
		TransactionProcessingStrategyName:     postgres.TextPtr(&l.TransactionProcessingStrategyName),
		GraceOnPrincipalPayment:               int32(l.GraceOnPrincipalPayment),
		RecurringMoratoriumOnPrincipalPeriods: int32(l.RecurringMoratoriumOnPrincipalPeriods),
		GraceOnInterestPayment:                int32(l.GraceOnInterestPayment),
		GraceOnInterestCharged:                int32(l.GraceOnInterestCharged),
		GraceOnArrearsAgeing:                  int32(l.GraceOnArrearsAgeing),
		DaysInMonthType:                       int16(l.DaysInMonthType), DaysInYearType: int16(l.DaysInYearType),
		ExpectedDisbursementDate: postgres.DatePtr(&l.ExpectedDisbursementDate),
		SubmittedOnDate:          postgres.DatePtr(&l.SubmittedOnDate),
		SubmittedByUserid:        postgres.Int8Ptr(&userID),
		LoanOfficerID:            postgres.Int8Ptr(l.LoanOfficerID),
		LoanPurposeID:            postgres.Int8Ptr(l.LoanPurposeID),
		FundID:                   postgres.Int8Ptr(l.FundID),
		CreatedBy:                postgres.Int8Ptr(&userID), LastModifiedBy: postgres.Int8Ptr(&userID),
	}
}

func toUpdateLoanParams(l *domain.Loan, userID int64) postgres.UpdateLoanApplicationParams {
	return postgres.UpdateLoanApplicationParams{
		ID: l.ID, AccountNo: l.AccountNo, ExternalID: postgres.TextPtr(l.ExternalID),
		ClientID: postgres.Int8Ptr(l.ClientID), GroupID: postgres.Int8Ptr(l.GroupID),
		LoanTypeEnum:      int16(l.LoanType),
		PrincipalAmount:   postgres.NumericFromFloat64(l.Principal),
		LoanTermFrequency: int32(l.LoanTermFrequency), LoanTermFrequencyType: int16(l.LoanTermFrequencyType),
		NumberOfRepayments: int32(l.NumberOfRepayments), RepaymentEvery: int32(l.RepaymentEvery),
		RepaymentFrequencyType:    int16(l.RepaymentFrequencyType),
		FirstRepaymentDayOfMonth:  postgres.Int2Ptr(l.FirstRepaymentDayOfMonth),
		SecondRepaymentDayOfMonth: postgres.Int2Ptr(l.SecondRepaymentDayOfMonth),
		FixedLength:               postgres.Int4Ptr(l.FixedLength),
		InterestRatePerPeriod:     postgres.NumericFromFloat64(l.InterestRatePerPeriod),
		InterestRateFrequencyType: int16(l.InterestRateFrequencyType),
		AnnualInterestRate:        postgres.NumericFromFloat64(l.AnnualInterestRate),
		AmortizationType:          int16(l.AmortizationType), InterestType: int16(l.InterestType),
		InterestCalculationPeriodType:         int16(l.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: l.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    postgres.NumericFromFloat64Ptr(l.InArrearsTolerance),
		TransactionProcessingStrategyCode:     l.TransactionProcessingStrategyCode,
		TransactionProcessingStrategyName:     postgres.TextPtr(&l.TransactionProcessingStrategyName),
		GraceOnPrincipalPayment:               int32(l.GraceOnPrincipalPayment),
		RecurringMoratoriumOnPrincipalPeriods: int32(l.RecurringMoratoriumOnPrincipalPeriods),
		GraceOnInterestPayment:                int32(l.GraceOnInterestPayment),
		GraceOnInterestCharged:                int32(l.GraceOnInterestCharged),
		GraceOnArrearsAgeing:                  int32(l.GraceOnArrearsAgeing),
		ExpectedDisbursementDate:              postgres.DatePtr(&l.ExpectedDisbursementDate),
		SubmittedOnDate:                       postgres.DatePtr(&l.SubmittedOnDate),
		LoanOfficerID:                         postgres.Int8Ptr(l.LoanOfficerID),
		LoanPurposeID:                         postgres.Int8Ptr(l.LoanPurposeID),
		FundID:                                postgres.Int8Ptr(l.FundID),
		LastModifiedBy:                        postgres.Int8Ptr(&userID),
	}
}

// ---------- command application and product rules ----------

func applyLoanCommand(l *domain.Loan, c serialization.LoanApplicationCommand) {
	applyLoanCommandWithChanges(l, c, nil)
}

func setStr(changes map[string]any, name string, dst *string, src *string) {
	if src == nil {
		return
	}
	v := strings.TrimSpace(*src)
	if changes == nil || *dst != v {
		if changes != nil {
			changes[name] = v
		}
		*dst = v
	}
}
func setStrPtr(changes map[string]any, name string, dst **string, src *string) {
	if src == nil {
		return
	}
	v := strings.TrimSpace(*src)
	if changes == nil || *dst == nil || **dst != v {
		if changes != nil {
			changes[name] = v
		}
		*dst = copyString(&v)
	}
}
func setIntVal(changes map[string]any, name string, dst *int, src *int) {
	if src == nil {
		return
	}
	if changes == nil || *dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = *src
	}
}
func setIntPtrVal(changes map[string]any, name string, dst **int, src *int) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyInt(src)
	}
}
func setInt64PtrVal(changes map[string]any, name string, dst **int64, src *int64) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyInt64(src)
	}
}
func setFloatVal(changes map[string]any, name string, dst *float64, src *float64) {
	if src == nil {
		return
	}
	if changes == nil || *dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = *src
	}
}
func setFloatPtrVal(changes map[string]any, name string, dst **float64, src *float64) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyFloat(src)
	}
}
func setDateVal(changes map[string]any, name string, dst *time.Time, src *time.Time) {
	if src == nil {
		return
	}
	v := dateOnly(*src)
	if changes == nil || !dst.Equal(v) {
		if changes != nil {
			changes[name] = v.Format("2006-01-02")
		}
		*dst = v
	}
}
func applyLoanCommandWithChanges(l *domain.Loan, c serialization.LoanApplicationCommand, changes map[string]any) {
	setInt64PtrVal(changes, "clientId", &l.ClientID, c.ClientID)
	setInt64PtrVal(changes, "groupId", &l.GroupID, c.GroupID)
	setIntVal(changes, "loanType", &l.LoanType, c.LoanType)
	setStr(changes, "accountNo", &l.AccountNo, c.AccountNo)
	setStrPtr(changes, "externalId", &l.ExternalID, c.ExternalID)
	setFloatVal(changes, "principal", &l.Principal, c.Principal)
	setIntVal(changes, "loanTermFrequency", &l.LoanTermFrequency, c.LoanTermFrequency)
	setIntVal(changes, "loanTermFrequencyType", &l.LoanTermFrequencyType, c.LoanTermFrequencyType)
	setIntVal(changes, "numberOfRepayments", &l.NumberOfRepayments, c.NumberOfRepayments)
	setIntVal(changes, "repaymentEvery", &l.RepaymentEvery, c.RepaymentEvery)
	setIntVal(changes, "repaymentFrequencyType", &l.RepaymentFrequencyType, c.RepaymentFrequencyType)
	setIntPtrVal(changes, "firstRepaymentDayOfMonth", &l.FirstRepaymentDayOfMonth, c.FirstRepaymentDayOfMonth)
	setIntPtrVal(changes, "secondRepaymentDayOfMonth", &l.SecondRepaymentDayOfMonth, c.SecondRepaymentDayOfMonth)
	setIntPtrVal(changes, "fixedLength", &l.FixedLength, c.FixedLength)
	setFloatVal(changes, "interestRatePerPeriod", &l.InterestRatePerPeriod, c.InterestRatePerPeriod)
	setIntVal(changes, "interestRateFrequencyType", &l.InterestRateFrequencyType, c.InterestRateFrequencyType)
	setIntVal(changes, "amortizationType", &l.AmortizationType, c.AmortizationType)
	setIntVal(changes, "interestType", &l.InterestType, c.InterestType)
	setIntVal(changes, "interestCalculationPeriodType", &l.InterestCalculationPeriodType, c.InterestCalculationPeriodType)
	if c.AllowPartialPeriodInterestCalculation != nil {
		if changes == nil || l.AllowPartialPeriodInterestCalculation != *c.AllowPartialPeriodInterestCalculation {
			l.AllowPartialPeriodInterestCalculation = *c.AllowPartialPeriodInterestCalculation
			if changes != nil {
				changes["allowPartialPeriodInterestCalculation"] = l.AllowPartialPeriodInterestCalculation
			}
		}
	}
	setFloatPtrVal(changes, "inArrearsTolerance", &l.InArrearsTolerance, c.InArrearsTolerance)
	if c.TransactionProcessingStrategyCode != nil {
		code := strings.TrimSpace(*c.TransactionProcessingStrategyCode)
		if changes == nil || l.TransactionProcessingStrategyCode != code {
			l.TransactionProcessingStrategyCode = code
			if changes != nil {
				changes["transactionProcessingStrategyCode"] = code
			}
		}
	}
	setIntVal(changes, "graceOnPrincipalPayment", &l.GraceOnPrincipalPayment, c.GraceOnPrincipalPayment)
	setIntVal(changes, "recurringMoratoriumOnPrincipalPeriods", &l.RecurringMoratoriumOnPrincipalPeriods, c.RecurringMoratoriumOnPrincipalPeriods)
	setIntVal(changes, "graceOnInterestPayment", &l.GraceOnInterestPayment, c.GraceOnInterestPayment)
	setIntVal(changes, "graceOnInterestCharged", &l.GraceOnInterestCharged, c.GraceOnInterestCharged)
	setIntVal(changes, "graceOnArrearsAgeing", &l.GraceOnArrearsAgeing, c.GraceOnArrearsAgeing)
	setDateVal(changes, "expectedDisbursementDate", &l.ExpectedDisbursementDate, c.ExpectedDisbursementDate)
	setDateVal(changes, "submittedOnDate", &l.SubmittedOnDate, c.SubmittedOnDate)
	setInt64PtrVal(changes, "loanOfficerId", &l.LoanOfficerID, c.LoanOfficerID)
	setInt64PtrVal(changes, "loanPurposeId", &l.LoanPurposeID, c.LoanPurposeID)
	setInt64PtrVal(changes, "fundId", &l.FundID, c.FundID)
}

func applyProductDefaults(l *domain.Loan, p postgres.MProductLoan) {
	l.CurrencyCode = p.CurrencyCode
	l.DigitsAfterDecimal = int(p.DigitsAfterDecimal)
	if l.InMultiplesOf == nil {
		l.InMultiplesOf = postgres.Int16Value(p.InMultiplesOf)
	}
	if l.InterestRateFrequencyType == 0 {
		l.InterestRateFrequencyType = int(p.InterestPeriodFrequencyEnum)
	}
	if l.InArrearsTolerance == nil {
		l.InArrearsTolerance = postgres.NumericFloat64(p.ArrearstoleranceAmount)
	}
	l.DaysInMonthType = int(p.DaysInMonthEnum)
	l.DaysInYearType = int(p.DaysInYearEnum)
	if l.DaysInMonthType == 0 {
		l.DaysInMonthType = 1
	}
	if l.DaysInYearType == 0 {
		l.DaysInYearType = 1
	}
}

func checkProductImplemented(p postgres.MProductLoan) error {
	if p.AccountingType != 1 {
		return &domain.NotImplementedError{Message: "Loan products with accounting enabled are not implemented by the loan service yet."}
	}
	if p.MultiDisburseLoan {
		return &domain.NotImplementedError{Message: "Multi-disbursement loan products are not implemented by the loan service yet."}
	}
	if p.InterestRecalculationEnabled {
		return &domain.NotImplementedError{Message: "Loan products with interest recalculation are not implemented by the loan service yet."}
	}
	return nil
}

func validateProductConstraints(l *domain.Loan, p postgres.MProductLoan) error {
	b := core.NewDataValidatorBuilder(nil).Resource("loan")
	if min := postgres.NumericFloat64(p.MinPrincipalAmount); min != nil && l.Principal < *min {
		b.Parameter("principal").Value(l.Principal).FailWithExactCodeAndMessage(
			"validation.msg.loan.principal.is.less.than.minPrincipal",
			fmt.Sprintf("The parameter `principal` must be greater than or equal to %.2f.", *min), l.Principal, *min)
	}
	if max := postgres.NumericFloat64(p.MaxPrincipalAmount); max != nil && l.Principal > *max {
		b.Parameter("principal").Value(l.Principal).FailWithExactCodeAndMessage(
			"validation.msg.loan.principal.is.greater.than.maxPrincipal",
			fmt.Sprintf("The parameter `principal` must be less than or equal to %.2f.", *max), l.Principal, *max)
	}
	if p.MinNumberOfRepayments.Valid && int32(l.NumberOfRepayments) < p.MinNumberOfRepayments.Int32 {
		b.Parameter("numberOfRepayments").Value(l.NumberOfRepayments).FailWithExactCodeAndMessage(
			"validation.msg.loan.numberofrepayments.is.less.than.minimum.numberofrepayments",
			fmt.Sprintf("The parameter `numberOfRepayments` must be greater than or equal to %d.", p.MinNumberOfRepayments.Int32),
			l.NumberOfRepayments, p.MinNumberOfRepayments.Int32)
	}
	if p.MaxNumberOfRepayments.Valid && int32(l.NumberOfRepayments) > p.MaxNumberOfRepayments.Int32 {
		b.Parameter("numberOfRepayments").Value(l.NumberOfRepayments).FailWithExactCodeAndMessage(
			"validation.msg.loan.numberofrepayments.is.greater.than.maximum.numberofrepayments",
			fmt.Sprintf("The parameter `numberOfRepayments` must be less than or equal to %d.", p.MaxNumberOfRepayments.Int32),
			l.NumberOfRepayments, p.MaxNumberOfRepayments.Int32)
	}
	if min := postgres.NumericFloat64(p.MinNominalInterestRatePerPeriod); min != nil && l.InterestRatePerPeriod < *min {
		b.Parameter("interestRatePerPeriod").Value(l.InterestRatePerPeriod).FailWithExactCodeAndMessage(
			"validation.msg.loan.interestrateperperiod.is.less.than.minimum.interestrateperperiod",
			fmt.Sprintf("The parameter `interestRatePerPeriod` must be greater than or equal to %.2f.", *min),
			l.InterestRatePerPeriod, *min)
	}
	if max := postgres.NumericFloat64(p.MaxNominalInterestRatePerPeriod); max != nil && l.InterestRatePerPeriod > *max {
		b.Parameter("interestRatePerPeriod").Value(l.InterestRatePerPeriod).FailWithExactCodeAndMessage(
			"validation.msg.loan.interestrateperperiod.is.greater.than.maximum.interestrateperperiod",
			fmt.Sprintf("The parameter `interestRatePerPeriod` must be less than or equal to %.2f.", *max),
			l.InterestRatePerPeriod, *max)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func validateProductDates(l *domain.Loan, p postgres.MProductLoan) error {
	if start := postgres.DateValue(p.StartDate); start != nil && dateOnly(l.SubmittedOnDate).Before(dateOnly(*start)) {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.application.submitted.on.date.cannot.be.before.the.loan.product.start.date",
			DefaultUserMessage:       "submittedOnDate cannot be before the loan product startDate.",
			Args:                     []any{l.SubmittedOnDate.Format("2006-01-02"), start.Format("2006-01-02")},
		}
	}
	if end := postgres.DateValue(p.CloseDate); end != nil && dateOnly(l.SubmittedOnDate).After(dateOnly(*end)) {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.application.submitted.on.date.cannot.be.after.the.loan.product.close.date",
			DefaultUserMessage:       "submittedOnDate cannot be after the loan product closeDate.",
			Args:                     []any{l.SubmittedOnDate.Format("2006-01-02"), end.Format("2006-01-02")},
		}
	}
	return nil
}

func annualRate(rate float64, frequency int) float64 {
	switch frequency {
	case domain.PeriodMonths:
		return domain.NumericRound2(rate * 12)
	case domain.PeriodYears:
		return domain.NumericRound2(rate)
	case domain.PeriodDays:
		return domain.NumericRound2(rate * 365)
	case domain.PeriodWholeTerm:
		return domain.NumericRound2(rate)
	default:
		return domain.NumericRound2(rate)
	}
}

func randomAccountNo(length int) string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			out[i] = chars[i%len(chars)]
			continue
		}
		out[i] = chars[n.Int64()]
	}
	return string(out)
}

// Template returns the loan application template supported by this service.
func (s *LoanAccountService) Template(ctx context.Context) (*data.LoanApplicationTemplateData, error) {
	out := &data.LoanApplicationTemplateData{
		TermFrequencyTypeOptions: []core.EnumOptionData{
			domain.PeriodFrequencyType(domain.PeriodDays), domain.PeriodFrequencyType(domain.PeriodWeeks),
			domain.PeriodFrequencyType(domain.PeriodMonths), domain.PeriodFrequencyType(domain.PeriodYears),
		},
		RepaymentFrequencyTypeOptions: []core.EnumOptionData{
			domain.PeriodFrequencyType(domain.PeriodDays), domain.PeriodFrequencyType(domain.PeriodWeeks),
			domain.PeriodFrequencyType(domain.PeriodMonths), domain.PeriodFrequencyType(domain.PeriodYears),
			domain.PeriodFrequencyType(domain.PeriodSemiMonthly),
		},
		InterestRateFrequencyTypeOptions: []core.EnumOptionData{
			domain.InterestRateFrequencyType(domain.PeriodMonths),
			domain.InterestRateFrequencyType(domain.PeriodYears),
			domain.InterestRateFrequencyType(domain.PeriodWholeTerm),
		},
		AmortizationTypeOptions: []core.EnumOptionData{
			domain.AmortizationType(domain.AmortizationEqualPrincipal),
			domain.AmortizationType(domain.AmortizationEqualInstallments),
		},
		InterestTypeOptions: []core.EnumOptionData{
			domain.InterestType(domain.InterestDecliningBalance),
			domain.InterestType(domain.InterestFlat),
		},
		InterestCalculationPeriodTypeOptions: []core.EnumOptionData{
			domain.InterestCalculationPeriodType(domain.InterestPeriodDaily),
			domain.InterestCalculationPeriodType(domain.InterestPeriodSameAsRepaymentPeriod),
		},
	}
	products, err := s.store.Query.ListLoanProducts(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range products {
		opt := data.LoanProductOption{ID: p.ID, Name: p.Name, ShortName: p.ShortName,
			Principal:          postgres.NumericFloat64Value(p.PrincipalAmount),
			NumberOfRepayments: int(p.NumberOfRepayments), RepaymentEvery: int(p.RepayEvery),
			InterestRatePerPeriod:             postgres.NumericFloat64Value(p.NominalInterestRatePerPeriod),
			TransactionProcessingStrategyCode: p.LoanTransactionStrategyCode,
			TransactionProcessingStrategyName: postgres.StringValue(p.LoanTransactionStrategyName),
		}
		opt.Currency = &data.CurrencyData{Code: p.CurrencyCode, DecimalPlaces: int(p.DigitsAfterDecimal)}
		opt.RepaymentFrequencyType = ptr(domain.PeriodFrequencyType(int(p.RepaymentPeriodFrequencyEnum)))
		opt.InterestRateFrequencyType = ptr(domain.InterestRateFrequencyType(int(p.InterestPeriodFrequencyEnum)))
		opt.AmortizationType = ptr(domain.AmortizationType(int(p.AmortizationMethodEnum)))
		opt.InterestType = ptr(domain.InterestType(int(p.InterestMethodEnum)))
		opt.InterestCalculationPeriodType = ptr(domain.InterestCalculationPeriodType(int(p.InterestCalculatedInPeriodEnum)))
		out.ProductOptions = append(out.ProductOptions, opt)
	}
	currencies, err := s.store.Query.ListCurrencies(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range currencies {
		out.CurrencyOptions = append(out.CurrencyOptions, data.CurrencyData{
			Code: c.Code, Name: c.Name, DecimalPlaces: int(c.DecimalPlaces),
			InMultiplesOf: postgres.Int16Value(c.CurrencyMultiplesof),
			DisplaySymbol: postgres.StringValue(c.DisplaySymbol), NameCode: c.InternationalizedNameCode,
		})
	}
	funds, err := s.store.Query.ListFunds(ctx)
	if err != nil {
		return nil, err
	}
	for _, f := range funds {
		out.FundOptions = append(out.FundOptions, data.FundOption{ID: f.ID, Name: postgres.StringValue(f.Name)})
	}
	for _, st := range loanproductdomain.TransactionProcessingStrategies {
		out.TransactionProcessingStrategyOptions = append(out.TransactionProcessingStrategyOptions, data.LoanProductOption{
			ID: st.ID, Name: st.Name, TransactionProcessingStrategyCode: st.Code, TransactionProcessingStrategyName: st.Name,
		})
	}
	// Keep imports stable when optional template sections are extended.
	_ = loanproductdomain.TransactionProcessingStrategies
	return out, nil
}
