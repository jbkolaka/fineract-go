-- name: GetCodeValueByCodeNameAndID :one
SELECT cv.id, cv.code_id, cv.code_value, cv.code_description, cv.order_position, cv.is_active, cv.is_mandatory
FROM m_code_value cv
JOIN m_code c ON c.id = cv.code_id
WHERE c.code_name = $1 AND cv.id = $2;

-- name: ListCodeValuesByCodeName :many
SELECT cv.id, cv.code_id, cv.code_value, cv.code_description
FROM m_code_value cv
JOIN m_code c ON c.id = cv.code_id
WHERE c.code_name = $1 AND cv.is_active = TRUE
ORDER BY cv.order_position, cv.id;

-- name: GetStaffByID :one
SELECT s.id, s.office_id, s.display_name, o.hierarchy
FROM m_staff s
JOIN m_office o ON o.id = s.office_id
WHERE s.id = $1;
