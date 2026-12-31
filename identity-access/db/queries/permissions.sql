-- name: ListPermissions :many
SELECT id, grouping, code, entity_name AS entity_name, action_name AS action_name, can_maker_checker, TRUE AS selected
FROM m_permission
WHERE code NOT LIKE '%\_CHECKER' ESCAPE '\'
ORDER BY grouping, COALESCE(entity_name, ''), code;

-- name: ListMakerCheckerablePermissions :many
SELECT grouping, code, entity_name AS entity_name, action_name AS action_name, can_maker_checker AS selected
FROM m_permission
WHERE grouping != 'special' AND code NOT LIKE 'READ_%' AND code NOT LIKE '%\_CHECKER' ESCAPE '\'
ORDER BY grouping, COALESCE(entity_name, ''), code;

-- name: ListPermissionUsageForRole :many
SELECT p.id, p.grouping, p.code, p.entity_name AS entity_name, p.action_name AS action_name, p.can_maker_checker,
       (rp.role_id IS NOT NULL) AS selected
FROM m_permission p
LEFT JOIN m_role_permission rp ON rp.permission_id = p.id AND rp.role_id = $1
ORDER BY p.grouping, COALESCE(p.entity_name, ''), p.code;

-- name: ListAllPermissionsFull :many
SELECT id, grouping, code, entity_name, action_name, can_maker_checker
FROM m_permission
ORDER BY id;

-- name: GetPermissionByCodeExact :one
SELECT id, grouping, code, entity_name, action_name, can_maker_checker
FROM m_permission
WHERE code = $1;

-- name: GetPermissionByCodeCaseInsensitive :one
SELECT id, grouping, code, entity_name, action_name, can_maker_checker
FROM m_permission
WHERE LOWER(code) = LOWER($1)
ORDER BY id
LIMIT 1;

-- name: UpdatePermissionMakerChecker :exec
UPDATE m_permission SET can_maker_checker = $2 WHERE id = $1;
