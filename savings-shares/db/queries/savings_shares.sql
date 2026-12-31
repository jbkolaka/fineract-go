-- Funds
-- name: ListFunds :many
SELECT id, name, external_id FROM m_fund ORDER BY id;

-- name: CreateFund :one
INSERT INTO m_fund (name, external_id) VALUES ($1, $2) RETURNING id;

-- Savings Products
-- name: ListSavingsProducts :many
SELECT id, name, short_name, description, currency_code, currency_digits,
       nominal_annual_interest_rate::text AS interest_rate,
       interest_compounding_period_enum, interest_posting_period_enum,
       interest_calculation_type_enum, interest_calculation_days_in_year_type_enum,
       allow_overdraft, overdraft_limit::text AS overdraft_limit, accounting_type
FROM m_savings_product ORDER BY id;

-- name: GetSavingsProductByID :one
SELECT id, name, short_name, description, currency_code, currency_digits,
       nominal_annual_interest_rate::text AS interest_rate,
       interest_compounding_period_enum, interest_posting_period_enum,
       interest_calculation_type_enum, interest_calculation_days_in_year_type_enum,
       allow_overdraft, overdraft_limit::text AS overdraft_limit, accounting_type
FROM m_savings_product WHERE id = $1;

-- name: CreateSavingsProduct :one
INSERT INTO m_savings_product (
    name, short_name, description, currency_code, currency_digits,
    nominal_annual_interest_rate, allow_overdraft, overdraft_limit, accounting_type
) VALUES (
    $1, $2, $3, $4, $5,
    sqlc.arg('interest_rate')::text::numeric, $6,
    sqlc.arg('overdraft_limit')::text::numeric, $7
) RETURNING id;

-- Savings Accounts
-- name: ListSavingsAccounts :many
SELECT id, account_no, external_id, client_id, group_id, product_id, office_id,
       status_enum, currency_code, currency_digits,
       nominal_annual_interest_rate::text AS interest_rate,
       allow_overdraft, overdraft_limit::text AS overdraft_limit,
       account_balance_derived::text AS balance,
       total_deposits_derived::text AS total_deposits,
       total_withdrawals_derived::text AS total_withdrawals,
       total_interest_posted_derived::text AS total_interest_posted,
       submittedon_date, approvedon_date, activatedon_date, closedon_date
FROM m_savings_account
ORDER BY id;

-- name: GetSavingsAccountByID :one
SELECT id, account_no, external_id, client_id, group_id, product_id, office_id,
       status_enum, currency_code, currency_digits,
       nominal_annual_interest_rate::text AS interest_rate,
       allow_overdraft, overdraft_limit::text AS overdraft_limit,
       account_balance_derived::text AS balance,
       total_deposits_derived::text AS total_deposits,
       total_withdrawals_derived::text AS total_withdrawals,
       total_interest_posted_derived::text AS total_interest_posted,
       submittedon_date, approvedon_date, activatedon_date, closedon_date
FROM m_savings_account
WHERE id = $1;

-- name: GetSavingsAccountForUpdate :one
SELECT id, account_no, office_id, status_enum, currency_code, currency_digits,
       allow_overdraft, overdraft_limit::text AS overdraft_limit,
       account_balance_derived::text AS balance,
       total_deposits_derived::text AS total_deposits,
       total_withdrawals_derived::text AS total_withdrawals
FROM m_savings_account
WHERE id = $1
FOR UPDATE;

-- name: CreateSavingsAccount :one
INSERT INTO m_savings_account (
    account_no, external_id, client_id, group_id, product_id, office_id,
    status_enum, currency_code, currency_digits, nominal_annual_interest_rate,
    allow_overdraft, overdraft_limit, submittedon_date
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, sqlc.arg('interest_rate')::text::numeric,
    $10, sqlc.arg('overdraft_limit')::text::numeric, $11
) RETURNING id;

-- name: UpdateSavingsAccountNo :exec
UPDATE m_savings_account SET account_no = $2 WHERE id = $1;

-- name: UpdateSavingsAccountStatus :exec
UPDATE m_savings_account
SET status_enum = $2,
    approvedon_date = COALESCE($3, approvedon_date),
    activatedon_date = COALESCE($4, activatedon_date),
    closedon_date = COALESCE($5, closedon_date)
WHERE id = $1;

-- name: UpdateSavingsBalances :exec
UPDATE m_savings_account
SET account_balance_derived = sqlc.arg('balance')::text::numeric,
    total_deposits_derived = sqlc.arg('total_deposits')::text::numeric,
    total_withdrawals_derived = sqlc.arg('total_withdrawals')::text::numeric
WHERE id = $1;

-- name: CreateSavingsTransaction :one
INSERT INTO m_savings_account_transaction (
    savings_account_id, office_id, transaction_type_enum, transaction_date,
    amount, running_balance_derived, external_id, note
) VALUES (
    $1, $2, $3, $4,
    sqlc.arg('amount')::text::numeric,
    sqlc.arg('running_balance')::text::numeric,
    $5, $6
) RETURNING id;

-- name: ListSavingsTransactions :many
SELECT id, savings_account_id, transaction_type_enum, transaction_date,
       amount::text AS amount, running_balance_derived::text AS running_balance,
       is_reversed, external_id, note
FROM m_savings_account_transaction
WHERE savings_account_id = $1
ORDER BY transaction_date, id;

-- Share Products & Accounts
-- name: ListShareProducts :many
SELECT id, name, short_name, description, currency_code, total_shares, issued_shares,
       unit_price::text AS unit_price, nominal_client_shares
FROM m_share_product ORDER BY id;

-- name: CreateShareProduct :one
INSERT INTO m_share_product (
    name, short_name, description, currency_code, currency_digits,
    total_shares, unit_price, nominal_client_shares
) VALUES (
    $1, $2, $3, $4, $5, $6,
    sqlc.arg('unit_price')::text::numeric, $7
) RETURNING id;

-- name: ListShareAccounts :many
SELECT id, account_no, external_id, client_id, product_id, office_id,
       status_enum, total_approved_shares, total_pending_shares,
       submitted_date, approved_date, activated_date
FROM m_share_account ORDER BY id;

-- name: CreateShareAccount :one
INSERT INTO m_share_account (
    account_no, external_id, client_id, product_id, office_id,
    status_enum, total_pending_shares, submitted_date
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: UpdateShareAccountNo :exec
UPDATE m_share_account SET account_no = $2 WHERE id = $1;
