-- name: CreateLoanProduct :one
INSERT INTO m_product_loan (
    name, short_name, description, external_id, fund_id,
    include_in_borrower_cycle, use_borrower_cycle, start_date, close_date,
    currency_code, digits_after_decimal, in_multiples_of,
    principal_amount, min_principal_amount, max_principal_amount,
    number_of_repayments, min_number_of_repayments, max_number_of_repayments,
    repay_every, repayment_period_frequency_enum, first_repayment_day_of_month, second_repayment_day_of_month, fixed_length,
    nominal_interest_rate_per_period, min_nominal_interest_rate_per_period, max_nominal_interest_rate_per_period,
    interest_period_frequency_enum, annual_nominal_interest_rate,
    amortization_method_enum, interest_method_enum, interest_calculated_in_period_enum,
    allow_partial_period_interest_calculation, arrearstolerance_amount,
    loan_transaction_strategy_code, loan_transaction_strategy_name,
    grace_on_principal_periods, recurring_moratorium_principal_periods,
    grace_on_interest_periods, grace_interest_free_periods, grace_on_arrears_ageing,
    overdue_days_for_npa, days_in_month_enum, days_in_year_enum,
    interest_recalculation_enabled, minimum_days_between_disbursal_and_first_repayment,
    can_define_fixed_emi_amount, installment_amount_in_multiples_of,
    repayment_start_date_type, accounting_type, can_use_for_topup,
    fixed_principal_percentage_per_installment, principal_threshold_for_last_installment,
    multi_disburse_loan, max_tranche_count, outstanding_loan_balance, allow_full_term_for_tranche,
    disallow_expected_disbursements, allow_approved_disbursed_amounts_over_applied,
    over_applied_calculation_type, over_applied_number,
    hold_guarantee_funds, mandatory_guarantee, minimum_guarantee_from_own_funds, minimum_guarantee_from_guarantor,
    account_moves_out_of_npa_only_on_arrears_completion,
    allow_variable_installments, minimum_gap, maximum_gap,
    enable_down_payment, disbursed_amount_percentage_for_down_payment, enable_auto_repayment_for_down_payment,
    enable_accrual_activity_posting, is_equal_amortization,
    due_days_for_repayment_event, overdue_days_for_repayment_event, enable_installment_level_delinquency,
    allow_attribute_overrides, created_by, last_modified_by
) VALUES (
    sqlc.arg(name), sqlc.arg(short_name), sqlc.narg(description), sqlc.narg(external_id), sqlc.narg(fund_id),
    sqlc.arg(include_in_borrower_cycle), sqlc.arg(use_borrower_cycle), sqlc.narg(start_date), sqlc.narg(close_date),
    sqlc.arg(currency_code), sqlc.arg(digits_after_decimal), sqlc.narg(in_multiples_of),
    sqlc.arg(principal_amount), sqlc.narg(min_principal_amount), sqlc.narg(max_principal_amount),
    sqlc.arg(number_of_repayments), sqlc.narg(min_number_of_repayments), sqlc.narg(max_number_of_repayments),
    sqlc.arg(repay_every), sqlc.arg(repayment_period_frequency_enum), sqlc.narg(first_repayment_day_of_month), sqlc.narg(second_repayment_day_of_month), sqlc.narg(fixed_length),
    sqlc.arg(nominal_interest_rate_per_period), sqlc.narg(min_nominal_interest_rate_per_period), sqlc.narg(max_nominal_interest_rate_per_period),
    sqlc.arg(interest_period_frequency_enum), sqlc.arg(annual_nominal_interest_rate),
    sqlc.arg(amortization_method_enum), sqlc.arg(interest_method_enum), sqlc.arg(interest_calculated_in_period_enum),
    sqlc.arg(allow_partial_period_interest_calculation), sqlc.narg(arrearstolerance_amount),
    sqlc.arg(loan_transaction_strategy_code), sqlc.narg(loan_transaction_strategy_name),
    sqlc.arg(grace_on_principal_periods), sqlc.arg(recurring_moratorium_principal_periods),
    sqlc.arg(grace_on_interest_periods), sqlc.arg(grace_interest_free_periods), sqlc.arg(grace_on_arrears_ageing),
    sqlc.narg(overdue_days_for_npa), sqlc.arg(days_in_month_enum), sqlc.arg(days_in_year_enum),
    sqlc.arg(interest_recalculation_enabled), sqlc.narg(minimum_days_between_disbursal_and_first_repayment),
    sqlc.arg(can_define_fixed_emi_amount), sqlc.narg(installment_amount_in_multiples_of),
    sqlc.arg(repayment_start_date_type), sqlc.arg(accounting_type), sqlc.arg(can_use_for_topup),
    sqlc.narg(fixed_principal_percentage_per_installment), sqlc.arg(principal_threshold_for_last_installment),
    sqlc.arg(multi_disburse_loan), sqlc.narg(max_tranche_count), sqlc.narg(outstanding_loan_balance), sqlc.arg(allow_full_term_for_tranche),
    sqlc.arg(disallow_expected_disbursements), sqlc.arg(allow_approved_disbursed_amounts_over_applied),
    sqlc.narg(over_applied_calculation_type), sqlc.narg(over_applied_number),
    sqlc.arg(hold_guarantee_funds), sqlc.narg(mandatory_guarantee), sqlc.narg(minimum_guarantee_from_own_funds), sqlc.narg(minimum_guarantee_from_guarantor),
    sqlc.arg(account_moves_out_of_npa_only_on_arrears_completion),
    sqlc.arg(allow_variable_installments), sqlc.narg(minimum_gap), sqlc.narg(maximum_gap),
    sqlc.arg(enable_down_payment), sqlc.narg(disbursed_amount_percentage_for_down_payment), sqlc.arg(enable_auto_repayment_for_down_payment),
    sqlc.arg(enable_accrual_activity_posting), sqlc.arg(is_equal_amortization),
    sqlc.narg(due_days_for_repayment_event), sqlc.narg(overdue_days_for_repayment_event), sqlc.arg(enable_installment_level_delinquency),
    sqlc.arg(allow_attribute_overrides), sqlc.narg(created_by), sqlc.narg(last_modified_by)
)
RETURNING id;

