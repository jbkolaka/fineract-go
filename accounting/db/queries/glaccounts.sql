-- name: CreateGLAccount :one
INSERT INTO acc_gl_account (
    name, parent_id, hierarchy, gl_code, disabled, manual_journal_entries_allowed,
    account_usage, classification_enum, tag_id, description
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: UpdateGLAccount :one
UPDATE acc_gl_account
SET name = $2,
    parent_id = $3,
    hierarchy = $4,
    gl_code = $5,
    disabled = $6,
    manual_journal_entries_allowed = $7,
    account_usage = $8,
    classification_enum = $9,
    tag_id = $10,
    description = $11
WHERE id = $1
RETURNING id;

-- name: UpdateGLAccountHierarchy :exec
UPDATE acc_gl_account
SET hierarchy = $2
WHERE id = $1;

-- name: GetGLAccountByID :one
SELECT a.id, a.name, a.parent_id, a.gl_code, a.disabled, a.manual_journal_entries_allowed,
       a.account_usage, a.classification_enum, a.description, a.hierarchy, a.tag_id,
       cv.code_value AS tag_name,
       CASE WHEN sqlc.narg('fetch_running_balance')::boolean THEN
           COALESCE((SELECT j.organization_running_balance
                     FROM acc_gl_journal_entry j
                     WHERE j.account_id = a.id AND j.is_running_balance_calculated
                     ORDER BY j.entry_date DESC, j.id DESC LIMIT 1), 0)::bigint
       ELSE NULL END AS organization_running_balance
FROM acc_gl_account a
LEFT JOIN m_code_value cv ON cv.id = a.tag_id
WHERE a.id = $1;

-- name: ListGLAccounts :many
SELECT a.id, a.name, a.parent_id, a.gl_code, a.disabled, a.manual_journal_entries_allowed,
       a.account_usage, a.classification_enum, a.description, a.hierarchy, a.tag_id,
       cv.code_value AS tag_name,
       CASE WHEN sqlc.narg('fetch_running_balance')::boolean THEN
           COALESCE((SELECT j.organization_running_balance
                     FROM acc_gl_journal_entry j
                     WHERE j.account_id = a.id AND j.is_running_balance_calculated
                     ORDER BY j.entry_date DESC, j.id DESC LIMIT 1), 0)::bigint
       ELSE NULL END AS organization_running_balance
FROM acc_gl_account a
LEFT JOIN m_code_value cv ON cv.id = a.tag_id
WHERE (sqlc.narg('classification')::int IS NULL OR a.classification_enum = sqlc.narg('classification')::int)
  AND (sqlc.narg('usage')::int IS NULL OR a.account_usage = sqlc.narg('usage')::int)
  AND (sqlc.narg('manual_entries_allowed')::boolean IS NULL OR a.manual_journal_entries_allowed = sqlc.narg('manual_entries_allowed')::boolean)
  AND (sqlc.narg('disabled')::boolean IS NULL OR a.disabled = sqlc.narg('disabled')::boolean)
  AND (sqlc.narg('search_param')::text IS NULL
       OR a.name ILIKE '%' || sqlc.narg('search_param')::text || '%'
       OR a.gl_code ILIKE '%' || sqlc.narg('search_param')::text || '%')
ORDER BY a.gl_code ASC;

-- name: DeleteGLAccount :exec
DELETE FROM acc_gl_account
WHERE id = $1;

-- name: CountGLAccountChildren :one
SELECT count(*) FROM acc_gl_account WHERE parent_id = $1;

-- name: CountJournalEntriesForAccount :one
SELECT count(*) FROM acc_gl_journal_entry WHERE account_id = $1;

-- name: CountProductMappingsForAccount :one
SELECT count(*) FROM acc_product_mapping WHERE gl_account_id = $1;

-- name: ListAccountsByRuleAndType :many
SELECT a.id, a.name, a.gl_code
FROM acc_accounting_rule r
JOIN acc_rule_tags rt ON rt.acc_rule_id = r.id
JOIN acc_gl_account a ON a.tag_id = rt.tag_id
WHERE r.id = $1 AND rt.acc_type_enum = $2
ORDER BY a.gl_code ASC;
