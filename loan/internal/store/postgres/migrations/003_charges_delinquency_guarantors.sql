-- Wave 3: Loan charges, delinquency ranges/buckets, and guarantors.

CREATE TABLE IF NOT EXISTS m_loan_charge (
    id BIGSERIAL PRIMARY KEY,
    loan_id BIGINT NOT NULL REFERENCES m_loan (id) ON DELETE CASCADE,
    charge_id BIGINT NOT NULL,
    charge_time_enum SMALLINT NOT NULL,
    charge_calculation_enum SMALLINT NOT NULL,
    due_for_collection_as_of_date DATE,
    amount NUMERIC(19, 6) NOT NULL,
    amount_paid_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    amount_waived_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    amount_outstanding_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    is_penalty BOOLEAN NOT NULL DEFAULT FALSE,
    is_paid_derived BOOLEAN NOT NULL DEFAULT FALSE,
    waived BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS m_delinquency_range (
    id BIGSERIAL PRIMARY KEY,
    classification VARCHAR(100) NOT NULL UNIQUE,
    min_age_days INT NOT NULL,
    max_age_days INT,
    created_on_utc TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_delinquency_bucket (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_on_utc TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_delinquency_bucket_mappings (
    id BIGSERIAL PRIMARY KEY,
    delinquency_bucket_id BIGINT NOT NULL REFERENCES m_delinquency_bucket (id) ON DELETE CASCADE,
    delinquency_range_id BIGINT NOT NULL REFERENCES m_delinquency_range (id) ON DELETE CASCADE,
    UNIQUE (delinquency_bucket_id, delinquency_range_id)
);

CREATE TABLE IF NOT EXISTS m_guarantor (
    id BIGSERIAL PRIMARY KEY,
    loan_id BIGINT NOT NULL REFERENCES m_loan (id) ON DELETE CASCADE,
    client_reln_cv_id INT,
    type_enum SMALLINT NOT NULL DEFAULT 3,
    entity_id BIGINT,
    firstname VARCHAR(50),
    lastname VARCHAR(50),
    mobile_number VARCHAR(50),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_on_utc TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_loan_charge_loan_idx ON m_loan_charge (loan_id);
CREATE INDEX IF NOT EXISTS m_guarantor_loan_idx ON m_guarantor (loan_id);
