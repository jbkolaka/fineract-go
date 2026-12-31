-- name: CreateAccountingRule :one
INSERT INTO acc_accounting_rule (
    name, office_id, debit_account_id, allow_multiple_debits,
    credit_account_id, allow_multiple_credits, description, system_defined
) VALUES ($1, $2, $3, $4, $5, $6, $7, FALSE)
RETURNING id;

-- name: UpdateAccountingRule :one
UPDATE acc_accounting_rule
SET name = $2,
    office_id = $3,
    debit_account_id = $4,
    allow_multiple_debits = $5,
    credit_account_id = $6,
    allow_multiple_credits = $7,
    description = $8
WHERE id = $1
RETURNING id;

-- name: DeleteAccountingRule :exec
DELETE FROM acc_accounting_rule
WHERE id = $1;

-- name: GetAccountingRuleByID :one
SELECT r.id, r.name, r.office_id, o.name AS office_name, r.description, r.system_defined,
       r.allow_multiple_debits, r.allow_multiple_credits,
       r.debit_account_id, da.name AS debit_account_name, da.gl_code AS debit_account_code,
       r.credit_account_id, ca.name AS credit_account_name, ca.gl_code AS credit_account_code
FROM acc_accounting_rule r
LEFT JOIN m_office o ON o.id = r.office_id
LEFT JOIN acc_gl_account da ON da.id = r.debit_account_id
LEFT JOIN acc_gl_account ca ON ca.id = r.credit_account_id
WHERE r.id = $1;

-- name: ListAccountingRules :many
SELECT r.id, r.name, r.office_id, o.name AS office_name, r.description, r.system_defined,
       r.allow_multiple_debits, r.allow_multiple_credits,
       r.debit_account_id, da.name AS debit_account_name, da.gl_code AS debit_account_code,
       r.credit_account_id, ca.name AS credit_account_name, ca.gl_code AS credit_account_code
FROM acc_accounting_rule r
LEFT JOIN m_office o ON o.id = r.office_id
LEFT JOIN acc_gl_account da ON da.id = r.debit_account_id
LEFT JOIN acc_gl_account ca ON ca.id = r.credit_account_id
WHERE r.system_defined = FALSE
  AND (sqlc.narg('hierarchy_pattern')::text IS NULL OR o.hierarchy LIKE sqlc.narg('hierarchy_pattern')::text)
ORDER BY r.id ASC;

-- name: ListAccountingRuleTags :many
SELECT rt.id, rt.tag_id, rt.acc_type_enum, cv.code_value
FROM acc_rule_tags rt
JOIN m_code_value cv ON cv.id = rt.tag_id
WHERE rt.acc_rule_id = $1 AND rt.acc_type_enum = $2
ORDER BY rt.id ASC;

-- name: CreateAccountingRuleTag :one
INSERT INTO acc_rule_tags (acc_rule_id, tag_id, acc_type_enum)
VALUES ($1, $2, $3)
RETURNING id;

-- name: DeleteAccountingRuleTag :exec
DELETE FROM acc_rule_tags
WHERE id = $1;
