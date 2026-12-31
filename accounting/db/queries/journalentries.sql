-- name: CreateJournalEntry :one
INSERT INTO acc_gl_journal_entry (
    account_id, office_id, currency_code, transaction_id, reversed, manual_entry,
    entry_date, type_enum, amount, description, entity_type_enum, entity_id,
    created_by, last_modified_by, created_on_utc, last_modified_on_utc,
    is_running_balance_calculated, office_running_balance, organization_running_balance,
    ref_num, payment_details_id, loan_transaction_id, savings_transaction_id,
    client_transaction_id, share_transaction_id, submitted_on_date
) VALUES (
    $1, $2, $3, $4, FALSE, $5,
    $6, $7, sqlc.arg('amount')::text::numeric, $8, $9, $10,
    $11, $11, now(), now(),
    FALSE, 0, 0,
    $12, $13, $14, $15,
    $16, $17, $18
)
RETURNING id;

-- name: MarkJournalEntryReversed :exec
UPDATE acc_gl_journal_entry
SET reversed = TRUE,
    reversal_id = $2,
    last_modified_by = $3,
    last_modified_on_utc = now()
WHERE id = $1;

-- name: FindUnReversedManualJournalEntriesByTransactionID :many
SELECT j.id, j.account_id, j.office_id, j.currency_code, j.transaction_id, j.reversed,
       j.manual_entry, j.entry_date, j.type_enum, j.amount::double precision AS amount,
       j.description, j.entity_type_enum, j.entity_id, j.created_by,
       j.created_on_utc, j.last_modified_by, j.last_modified_on_utc,
       j.is_running_balance_calculated, j.office_running_balance::double precision AS office_running_balance,
       j.organization_running_balance::double precision AS organization_running_balance,
       j.ref_num, j.payment_details_id, j.loan_transaction_id, j.savings_transaction_id,
       j.client_transaction_id, j.share_transaction_id, j.submitted_on_date, j.transaction_date
FROM acc_gl_journal_entry j
WHERE j.transaction_id = $1 AND j.reversed = FALSE AND j.manual_entry = TRUE
ORDER BY j.id ASC;

-- name: GetJournalEntryByID :one
SELECT j.id, j.account_id, j.office_id, o.name AS office_name, a.name AS gl_account_name,
       a.gl_code AS gl_account_code, a.classification_enum AS classification,
       j.entry_date, j.type_enum, j.amount::double precision AS amount, j.transaction_id,
       j.manual_entry, j.entity_type_enum, j.entity_id, j.created_by,
       u.username AS created_by_user_name, j.submitted_on_date, j.created_on_utc,
       j.description AS comments, j.reversed, j.ref_num AS reference_number,
       j.currency_code, cur.name AS currency_name, cur.internationalized_name_code AS currency_name_code,
       cur.display_symbol AS currency_display_symbol, cur.decimal_places AS currency_digits,
       cur.currency_multiplesof AS in_multiples_of,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.is_running_balance_calculated ELSE NULL END AS running_balance_computed,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.office_running_balance::double precision ELSE NULL END AS office_running_balance,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.organization_running_balance::double precision ELSE NULL END AS organization_running_balance,
       pd.id AS payment_detail_id, pd.payment_type_id, pt.value AS payment_type_name,
       pd.account_number, pd.check_number, pd.routing_code, pd.receipt_number, pd.bank_number
FROM acc_gl_journal_entry j
LEFT JOIN acc_gl_account a ON a.id = j.account_id
LEFT JOIN m_office o ON o.id = j.office_id
LEFT JOIN m_appuser u ON u.id = j.created_by
JOIN m_currency cur ON cur.code = j.currency_code
LEFT JOIN m_payment_detail pd ON pd.id = j.payment_details_id
LEFT JOIN m_payment_type pt ON pt.id = pd.payment_type_id
WHERE j.id = $1
  AND (sqlc.narg('hierarchy')::text IS NULL OR o.hierarchy LIKE sqlc.narg('hierarchy')::text || '%');

-- name: ListJournalEntries :many
SELECT j.id, j.account_id, j.office_id, o.name AS office_name, a.name AS gl_account_name,
       a.gl_code AS gl_account_code, a.classification_enum AS classification,
       j.entry_date, j.type_enum, j.amount::double precision AS amount, j.transaction_id,
       j.manual_entry, j.entity_type_enum, j.entity_id, j.created_by,
       u.username AS created_by_user_name, j.submitted_on_date, j.created_on_utc,
       j.description AS comments, j.reversed, j.ref_num AS reference_number,
       j.currency_code, cur.name AS currency_name, cur.internationalized_name_code AS currency_name_code,
       cur.display_symbol AS currency_display_symbol, cur.decimal_places AS currency_digits,
       cur.currency_multiplesof AS in_multiples_of,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.is_running_balance_calculated ELSE NULL END AS running_balance_computed,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.office_running_balance::double precision ELSE NULL END AS office_running_balance,
       CASE WHEN sqlc.arg('running_balance')::boolean THEN j.organization_running_balance::double precision ELSE NULL END AS organization_running_balance,
       pd.id AS payment_detail_id, pd.payment_type_id, pt.value AS payment_type_name,
       pd.account_number, pd.check_number, pd.routing_code, pd.receipt_number, pd.bank_number,
       COUNT(*) OVER() AS total_count
FROM acc_gl_journal_entry j
LEFT JOIN acc_gl_account a ON a.id = j.account_id
LEFT JOIN m_office o ON o.id = j.office_id
LEFT JOIN m_appuser u ON u.id = j.created_by
JOIN m_currency cur ON cur.code = j.currency_code
LEFT JOIN m_payment_detail pd ON pd.id = j.payment_details_id
LEFT JOIN m_payment_type pt ON pt.id = pd.payment_type_id
WHERE (sqlc.narg('transaction_id')::text IS NULL OR j.transaction_id = sqlc.narg('transaction_id')::text)
  AND (sqlc.narg('entity_type')::int IS NULL OR sqlc.narg('entity_type')::int = 0 OR j.entity_type_enum = sqlc.narg('entity_type')::int)
  AND (sqlc.narg('office_id')::bigint IS NULL OR j.office_id = sqlc.narg('office_id')::bigint)
  AND (sqlc.narg('hierarchy')::text IS NULL OR o.hierarchy LIKE sqlc.narg('hierarchy')::text || '%')
  AND (sqlc.narg('gl_account_id')::bigint IS NULL OR j.account_id = sqlc.narg('gl_account_id')::bigint)
  AND (sqlc.narg('from_date')::date IS NULL OR j.entry_date >= sqlc.narg('from_date')::date)
  AND (sqlc.narg('to_date')::date IS NULL OR j.entry_date <= sqlc.narg('to_date')::date)
  AND (sqlc.narg('submitted_from_date')::date IS NULL OR j.submitted_on_date >= sqlc.narg('submitted_from_date')::date)
  AND (sqlc.narg('submitted_to_date')::date IS NULL OR j.submitted_on_date <= sqlc.narg('submitted_to_date')::date)
  AND (sqlc.narg('manual_entries_only')::boolean IS NULL OR sqlc.narg('manual_entries_only')::boolean = FALSE OR j.manual_entry = TRUE)
  AND (sqlc.narg('entry_source_manual')::boolean IS NULL OR j.manual_entry = sqlc.narg('entry_source_manual')::boolean)
ORDER BY j.entry_date, j.id
LIMIT sqlc.arg('limit')::int OFFSET sqlc.arg('offset')::int;
