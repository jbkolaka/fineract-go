-- Delinquency Ranges & Buckets
-- name: ListDelinquencyRanges :many
SELECT id, classification, min_age_days, max_age_days
FROM m_delinquency_range
ORDER BY min_age_days, id;

-- name: CreateDelinquencyRange :one
INSERT INTO m_delinquency_range (classification, min_age_days, max_age_days)
VALUES ($1, $2, $3)
RETURNING id;

-- name: ListDelinquencyBuckets :many
SELECT id, name FROM m_delinquency_bucket ORDER BY id;

-- name: CreateDelinquencyBucket :one
INSERT INTO m_delinquency_bucket (name) VALUES ($1) RETURNING id;

-- name: AddDelinquencyBucketMapping :exec
INSERT INTO m_delinquency_bucket_mappings (delinquency_bucket_id, delinquency_range_id)
VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListRangesForBucket :many
SELECT r.id, r.classification, r.min_age_days, r.max_age_days
FROM m_delinquency_range r
JOIN m_delinquency_bucket_mappings m ON m.delinquency_range_id = r.id
WHERE m.delinquency_bucket_id = $1
ORDER BY r.min_age_days, r.id;

-- Guarantors
-- name: ListGuarantorsByLoan :many
SELECT id, loan_id, type_enum, entity_id, firstname, lastname, mobile_number, is_active
FROM m_guarantor WHERE loan_id = $1 AND is_active = TRUE ORDER BY id;

-- name: CreateGuarantor :one
INSERT INTO m_guarantor (loan_id, type_enum, entity_id, firstname, lastname, mobile_number, is_active)
VALUES ($1, $2, $3, $4, $5, $6, TRUE)
RETURNING id;

-- name: DeactivateGuarantor :execrows
UPDATE m_guarantor SET is_active = FALSE WHERE id = $1 AND loan_id = $2;

-- Loan Charges
-- name: ListLoanCharges :many
SELECT id, loan_id, charge_id, charge_time_enum, charge_calculation_enum,
       due_for_collection_as_of_date, amount::text AS amount,
       amount_paid_derived::text AS amount_paid, amount_waived_derived::text AS amount_waived,
       amount_outstanding_derived::text AS amount_outstanding,
       is_penalty, is_paid_derived, waived, is_active
FROM m_loan_charge WHERE loan_id = $1 AND is_active = TRUE ORDER BY id;

-- name: CreateLoanCharge :one
INSERT INTO m_loan_charge (
    loan_id, charge_id, charge_time_enum, charge_calculation_enum,
    due_for_collection_as_of_date, amount, amount_outstanding_derived, is_penalty
) VALUES (
    $1, $2, $3, $4, $5,
    sqlc.arg('amount')::text::numeric,
    sqlc.arg('amount')::text::numeric,
    $6
) RETURNING id;
