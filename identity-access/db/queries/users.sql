-- name: GetUserAuthByUsername :one
SELECT u.id, u.email, u.username, u.firstname, u.lastname, u.password,
       u.nonexpired, u.nonlocked, u.failed_login_attempts, u.is_login_retries_enabled,
       u.nonexpired_credentials, u.enabled, u.firsttime_login_remaining, u.is_deleted,
       u.office_id, o.name AS office_name, o.hierarchy AS office_hierarchy,
       u.staff_id, s.display_name AS staff_display_name,
       s.organisational_role_enum AS staff_organisational_role_enum,
       u.last_time_password_updated, u.password_never_expires, u.cannot_change_password,
       u.password_reset_required, u.temporary_password, u.temporary_password_expiry_time,
       u.is_password_reset_enabled
FROM m_appuser u
JOIN m_office o ON o.id = u.office_id
LEFT JOIN m_staff s ON s.id = u.staff_id
WHERE u.username = $1 AND u.is_deleted = FALSE AND u.enabled = TRUE;

-- name: GetUserByID :one
SELECT u.id, u.email, u.username, u.firstname, u.lastname, u.password,
       u.nonexpired, u.nonlocked, u.failed_login_attempts, u.is_login_retries_enabled,
       u.nonexpired_credentials, u.enabled, u.firsttime_login_remaining, u.is_deleted,
       u.office_id, o.name AS office_name, o.hierarchy AS office_hierarchy,
       u.staff_id, s.display_name AS staff_display_name,
       s.organisational_role_enum AS staff_organisational_role_enum,
       u.last_time_password_updated, u.password_never_expires, u.cannot_change_password,
       u.password_reset_required, u.temporary_password, u.temporary_password_expiry_time,
       u.is_password_reset_enabled
FROM m_appuser u
JOIN m_office o ON o.id = u.office_id
LEFT JOIN m_staff s ON s.id = u.staff_id
WHERE u.id = $1;

-- name: ListUsersByHierarchy :many
SELECT u.id, u.username, u.firstname, u.lastname, u.email, u.password_never_expires,
       u.office_id, o.name AS office_name, u.staff_id,
       s.firstname AS staff_firstname, s.lastname AS staff_lastname,
       s.display_name AS staff_display_name, s.office_id AS staff_office_id,
       so.name AS staff_office_name, s.is_loan_officer AS staff_is_loan_officer,
       s.external_id AS staff_external_id, s.mobile_no AS staff_mobile_no,
       s.is_active AS staff_is_active, s.joining_date AS staff_joining_date
FROM m_appuser u
JOIN m_office o ON o.id = u.office_id
LEFT JOIN m_staff s ON s.id = u.staff_id
LEFT JOIN m_office so ON so.id = s.office_id
WHERE o.hierarchy LIKE $1 AND u.is_deleted = FALSE
ORDER BY u.username;

-- name: GetUserRolesByUserID :many
SELECT r.id, r.name, r.description, r.is_disabled
FROM m_role r
JOIN m_appuser_role ar ON ar.role_id = r.id
WHERE ar.appuser_id = $1
ORDER BY r.id;

-- name: CreateUser :one
INSERT INTO m_appuser (
    office_id, staff_id, username, firstname, lastname, password, email,
    nonexpired, nonlocked, nonexpired_credentials, enabled, firsttime_login_remaining,
    is_deleted, last_time_password_updated, password_never_expires, cannot_change_password,
    password_reset_required, is_login_retries_enabled, is_password_reset_enabled
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19
)
RETURNING id;

-- name: UpdateUser :exec
UPDATE m_appuser SET
    office_id = $2,
    staff_id = $3,
    username = $4,
    firstname = $5,
    lastname = $6,
    email = $7,
    password = $8,
    nonexpired = $9,
    nonlocked = $10,
    failed_login_attempts = $11,
    is_login_retries_enabled = $12,
    nonexpired_credentials = $13,
    enabled = $14,
    firsttime_login_remaining = $15,
    is_deleted = $16,
    last_time_password_updated = $17,
    password_never_expires = $18,
    cannot_change_password = $19,
    password_reset_required = $20,
    temporary_password = $21,
    temporary_password_expiry_time = $22,
    is_password_reset_enabled = $23
WHERE id = $1;

-- name: DeleteUserRoles :exec
DELETE FROM m_appuser_role WHERE appuser_id = $1;

-- name: CreateUserRole :exec
INSERT INTO m_appuser_role (appuser_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: SoftDeleteUser :exec
UPDATE m_appuser
SET is_deleted = TRUE, enabled = FALSE, nonexpired = FALSE,
    firsttime_login_remaining = TRUE, username = $2
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE m_appuser
SET password = $2, firsttime_login_remaining = FALSE, last_time_password_updated = $3,
    temporary_password = NULL, temporary_password_expiry_time = NULL,
    password_reset_required = $4
WHERE id = $1;

-- name: InsertPreviousPassword :exec
INSERT INTO m_appuser_previous_password (user_id, password, removal_date)
VALUES ($1, $2, $3);

-- name: ListPreviousPasswords :many
SELECT password FROM m_appuser_previous_password WHERE user_id = $1;

-- name: GetStaffByID :one
SELECT s.id, s.office_id, s.firstname, s.lastname, s.display_name, s.is_loan_officer,
       s.external_id, s.mobile_no, s.is_active, s.joining_date, so.name AS office_name
FROM m_staff s
JOIN m_office so ON so.id = s.office_id
WHERE s.id = $1;

-- name: GetStaffByIDAndOffice :one
SELECT s.id, s.office_id, s.firstname, s.lastname, s.display_name, s.is_loan_officer,
       s.external_id, s.mobile_no, s.is_active, s.joining_date, so.name AS office_name
FROM m_staff s
JOIN m_office so ON so.id = s.office_id
WHERE s.id = $1 AND s.office_id = $2;

-- name: GetOfficeByID :one
SELECT id, parent_id, hierarchy, external_id, name, opening_date FROM m_office WHERE id = $1;

-- name: ListOfficesForDropdown :many
SELECT id, name, hierarchy FROM m_office ORDER BY hierarchy, id;

-- name: GetActivePasswordValidationPolicy :one
SELECT id, regex, description, active, key
FROM m_password_validation_policy
WHERE active = TRUE
LIMIT 1;

-- name: ListPasswordValidationPolicies :many
SELECT id, regex, description, active, key
FROM m_password_validation_policy
ORDER BY id;

-- name: UpdatePasswordValidationPolicyActive :exec
UPDATE m_password_validation_policy SET active = $2 WHERE id = $1;
