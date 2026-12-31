-- name: CreateGLClosure :one
INSERT INTO acc_gl_closure (office_id, closing_date, is_deleted, createdby_id, lastmodifiedby_id, created_date, lastmodified_date, comments)
VALUES ($1, $2, FALSE, $3, $3, now(), now(), $4)
RETURNING id;

-- name: UpdateGLClosureComments :one
UPDATE acc_gl_closure
SET comments = $2, lastmodifiedby_id = $3, lastmodified_date = now()
WHERE id = $1
RETURNING id;

-- name: DeleteGLClosure :exec
DELETE FROM acc_gl_closure
WHERE id = $1;

-- name: GetGLClosureByID :one
SELECT c.id, c.office_id, o.name AS office_name, c.closing_date, c.is_deleted,
       c.created_date::date AS created_date, c.lastmodified_date::date AS lastupdated_date,
       c.createdby_id AS created_by_user_id, cu.username AS created_by_username,
       c.lastmodifiedby_id AS last_updated_by_user_id, uu.username AS last_updated_by_username,
       c.comments
FROM acc_gl_closure c
JOIN m_office o ON o.id = c.office_id
LEFT JOIN m_appuser cu ON cu.id = c.createdby_id
LEFT JOIN m_appuser uu ON uu.id = c.lastmodifiedby_id
WHERE c.id = $1;

-- name: ListGLClosures :many
SELECT c.id, c.office_id, o.name AS office_name, c.closing_date, c.is_deleted,
       c.created_date::date AS created_date, c.lastmodified_date::date AS lastupdated_date,
       c.createdby_id AS created_by_user_id, cu.username AS created_by_username,
       c.lastmodifiedby_id AS last_updated_by_user_id, uu.username AS last_updated_by_username,
       c.comments
FROM acc_gl_closure c
JOIN m_office o ON o.id = c.office_id
LEFT JOIN m_appuser cu ON cu.id = c.createdby_id
LEFT JOIN m_appuser uu ON uu.id = c.lastmodifiedby_id
WHERE c.is_deleted = FALSE
  AND (sqlc.narg('office_id')::bigint IS NULL OR sqlc.narg('office_id')::bigint = 0 OR c.office_id = sqlc.narg('office_id')::bigint)
ORDER BY c.closing_date DESC;

-- name: GetLatestGLClosureByBranch :one
SELECT c.id, c.office_id, o.name AS office_name, c.closing_date, c.comments
FROM acc_gl_closure c
JOIN m_office o ON o.id = c.office_id
WHERE c.office_id = $1 AND c.is_deleted = FALSE
ORDER BY c.closing_date DESC
LIMIT 1;
