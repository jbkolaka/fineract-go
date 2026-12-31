-- name: GetOfficeByID :one
SELECT o.id, o.name, o.opening_date, o.hierarchy, o.external_id, o.parent_id, p.name AS parent_name
FROM m_office o
LEFT JOIN m_office p ON p.id = o.parent_id
WHERE o.id = $1;

-- name: GetOfficeByExternalID :one
SELECT o.id, o.name, o.opening_date, o.hierarchy, o.external_id, o.parent_id, p.name AS parent_name
FROM m_office o
LEFT JOIN m_office p ON p.id = o.parent_id
WHERE o.external_id = $1;

-- name: ListOfficesByHierarchy :many
SELECT o.id, o.name, o.opening_date, o.hierarchy, o.external_id, o.parent_id, p.name AS parent_name
FROM m_office o
LEFT JOIN m_office p ON p.id = o.parent_id
WHERE o.hierarchy LIKE $1
ORDER BY o.hierarchy, o.id;

-- name: ListOfficeHierarchy :many
SELECT id, parent_id, hierarchy, name, opening_date, external_id FROM m_office ORDER BY id;

-- name: CreateOffice :one
INSERT INTO m_office (parent_id, name, opening_date, external_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateOffice :exec
UPDATE m_office
SET name = $2, opening_date = $3, external_id = $4, parent_id = $5, hierarchy = $6
WHERE id = $1;

-- name: UpdateOfficeHierarchy :exec
UPDATE m_office SET hierarchy = $2 WHERE id = $1;
