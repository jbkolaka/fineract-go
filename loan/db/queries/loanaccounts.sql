-- name: CreateLoan :one
INSERT INTO m_loan (
    account_no, external_id, client_id, group_id, office_id, product_id, loan_type_enum, loan_status_enum,
    currency_code, digits_after_decimal, in_multiples_of,
    principal_amount, approved_principal, net_disbursal_amount,
    loan_term_frequency, loan_term_frequency_type,
    number_of_repayments, repayment_every, repayment_frequency_type,
    first_repayment_day_of_month, second_repayment_day_of_month, fixed_length,
    interest_rate_per_period, interest_rate_frequency_type, annual_interest_rate,
    amortization_type, interest_type, interest_calculation_period_type,
    allow_partial_period_interest_calculation, in_arrears_tolerance,
    transaction_processing_strategy_code, transaction_processing_strategy_name,
    grace_on_principal_payment, recurring_moratorium_on_principal_periods,
    grace_on_interest_payment, grace_on_interest_charged, grace_on_arrears_ageing,
    days_in_month_type, days_in_year_type,
    expected_disbursement_date, submitted_on_date, submitted_by_userid,
    loan_officer_id, loan_purpose_id, fund_id, created_by, last_modified_by
) VALUES (
    sqlc.arg(account_no), sqlc.narg(external_id), sqlc.narg(client_id), sqlc.narg(group_id),
    sqlc.arg(office_id), sqlc.arg(product_id), sqlc.arg(loan_type_enum), sqlc.arg(loan_status_enum),
    sqlc.arg(currency_code), sqlc.arg(digits_after_decimal), sqlc.narg(in_multiples_of),
    sqlc.arg(principal_amount), sqlc.arg(approved_principal), sqlc.narg(net_disbursal_amount),
    sqlc.arg(loan_term_frequency), sqlc.arg(loan_term_frequency_type),
    sqlc.arg(number_of_repayments), sqlc.arg(repayment_every), sqlc.arg(repayment_frequency_type),
    sqlc.narg(first_repayment_day_of_month), sqlc.narg(second_repayment_day_of_month), sqlc.narg(fixed_length),
    sqlc.arg(interest_rate_per_period), sqlc.arg(interest_rate_frequency_type), sqlc.arg(annual_interest_rate),
    sqlc.arg(amortization_type), sqlc.arg(interest_type), sqlc.arg(interest_calculation_period_type),
    sqlc.arg(allow_partial_period_interest_calculation), sqlc.narg(in_arrears_tolerance),
    sqlc.arg(transaction_processing_strategy_code), sqlc.narg(transaction_processing_strategy_name),
    sqlc.arg(grace_on_principal_payment), sqlc.arg(recurring_moratorium_on_principal_periods),
    sqlc.arg(grace_on_interest_payment), sqlc.arg(grace_on_interest_charged), sqlc.arg(grace_on_arrears_ageing),
    sqlc.arg(days_in_month_type), sqlc.arg(days_in_year_type),
    sqlc.arg(expected_disbursement_date), sqlc.arg(submitted_on_date), sqlc.narg(submitted_by_userid),
    sqlc.narg(loan_officer_id), sqlc.narg(loan_purpose_id), sqlc.narg(fund_id), sqlc.narg(created_by), sqlc.narg(last_modified_by)
) RETURNING id;

-- name: UpdateLoanApplication :one
UPDATE m_loan
SET account_no = sqlc.arg(account_no),
    external_id = sqlc.narg(external_id),
    client_id = sqlc.narg(client_id),
    group_id = sqlc.narg(group_id),
    loan_type_enum = sqlc.arg(loan_type_enum),
    principal_amount = sqlc.arg(principal_amount),
    loan_term_frequency = sqlc.arg(loan_term_frequency),
    loan_term_frequency_type = sqlc.arg(loan_term_frequency_type),
    number_of_repayments = sqlc.arg(number_of_repayments),
    repayment_every = sqlc.arg(repayment_every),
    repayment_frequency_type = sqlc.arg(repayment_frequency_type),
    first_repayment_day_of_month = sqlc.narg(first_repayment_day_of_month),
    second_repayment_day_of_month = sqlc.narg(second_repayment_day_of_month),
    fixed_length = sqlc.narg(fixed_length),
    interest_rate_per_period = sqlc.arg(interest_rate_per_period),
    interest_rate_frequency_type = sqlc.arg(interest_rate_frequency_type),
    annual_interest_rate = sqlc.arg(annual_interest_rate),
    amortization_type = sqlc.arg(amortization_type),
    interest_type = sqlc.arg(interest_type),
    interest_calculation_period_type = sqlc.arg(interest_calculation_period_type),
    allow_partial_period_interest_calculation = sqlc.arg(allow_partial_period_interest_calculation),
    in_arrears_tolerance = sqlc.narg(in_arrears_tolerance),
    transaction_processing_strategy_code = sqlc.arg(transaction_processing_strategy_code),
    transaction_processing_strategy_name = sqlc.narg(transaction_processing_strategy_name),
    grace_on_principal_payment = sqlc.arg(grace_on_principal_payment),
    recurring_moratorium_on_principal_periods = sqlc.arg(recurring_moratorium_on_principal_periods),
    grace_on_interest_payment = sqlc.arg(grace_on_interest_payment),
    grace_on_interest_charged = sqlc.arg(grace_on_interest_charged),
    grace_on_arrears_ageing = sqlc.arg(grace_on_arrears_ageing),
    expected_disbursement_date = sqlc.arg(expected_disbursement_date),
    submitted_on_date = sqlc.arg(submitted_on_date),
    loan_officer_id = sqlc.narg(loan_officer_id),
    loan_purpose_id = sqlc.narg(loan_purpose_id),
    fund_id = sqlc.narg(fund_id),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 100
