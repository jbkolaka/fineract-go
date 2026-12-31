-- name: GetStaffDetailByID :one
SELECT s.id, s.is_loan_officer, s.office_id, o.name AS office_name, o.hierarchy AS office_hierarchy,
       s.firstname, s.lastname, s.display_name, s.mobile_no, s.external_id,
       s.organisational_role_enum, s.organisational_role_parent_staff_id,
       s.is_active, s.joining_date, s.image_id
FROM m_staff s
JOIN m_office o ON o.id = s.office_id
WHERE s.id = $1;

-- name: ListStaffByHierarchy :many
SELECT s.id, s.is_loan_officer, s.office_id, o.name AS office_name, o.hierarchy AS office_hierarchy,
       s.firstname, s.lastname, s.display_name, s.mobile_no, s.external_id,
       s.organisational_role_enum, s.organisational_role_parent_staff_id,
       s.is_active, s.joining_date, s.image_id
FROM m_staff s
JOIN m_office o ON o.id = s.office_id
WHERE o.hierarchy LIKE $1
  AND (sqlc.narg('office_id')::bigint IS NULL OR s.office_id = sqlc.narg('office_id'))
  AND (sqlc.narg('loan_officers_only')::boolean IS NULL OR s.is_loan_officer = sqlc.narg('loan_officers_only'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR s.is_active = sqlc.narg('is_active'))
ORDER BY s.display_name, s.id;

-- name: CreateStaff :one
INSERT INTO m_staff (
    office_id, firstname, lastname, display_name, mobile_no,
    external_id, is_loan_officer, is_active, joining_date
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: UpdateStaff :exec
UPDATE m_staff
SET office_id = $2,
    firstname = $3,
    lastname = $4,
    display_name = $5,
    mobile_no = $6,
    external_id = $7,
    is_loan_officer = $8,
    is_active = $9,
    joining_date = $10
WHERE id = $1;
