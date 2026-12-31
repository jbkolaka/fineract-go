-- name: GetCurrencyByCode :one
SELECT id, code, decimal_places, currency_multiplesof, display_symbol, name, internationalized_name_code
FROM m_currency
WHERE code = $1;

-- name: GetOfficeByID :one
SELECT id, parent_id, hierarchy, external_id, name, opening_date
FROM m_office
WHERE id = $1;

-- name: ListOfficesForDropdown :many
SELECT id, name, hierarchy, parent_id
FROM m_office
ORDER BY hierarchy ASC, id ASC;

-- name: GetPaymentTypeByID :one
SELECT id, value, description, is_cash_payment, order_position
FROM m_payment_type
WHERE id = $1;

-- name: CreatePaymentDetail :one
INSERT INTO m_payment_detail (payment_type_id, account_number, check_number, receipt_number, bank_number, routing_code)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: GetCodeValueByCodeNameAndID :one
SELECT cv.id, cv.code_value, cv.code_description, cv.order_position, cv.is_active, cv.is_mandatory
FROM m_code_value cv
JOIN m_code c ON c.id = cv.code_id
WHERE c.code_name = $1 AND cv.id = $2;

-- name: GetCodeValueByID :one
SELECT id, code_id, code_value, code_description, order_position, code_score, is_active, is_mandatory
FROM m_code_value
WHERE id = $1;

-- name: ListCodeValuesByCodeName :many
SELECT cv.id, cv.code_value, cv.code_description, cv.order_position, cv.is_active, cv.is_mandatory
FROM m_code_value cv
JOIN m_code c ON c.id = cv.code_id
WHERE c.code_name = $1
ORDER BY cv.order_position ASC, cv.id ASC;
