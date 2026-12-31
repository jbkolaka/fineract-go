-- Product-to-account mappings (acc_product_mapping already exists in 001_init.sql)
-- name: ListProductMappings :many
SELECT m.id, m.gl_account_id, a.gl_code, a.name AS gl_account_name,
       m.product_id, m.product_type, m.payment_type, m.charge_id,
       m.financial_account_type, m.classification_id, m.charge_off_reason_id
FROM acc_product_mapping m
LEFT JOIN acc_gl_account a ON a.id = m.gl_account_id
WHERE (sqlc.narg('product_id')::bigint IS NULL OR m.product_id = sqlc.narg('product_id'))
  AND (sqlc.narg('product_type')::smallint IS NULL OR m.product_type = sqlc.narg('product_type'))
ORDER BY m.id;

-- name: CreateProductMapping :one
INSERT INTO acc_product_mapping (
    gl_account_id, product_id, product_type, payment_type, charge_id,
    financial_account_type, classification_id, charge_off_reason_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: DeleteProductMapping :execrows
DELETE FROM acc_product_mapping WHERE id = $1;

-- Trial balance aggregate per GL account (unreversed entries only)
-- name: GetTrialBalanceRows :many
SELECT a.id AS gl_account_id,
       a.gl_code,
       a.name AS gl_account_name,
       a.classification_enum,
       j.currency_code,
       COALESCE(SUM(CASE WHEN j.type_enum = 2 THEN j.amount ELSE 0 END), 0)::text AS total_debits,
       COALESCE(SUM(CASE WHEN j.type_enum = 1 THEN j.amount ELSE 0 END), 0)::text AS total_credits
FROM acc_gl_account a
JOIN acc_gl_journal_entry j ON j.account_id = a.id
WHERE j.reversed = FALSE
  AND (sqlc.narg('office_id')::bigint IS NULL OR j.office_id = sqlc.narg('office_id'))
  AND (sqlc.narg('from_date')::date IS NULL OR j.entry_date >= sqlc.narg('from_date'))
  AND (sqlc.narg('to_date')::date IS NULL OR j.entry_date <= sqlc.narg('to_date'))
GROUP BY a.id, a.gl_code, a.name, a.classification_enum, j.currency_code
ORDER BY a.gl_code, j.currency_code;

-- Provisioning entries
-- name: ListProvisioningEntries :many
SELECT id, journal_entry_created, provisioning_date, createdby_id, created_date
FROM m_provisioning_entry
ORDER BY provisioning_date DESC, id DESC;

-- name: CreateProvisioningEntry :one
INSERT INTO m_provisioning_entry (journal_entry_created, provisioning_date, createdby_id)
VALUES ($1, $2, $3)
RETURNING id;

-- name: GetProvisioningEntryByID :one
SELECT id, journal_entry_created, provisioning_date, createdby_id, created_date
FROM m_provisioning_entry
WHERE id = $1;
