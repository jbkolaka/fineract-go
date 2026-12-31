-- Charges
-- name: ListCharges :many
SELECT id, name, currency_code, charge_applies_to_enum, charge_time_enum,
       charge_calculation_enum, charge_payment_mode_enum, amount::text AS amount,
       min_cap::text AS min_cap, max_cap::text AS max_cap, is_penalty, is_active,
       tax_group_id, fee_interval, fee_on_day, fee_on_month, fee_frequency
FROM m_charge
WHERE is_deleted = FALSE
ORDER BY id;

-- name: GetChargeByID :one
SELECT id, name, currency_code, charge_applies_to_enum, charge_time_enum,
       charge_calculation_enum, charge_payment_mode_enum, amount::text AS amount,
       min_cap::text AS min_cap, max_cap::text AS max_cap, is_penalty, is_active,
       tax_group_id, fee_interval, fee_on_day, fee_on_month, fee_frequency
FROM m_charge
WHERE id = $1 AND is_deleted = FALSE;

-- name: CreateCharge :one
INSERT INTO m_charge (
    name, currency_code, charge_applies_to_enum, charge_time_enum,
    charge_calculation_enum, charge_payment_mode_enum, amount, min_cap, max_cap,
    is_penalty, is_active, tax_group_id
) VALUES (
    $1, $2, $3, $4, $5, $6,
    sqlc.arg('amount')::text::numeric,
    NULLIF(sqlc.arg('min_cap')::text, '')::numeric,
    NULLIF(sqlc.arg('max_cap')::text, '')::numeric,
    $7, $8, $9
)
RETURNING id;

-- name: UpdateCharge :exec
UPDATE m_charge
SET name = $2,
    amount = sqlc.arg('amount')::text::numeric,
    min_cap = NULLIF(sqlc.arg('min_cap')::text, '')::numeric,
    max_cap = NULLIF(sqlc.arg('max_cap')::text, '')::numeric,
    is_penalty = $3,
    is_active = $4,
    tax_group_id = $5
WHERE id = $1 AND is_deleted = FALSE;

-- name: SoftDeleteCharge :execrows
UPDATE m_charge SET is_deleted = TRUE, is_active = FALSE WHERE id = $1 AND is_deleted = FALSE;

-- Taxes
-- name: ListTaxComponents :many
SELECT id, name, percentage::text AS percentage, start_date, created_at
FROM m_tax_component ORDER BY id;

-- name: GetTaxComponentByID :one
SELECT id, name, percentage::text AS percentage, start_date, created_at
FROM m_tax_component WHERE id = $1;

-- name: CreateTaxComponent :one
INSERT INTO m_tax_component (name, percentage, start_date)
VALUES ($1, sqlc.arg('percentage')::text::numeric, $2)
RETURNING id;

-- name: ListTaxGroups :many
SELECT id, name, created_at FROM m_tax_group ORDER BY id;

-- name: GetTaxGroupByID :one
SELECT id, name, created_at FROM m_tax_group WHERE id = $1;

-- name: CreateTaxGroup :one
INSERT INTO m_tax_group (name) VALUES ($1) RETURNING id;

-- name: AddTaxGroupMapping :exec
INSERT INTO m_tax_group_mappings (tax_group_id, tax_component_id, start_date, end_date)
VALUES ($1, $2, $3, $4);

-- name: ListTaxGroupMappings :many
SELECT m.id, m.tax_group_id, m.tax_component_id, c.name AS component_name,
       c.percentage::text AS percentage, m.start_date, m.end_date
FROM m_tax_group_mappings m
JOIN m_tax_component c ON c.id = m.tax_component_id
WHERE m.tax_group_id = $1
ORDER BY m.id;

-- Rates
-- name: ListRates :many
SELECT id, name, percentage::text AS percentage, product_apply, active, created_at
FROM m_rate ORDER BY id;

-- name: CreateRate :one
INSERT INTO m_rate (name, percentage, product_apply, active)
VALUES ($1, sqlc.arg('percentage')::text::numeric, $2, $3)
RETURNING id;

-- name: ListFloatingRates :many
SELECT id, name, is_base_lending_rate, is_active, created_at
FROM m_floating_rates ORDER BY id;

-- name: CreateFloatingRate :one
INSERT INTO m_floating_rates (name, is_base_lending_rate, is_active)
VALUES ($1, $2, $3)
RETURNING id;

-- name: AddFloatingRatePeriod :exec
INSERT INTO m_floating_rates_periods (floating_rates_id, from_date, interest_rate, is_differential_to_base_lending_rate, is_active)
VALUES ($1, $2, sqlc.arg('interest_rate')::text::numeric, $3, $4);

-- Payment Types
-- name: ListPaymentTypes :many
SELECT id, value, description, is_cash_payment, order_position, is_system_defined, code_name
FROM m_payment_type ORDER BY order_position, id;

-- name: GetPaymentTypeByID :one
SELECT id, value, description, is_cash_payment, order_position, is_system_defined, code_name
FROM m_payment_type WHERE id = $1;

-- name: CreatePaymentType :one
INSERT INTO m_payment_type (value, description, is_cash_payment, order_position, is_system_defined, code_name)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdatePaymentType :execrows
UPDATE m_payment_type
SET value = $2, description = $3, is_cash_payment = $4, order_position = $5
WHERE id = $1;

-- name: DeletePaymentType :execrows
DELETE FROM m_payment_type WHERE id = $1;
