-- name: ListClientIdentifiers :many
SELECT i.id, i.client_id, i.document_type_id, cv.code_value AS document_type_name,
       i.document_key, i.description, i.status, i.created_at, i.updated_at
FROM m_client_identifier i
JOIN m_code_value cv ON cv.id = i.document_type_id
WHERE i.client_id = $1
ORDER BY i.id;

-- name: GetClientIdentifierByID :one
SELECT i.id, i.client_id, i.document_type_id, cv.code_value AS document_type_name,
       i.document_key, i.description, i.status, i.created_at, i.updated_at
FROM m_client_identifier i
JOIN m_code_value cv ON cv.id = i.document_type_id
WHERE i.id = $1 AND i.client_id = $2;

-- name: CreateClientIdentifier :one
INSERT INTO m_client_identifier (client_id, document_type_id, document_key, description, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateClientIdentifier :exec
UPDATE m_client_identifier
SET document_type_id = $3, document_key = $4, description = $5, status = $6, updated_at = now()
WHERE id = $1 AND client_id = $2;

-- name: DeleteClientIdentifier :execrows
DELETE FROM m_client_identifier WHERE id = $1 AND client_id = $2;

-- name: ListNotesByClient :many
SELECT id, client_id, group_id, office_id, note_type_enum, note, created_by_id, created_at, updated_at
FROM m_note WHERE client_id = $1 ORDER BY id DESC;

-- name: ListNotesByGroup :many
SELECT id, client_id, group_id, office_id, note_type_enum, note, created_by_id, created_at, updated_at
FROM m_note WHERE group_id = $1 ORDER BY id DESC;

-- name: CreateNote :one
INSERT INTO m_note (client_id, group_id, office_id, note_type_enum, note, created_by_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdateNote :execrows
UPDATE m_note SET note = $2, updated_at = now() WHERE id = $1;

-- name: DeleteNote :execrows
DELETE FROM m_note WHERE id = $1;

-- name: GetWorkingDays :one
SELECT id, recurrence, repayment_rescheduling_enum, extend_term_daily_repayments, extend_term_holiday_repayment
FROM m_working_days
WHERE id = 1;

-- name: UpdateWorkingDays :exec
UPDATE m_working_days
SET recurrence = $1,
    repayment_rescheduling_enum = $2,
    extend_term_daily_repayments = $3,
    extend_term_holiday_repayment = $4
WHERE id = 1;
