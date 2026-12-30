-- name: CreateTransferDetails :one
INSERT INTO m_account_transfer_details (
    from_office_id, from_client_id, from_savings_account_id, from_loan_account_id,
    to_office_id, to_client_id, to_savings_account_id, to_loan_account_id, transfer_type
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: CreateTransferTransaction :one
INSERT INTO m_account_transfer_transaction (
    account_transfer_details_id, transaction_date, currency_code, amount,
    description, idempotency_key, status
) VALUES (
    $1, $2, $3, sqlc.arg('amount')::text::numeric, $4, $5, $6
) RETURNING id;

-- name: ListTransfers :many
SELECT t.id, t.account_transfer_details_id, t.transaction_date, t.currency_code,
       t.amount::text AS amount, t.description, t.is_reversed, t.status,
       d.from_office_id, d.from_client_id, d.from_savings_account_id, d.from_loan_account_id,
       d.to_office_id, d.to_client_id, d.to_savings_account_id, d.to_loan_account_id, d.transfer_type
FROM m_account_transfer_transaction t
JOIN m_account_transfer_details d ON d.id = t.account_transfer_details_id
ORDER BY t.id DESC
LIMIT $1 OFFSET $2;

-- name: GetTransferByID :one
SELECT t.id, t.account_transfer_details_id, t.transaction_date, t.currency_code,
       t.amount::text AS amount, t.description, t.is_reversed, t.idempotency_key, t.status,
       d.from_office_id, d.from_client_id, d.from_savings_account_id, d.from_loan_account_id,
       d.to_office_id, d.to_client_id, d.to_savings_account_id, d.to_loan_account_id, d.transfer_type
FROM m_account_transfer_transaction t
JOIN m_account_transfer_details d ON d.id = t.account_transfer_details_id
WHERE t.id = $1;

-- name: GetTransferByIdempotencyKey :one
SELECT t.id, t.account_transfer_details_id, t.transaction_date, t.currency_code,
       t.amount::text AS amount, t.description, t.is_reversed, t.idempotency_key, t.status,
       d.from_office_id, d.from_client_id, d.from_savings_account_id, d.from_loan_account_id,
       d.to_office_id, d.to_client_id, d.to_savings_account_id, d.to_loan_account_id, d.transfer_type
FROM m_account_transfer_transaction t
JOIN m_account_transfer_details d ON d.id = t.account_transfer_details_id
WHERE t.idempotency_key = $1;

-- name: UpdateTransferStatus :exec
UPDATE m_account_transfer_transaction
SET status = $2
WHERE id = $1;

-- name: MarkTransferReversed :exec
UPDATE m_account_transfer_transaction
SET is_reversed = TRUE, status = 'REVERSED'
WHERE id = $1;

-- name: ListStandingInstructions :many
SELECT id, name, account_transfer_details_id, priority, status, instruction_type,
       COALESCE(amount, 0)::text AS amount, valid_from, valid_till,
       recurrence_type, recurrence_frequency, recurrence_interval, last_run_date
FROM m_account_transfer_standing_instructions
ORDER BY id;

-- name: GetStandingInstructionByID :one
SELECT id, name, account_transfer_details_id, priority, status, instruction_type,
       COALESCE(amount, 0)::text AS amount, valid_from, valid_till,
       recurrence_type, recurrence_frequency, recurrence_interval, last_run_date
FROM m_account_transfer_standing_instructions
WHERE id = $1;

-- name: CreateStandingInstruction :one
INSERT INTO m_account_transfer_standing_instructions (
    name, account_transfer_details_id, priority, status, instruction_type,
    amount, valid_from, valid_till, recurrence_type, recurrence_frequency, recurrence_interval
) VALUES (
    $1, $2, $3, $4, $5,
    NULLIF(sqlc.arg('amount')::text, '')::numeric,
    $6, $7, $8, $9, $10
) RETURNING id;

-- name: UpdateStandingInstructionStatus :exec
UPDATE m_account_transfer_standing_instructions
SET status = $2
WHERE id = $1;

-- name: UpdateStandingInstructionLastRunDate :exec
UPDATE m_account_transfer_standing_instructions
SET last_run_date = $2
WHERE id = $1;

-- name: DeleteStandingInstruction :exec
DELETE FROM m_account_transfer_standing_instructions
WHERE id = $1;

-- name: RecordStandingInstructionHistory :one
INSERT INTO m_account_transfer_standing_instructions_history (
    standing_instruction_id, status, amount, error_log
) VALUES (
    $1, $2, NULLIF(sqlc.arg('amount')::text, '')::numeric, $3
) RETURNING id;

-- name: ListStandingInstructionHistory :many
SELECT id, standing_instruction_id, status, execution_time,
       COALESCE(amount, 0)::text AS amount, error_log
FROM m_account_transfer_standing_instructions_history
WHERE ($1::bigint = 0 OR standing_instruction_id = $1)
ORDER BY id DESC
LIMIT $2 OFFSET $3;

-- name: ListExternalAssetTransfers :many
SELECT t.id, t.external_id, t.owner_id, o.external_id AS owner_external_id,
       t.status, t.purchase_price_ratio, t.settlement_date, t.loan_id,
       t.effective_date_from, t.effective_date_to
FROM m_external_asset_owner_transfer t
JOIN m_external_asset_owner o ON o.id = t.owner_id
ORDER BY t.id DESC;

-- name: ListExternalAssetTransfersByLoanID :many
SELECT t.id, t.external_id, t.owner_id, o.external_id AS owner_external_id,
       t.status, t.purchase_price_ratio, t.settlement_date, t.loan_id,
       t.effective_date_from, t.effective_date_to
FROM m_external_asset_owner_transfer t
JOIN m_external_asset_owner o ON o.id = t.owner_id
WHERE t.loan_id = $1
ORDER BY t.id DESC;

-- name: GetExternalAssetTransferByExternalID :one
SELECT t.id, t.external_id, t.owner_id, o.external_id AS owner_external_id,
       t.status, t.purchase_price_ratio, t.settlement_date, t.loan_id,
       t.effective_date_from, t.effective_date_to
FROM m_external_asset_owner_transfer t
JOIN m_external_asset_owner o ON o.id = t.owner_id
WHERE t.external_id = $1;

-- name: UpsertExternalAssetOwner :one
INSERT INTO m_external_asset_owner (external_id) VALUES ($1)
ON CONFLICT (external_id) DO UPDATE SET external_id = EXCLUDED.external_id
RETURNING id;

-- name: CreateExternalAssetTransfer :one
INSERT INTO m_external_asset_owner_transfer (
    owner_id, external_id, status, purchase_price_ratio, settlement_date, loan_id, effective_date_from
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: GetExternalAssetTransferByID :one
SELECT id, owner_id, external_id, status, loan_id FROM m_external_asset_owner_transfer WHERE id = $1;

-- name: UpdateExternalAssetTransferStatus :exec
UPDATE m_external_asset_owner_transfer SET status = $2, updated_at = now() WHERE id = $1;

-- name: ListExternalAssetOwnerTransferDetails :many
SELECT * FROM m_external_asset_owner_transfer_details;

-- name: ListExternalAssetOwnerLoanAttributes :many
SELECT * FROM m_external_asset_owner_loan_attribute;

-- name: ListExternalAssetOwnerLoanAttributeSnapshot :many
SELECT * FROM m_external_asset_owner_loan_attribute_snapshot;

-- name: ListExternalAssetOwnerProductConfigurableAttributes :many
SELECT * FROM m_external_asset_owner_loan_product_configurable_attributes;

-- name: ListExternalAssetOwnerJournalEntryMappings :many
SELECT * FROM m_external_asset_owner_journal_entry_mapping;

-- name: ListExternalAssetOwnerTransferJournalEntryMappings :many
SELECT * FROM m_external_asset_owner_transfer_journal_entry_mapping;

-- name: ListExternalAssetOwnerTransferLoanMappings :many
SELECT * FROM m_external_asset_owner_transfer_loan_mapping;
