-- name: CreateNotification :one
INSERT INTO notification_generator (object_type, object_identifier, action, actor, is_system_generated, notification_content)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: MapNotificationToUser :exec
INSERT INTO notification_mapper (notification_id, user_id, is_read)
VALUES ($1, $2, FALSE);

-- name: ListNotificationsForUser :many
SELECT m.id, g.id AS notification_id, g.object_type, g.object_identifier, g.action,
       g.notification_content, m.is_read, g.created_at
FROM notification_mapper m
JOIN notification_generator g ON g.id = m.notification_id
WHERE m.user_id = $1 AND ($2::boolean = FALSE OR m.is_read = FALSE)
ORDER BY g.id DESC
LIMIT $3 OFFSET $4;

-- name: MarkAllNotificationsRead :exec
UPDATE notification_mapper SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE;

-- name: ListExternalEventConfigs :many
SELECT id, type, enabled FROM m_external_event_configuration ORDER BY type ASC;

-- name: UpsertExternalEventConfig :exec
INSERT INTO m_external_event_configuration (type, enabled)
VALUES ($1, $2)
ON CONFLICT (type) DO UPDATE SET enabled = EXCLUDED.enabled;

-- name: EnqueueExternalEvent :one
INSERT INTO m_external_event (type, category, schema, data, status, idempotency_key, aggregate_root_id)
VALUES ($1, $2, $3, $4, 'QUEUED', $5, $6)
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING id;

-- name: ListQueuedExternalEvents :many
SELECT id, type, category, schema, data, status, idempotency_key, retry_count, aggregate_root_id, created_at
FROM m_external_event
WHERE status = 'QUEUED' AND (next_retry_at IS NULL OR next_retry_at <= now())
ORDER BY id ASC
LIMIT $1;

-- name: MarkExternalEventSent :exec
UPDATE m_external_event
SET status = 'SENT', sent_at = now(), error_message = NULL
WHERE id = $1;

-- name: UpdateExternalEventRetry :exec
UPDATE m_external_event
SET status = $2, retry_count = $3, next_retry_at = $4, error_message = $5
WHERE id = $1;

-- name: CreateDocument :one
INSERT INTO m_document (
    parent_entity_type, parent_entity_id, name, file_name, size, type, description, location, storage_type_enum, sha256
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: ListDocumentsByParent :many
SELECT id, parent_entity_type, parent_entity_id, name, file_name, size, type, description, location, sha256, created_at
FROM m_document
WHERE parent_entity_type = $1 AND parent_entity_id = $2
ORDER BY id DESC;

-- name: GetDocumentByID :one
SELECT id, parent_entity_type, parent_entity_id, name, file_name, size, type, description, location, sha256, created_at
FROM m_document
WHERE id = $1;

-- name: DeleteDocument :exec
DELETE FROM m_document WHERE id = $1;

-- name: CreateOutboundSMS :one
INSERT INTO sms_messages_outbound (group_id, client_id, staff_id, status_enum, mobile_no, message, external_id)
VALUES ($1, $2, $3, 100, $4, $5, $6)
RETURNING id;

-- name: ListOutboundSMS :many
SELECT id, status_enum, mobile_no, message, external_id, submittedon_date, created_at
FROM sms_messages_outbound
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: ListCreditBureaus :many
SELECT id, name, product, country, implementation_key, is_active
FROM m_creditbureau
ORDER BY name ASC;

-- name: CreateInteropIdentifier :one
INSERT INTO interop_identifier (account_id, type, a_value, sub_value_or_type, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetInteropIdentifier :one
SELECT id, account_id, type, a_value, sub_value_or_type, created_on
FROM interop_identifier
WHERE type = $1 AND a_value = $2;

-- name: DeleteInteropIdentifier :exec
DELETE FROM interop_identifier WHERE type = $1 AND a_value = $2;
