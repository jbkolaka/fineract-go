-- name: GetGroupByID :one
SELECT g.id, g.external_id, g.status_enum, g.activation_date, g.office_id, o.name AS office_name,
       o.hierarchy AS office_hierarchy, g.staff_id, g.parent_id, g.level_id, g.display_name,
       g.hierarchy, g.closure_reason_cv_id, g.closedon_date, g.submittedon_date, g.account_no
FROM m_group g
JOIN m_office o ON o.id = g.office_id
WHERE g.id = $1;

-- name: ListGroupsByHierarchy :many
SELECT g.id, g.external_id, g.status_enum, g.activation_date, g.office_id, o.name AS office_name,
       o.hierarchy AS office_hierarchy, g.staff_id, g.parent_id, g.level_id, g.display_name,
       g.hierarchy, g.closure_reason_cv_id, g.closedon_date, g.submittedon_date, g.account_no
FROM m_group g
JOIN m_office o ON o.id = g.office_id
WHERE o.hierarchy LIKE $1
  AND (sqlc.narg('office_id')::bigint IS NULL OR g.office_id = sqlc.narg('office_id'))
  AND (sqlc.narg('name')::text IS NULL OR LOWER(g.display_name) LIKE '%' || LOWER(sqlc.narg('name')) || '%')
ORDER BY g.id
LIMIT $2 OFFSET $3;

-- name: CreateGroup :one
INSERT INTO m_group (
    external_id, status_enum, activation_date, office_id, staff_id,
    parent_id, level_id, display_name, submittedon_date
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: UpdateGroupHierarchyAndAccountNo :exec
UPDATE m_group SET hierarchy = $2, account_no = $3 WHERE id = $1;

-- name: UpdateGroup :exec
UPDATE m_group
SET display_name = $2, external_id = $3, staff_id = $4
WHERE id = $1;

-- name: ActivateGroup :exec
UPDATE m_group
SET status_enum = 300, activation_date = $2
WHERE id = $1;

-- name: CloseGroup :exec
UPDATE m_group
SET status_enum = 600, closedon_date = $2, closure_reason_cv_id = $3
WHERE id = $1;

-- name: AddGroupClient :exec
INSERT INTO m_group_client (group_id, client_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveGroupClient :exec
DELETE FROM m_group_client WHERE group_id = $1 AND client_id = $2;

-- name: ListGroupClientIDs :many
SELECT client_id FROM m_group_client WHERE group_id = $1 ORDER BY client_id;