RETURNING id;

-- name: ApproveLoan :one
UPDATE m_loan
SET loan_status_enum = 200,
    approved_principal = sqlc.arg(approved_principal),
    approved_on_date = sqlc.arg(approved_on_date),
    expected_disbursement_date = sqlc.arg(expected_disbursement_date),
    approved_by = sqlc.narg(approved_by),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 100
RETURNING id;

-- name: UndoLoanApproval :one
UPDATE m_loan
SET loan_status_enum = 100,
    approved_principal = 0,
    approved_on_date = NULL,
    approved_by = NULL,
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 200
RETURNING id;

-- name: RejectLoan :one
UPDATE m_loan
SET loan_status_enum = 500,
    rejected_on_date = sqlc.arg(rejected_on_date),
    rejected_by = sqlc.narg(rejected_by),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 100
RETURNING id;

-- name: WithdrawLoan :one
UPDATE m_loan
SET loan_status_enum = 400,
    withdrawn_on_date = sqlc.arg(withdrawn_on_date),
    withdrawn_by = sqlc.narg(withdrawn_by),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 100
RETURNING id;

-- name: DisburseLoan :one
UPDATE m_loan
SET loan_status_enum = 300,
    net_disbursal_amount = sqlc.arg(disbursed_amount),
    disbursement_date = sqlc.arg(disbursement_date),
    disbursed_by = sqlc.narg(disbursed_by),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 200
RETURNING id;

-- name: UndoLoanDisbursal :one
UPDATE m_loan
SET loan_status_enum = 200,
    disbursement_date = NULL,
    disbursed_by = NULL,
    net_disbursal_amount = NULL,
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id) AND loan_status_enum = 300
RETURNING id;

-- name: CloseLoan :one
UPDATE m_loan
SET loan_status_enum = sqlc.arg(loan_status_enum),
    closed_on_date = sqlc.arg(closed_on_date),
    closed_by = sqlc.narg(closed_by),
    total_overpaid = sqlc.arg(total_overpaid),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id)
RETURNING id;

-- name: GetLoanByID :one
SELECT * FROM m_loan WHERE id = $1;

-- name: GetLoanByExternalID :one
SELECT * FROM m_loan WHERE external_id = $1;

-- name: ListLoans :many
SELECT * FROM m_loan ORDER BY id ASC;

-- name: ListLoansByStatus :many
SELECT * FROM m_loan WHERE loan_status_enum = $1 ORDER BY id ASC;

-- name: DeleteLoan :exec
DELETE FROM m_loan WHERE id = $1 AND loan_status_enum = 100;

-- name: CreateScheduleInstallment :one
INSERT INTO m_loan_repayment_schedule (
    loan_id, installment, from_date, due_date, days_in_period,
    principal_amount, interest_amount, fee_charges_amount, penalty_charges_amount
) VALUES (
    sqlc.arg(loan_id), sqlc.arg(installment), sqlc.arg(from_date), sqlc.arg(due_date), sqlc.arg(days_in_period),
    sqlc.arg(principal_amount), sqlc.arg(interest_amount), 0, 0
) RETURNING id;

-- name: ListScheduleInstallments :many
SELECT * FROM m_loan_repayment_schedule WHERE loan_id = $1 ORDER BY installment ASC;

-- name: UpdateScheduleInstallment :exec
UPDATE m_loan_repayment_schedule
SET principal_completed_derived = sqlc.arg(principal_completed_derived),
    interest_completed_derived = sqlc.arg(interest_completed_derived),
    obligations_met_on_date = sqlc.narg(obligations_met_on_date)
WHERE id = sqlc.arg(id);

-- name: DeleteScheduleInstallments :exec
DELETE FROM m_loan_repayment_schedule WHERE loan_id = $1;

-- name: CreateLoanTransaction :one
INSERT INTO m_loan_transaction (
    loan_id, office_id, external_id, transaction_type_enum, transaction_date, submitted_on_date,
    currency_code, amount, principal_portion_derived, interest_portion_derived,
    fee_charges_portion_derived, penalty_charges_portion_derived, overpayment_portion_derived,
    outstanding_loan_balance_derived, net_disbursal_amount, payment_type_id,
    account_number, check_number, receipt_number, bank_number, routing_code, note, created_by
) VALUES (
    sqlc.arg(loan_id), sqlc.arg(office_id), sqlc.narg(external_id), sqlc.arg(transaction_type_enum),
    sqlc.arg(transaction_date), sqlc.arg(submitted_on_date), sqlc.arg(currency_code), sqlc.arg(amount),
    sqlc.arg(principal_portion_derived), sqlc.arg(interest_portion_derived),
    sqlc.arg(fee_charges_portion_derived), sqlc.arg(penalty_charges_portion_derived), sqlc.arg(overpayment_portion_derived),
    sqlc.arg(outstanding_loan_balance_derived), sqlc.narg(net_disbursal_amount), sqlc.narg(payment_type_id),
    sqlc.narg(account_number), sqlc.narg(check_number), sqlc.narg(receipt_number), sqlc.narg(bank_number),
    sqlc.narg(routing_code), sqlc.narg(note), sqlc.narg(created_by)
) RETURNING id;

-- name: ListLoanTransactions :many
SELECT * FROM m_loan_transaction WHERE loan_id = $1 ORDER BY id ASC;

-- name: GetLoanTransactionByID :one
SELECT * FROM m_loan_transaction WHERE loan_id = $1 AND id = $2;

-- name: DeleteLoanTransactions :exec
DELETE FROM m_loan_transaction WHERE loan_id = $1;

-- name: CountNonDisbursementTransactions :one
SELECT count(*) FROM m_loan_transaction WHERE loan_id = $1 AND transaction_type_enum <> 1;
