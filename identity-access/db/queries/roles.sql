-- name: ListRoles :many
SELECT id, name, description, is_disabled FROM m_role ORDER BY id;

-- name: ListActiveRoles :many
SELECT id, name, description, is_disabled FROM m_role WHERE is_disabled = FALSE ORDER BY id;

-- name: GetRoleByID :one
SELECT id, name, description, is_disabled FROM m_role WHERE id = $1;

-- name: GetRoleByName :one
SELECT id, name, description, is_disabled FROM m_role WHERE name = $1;

-- name: CreateRole :one
INSERT INTO m_role (name, description, is_disabled) VALUES ($1, $2, FALSE) RETURNING id;

-- name: UpdateRole :exec
UPDATE m_role SET name = $2, description = $3 WHERE id = $1;

-- name: SetRoleDisabled :exec
UPDATE m_role SET is_disabled = $2 WHERE id = $1;

-- name: DeleteRole :exec
DELETE FROM m_role WHERE id = $1;

-- name: CountRoleAssociatedWithUsers :one
SELECT COUNT(*) FROM m_appuser_role WHERE role_id = $1;

-- name: ListRolePermissionCodes :many
SELECT p.code
FROM m_permission p
JOIN m_role_permission rp ON rp.permission_id = p.id
WHERE rp.role_id = $1;

-- name: DeleteRolePermissions :exec
DELETE FROM m_role_permission WHERE role_id = $1;

-- name: CreateRolePermission :exec
INSERT INTO m_role_permission (role_id, permission_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: CountPermissionsByRoleID :one
SELECT COUNT(*) FROM m_role_permission WHERE role_id = $1;
