-- name: CreateFinancialActivityAccount :one
INSERT INTO acc_gl_financial_activity_account (gl_account_id, financial_activity_type)
VALUES ($1, $2)
RETURNING id;

-- name: UpdateFinancialActivityAccount :one
UPDATE acc_gl_financial_activity_account
SET gl_account_id = $2, financial_activity_type = $3
WHERE id = $1
RETURNING id;

-- name: DeleteFinancialActivityAccount :exec
DELETE FROM acc_gl_financial_activity_account
WHERE id = $1;

-- name: GetFinancialActivityAccountByID :one
SELECT f.id, f.financial_activity_type, a.id AS gl_account_id, a.name AS gl_account_name, a.gl_code AS gl_account_code
FROM acc_gl_financial_activity_account f
JOIN acc_gl_account a ON a.id = f.gl_account_id
WHERE f.id = $1;

-- name: ListFinancialActivityAccounts :many
SELECT f.id, f.financial_activity_type, a.id AS gl_account_id, a.name AS gl_account_name, a.gl_code AS gl_account_code
FROM acc_gl_financial_activity_account f
JOIN acc_gl_account a ON a.id = f.gl_account_id
ORDER BY f.id ASC;