-- name: UpdateLoanProduct :one
UPDATE m_product_loan
SET name = sqlc.arg(name),
    short_name = sqlc.arg(short_name),
    description = sqlc.narg(description),
    external_id = sqlc.narg(external_id),
    fund_id = sqlc.narg(fund_id),
    include_in_borrower_cycle = sqlc.arg(include_in_borrower_cycle),
    use_borrower_cycle = sqlc.arg(use_borrower_cycle),
    start_date = sqlc.narg(start_date),
    close_date = sqlc.narg(close_date),
    currency_code = sqlc.arg(currency_code),
    digits_after_decimal = sqlc.arg(digits_after_decimal),
    in_multiples_of = sqlc.narg(in_multiples_of),
    principal_amount = sqlc.arg(principal_amount),
    min_principal_amount = sqlc.narg(min_principal_amount),
    max_principal_amount = sqlc.narg(max_principal_amount),
    number_of_repayments = sqlc.arg(number_of_repayments),
    min_number_of_repayments = sqlc.narg(min_number_of_repayments),
    max_number_of_repayments = sqlc.narg(max_number_of_repayments),
    repay_every = sqlc.arg(repay_every),
    repayment_period_frequency_enum = sqlc.arg(repayment_period_frequency_enum),
    first_repayment_day_of_month = sqlc.narg(first_repayment_day_of_month),
    second_repayment_day_of_month = sqlc.narg(second_repayment_day_of_month),
    fixed_length = sqlc.narg(fixed_length),
    nominal_interest_rate_per_period = sqlc.arg(nominal_interest_rate_per_period),
    min_nominal_interest_rate_per_period = sqlc.narg(min_nominal_interest_rate_per_period),
    max_nominal_interest_rate_per_period = sqlc.narg(max_nominal_interest_rate_per_period),
    interest_period_frequency_enum = sqlc.arg(interest_period_frequency_enum),
    annual_nominal_interest_rate = sqlc.arg(annual_nominal_interest_rate),
    amortization_method_enum = sqlc.arg(amortization_method_enum),
    interest_method_enum = sqlc.arg(interest_method_enum),
    interest_calculated_in_period_enum = sqlc.arg(interest_calculated_in_period_enum),
    allow_partial_period_interest_calculation = sqlc.arg(allow_partial_period_interest_calculation),
    arrearstolerance_amount = sqlc.narg(arrearstolerance_amount),
    loan_transaction_strategy_code = sqlc.arg(loan_transaction_strategy_code),
    loan_transaction_strategy_name = sqlc.narg(loan_transaction_strategy_name),
    grace_on_principal_periods = sqlc.arg(grace_on_principal_periods),
    recurring_moratorium_principal_periods = sqlc.arg(recurring_moratorium_principal_periods),
    grace_on_interest_periods = sqlc.arg(grace_on_interest_periods),
    grace_interest_free_periods = sqlc.arg(grace_interest_free_periods),
    grace_on_arrears_ageing = sqlc.arg(grace_on_arrears_ageing),
    overdue_days_for_npa = sqlc.narg(overdue_days_for_npa),
    days_in_month_enum = sqlc.arg(days_in_month_enum),
    days_in_year_enum = sqlc.arg(days_in_year_enum),
    interest_recalculation_enabled = sqlc.arg(interest_recalculation_enabled),
    minimum_days_between_disbursal_and_first_repayment = sqlc.narg(minimum_days_between_disbursal_and_first_repayment),
    can_define_fixed_emi_amount = sqlc.arg(can_define_fixed_emi_amount),
    installment_amount_in_multiples_of = sqlc.narg(installment_amount_in_multiples_of),
    repayment_start_date_type = sqlc.arg(repayment_start_date_type),
    accounting_type = sqlc.arg(accounting_type),
    can_use_for_topup = sqlc.arg(can_use_for_topup),
    fixed_principal_percentage_per_installment = sqlc.narg(fixed_principal_percentage_per_installment),
    principal_threshold_for_last_installment = sqlc.arg(principal_threshold_for_last_installment),
    multi_disburse_loan = sqlc.arg(multi_disburse_loan),
    max_tranche_count = sqlc.narg(max_tranche_count),
    outstanding_loan_balance = sqlc.narg(outstanding_loan_balance),
    allow_full_term_for_tranche = sqlc.arg(allow_full_term_for_tranche),
    disallow_expected_disbursements = sqlc.arg(disallow_expected_disbursements),
    allow_approved_disbursed_amounts_over_applied = sqlc.arg(allow_approved_disbursed_amounts_over_applied),
    over_applied_calculation_type = sqlc.narg(over_applied_calculation_type),
    over_applied_number = sqlc.narg(over_applied_number),
    hold_guarantee_funds = sqlc.arg(hold_guarantee_funds),
    mandatory_guarantee = sqlc.narg(mandatory_guarantee),
    minimum_guarantee_from_own_funds = sqlc.narg(minimum_guarantee_from_own_funds),
    minimum_guarantee_from_guarantor = sqlc.narg(minimum_guarantee_from_guarantor),
    account_moves_out_of_npa_only_on_arrears_completion = sqlc.arg(account_moves_out_of_npa_only_on_arrears_completion),
    allow_variable_installments = sqlc.arg(allow_variable_installments),
    minimum_gap = sqlc.narg(minimum_gap),
    maximum_gap = sqlc.narg(maximum_gap),
    enable_down_payment = sqlc.arg(enable_down_payment),
    disbursed_amount_percentage_for_down_payment = sqlc.narg(disbursed_amount_percentage_for_down_payment),
    enable_auto_repayment_for_down_payment = sqlc.arg(enable_auto_repayment_for_down_payment),
    enable_accrual_activity_posting = sqlc.arg(enable_accrual_activity_posting),
    is_equal_amortization = sqlc.arg(is_equal_amortization),
    due_days_for_repayment_event = sqlc.narg(due_days_for_repayment_event),
    overdue_days_for_repayment_event = sqlc.narg(overdue_days_for_repayment_event),
    enable_installment_level_delinquency = sqlc.arg(enable_installment_level_delinquency),
    allow_attribute_overrides = sqlc.arg(allow_attribute_overrides),
    last_modified_by = sqlc.narg(last_modified_by),
    last_modified_on_utc = now()
WHERE id = sqlc.arg(id)
RETURNING id;

-- name: GetLoanProductByID :one
SELECT * FROM m_product_loan WHERE id = $1;

-- name: GetLoanProductByExternalID :one
SELECT * FROM m_product_loan WHERE external_id = $1;

-- name: ListLoanProducts :many
SELECT * FROM m_product_loan ORDER BY id ASC;

-- name: ListCurrencies :many
SELECT * FROM m_currency ORDER BY code ASC;

-- name: GetCurrencyByCode :one
SELECT * FROM m_currency WHERE code = $1;

-- name: ListFunds :many
SELECT * FROM m_fund ORDER BY id ASC;

-- name: GetFundByID :one
SELECT * FROM m_fund WHERE id = $1;

-- name: CountLoanProductsByName :one
SELECT count(*) FROM m_product_loan WHERE name = $1 AND id <> sqlc.arg(exclude_id);

-- name: CountLoanProductsByShortName :one
SELECT count(*) FROM m_product_loan WHERE short_name = $1 AND id <> sqlc.arg(exclude_id);

-- name: CountLoanProductsByExternalID :one
SELECT count(*) FROM m_product_loan WHERE external_id = $1 AND id <> sqlc.arg(exclude_id);
