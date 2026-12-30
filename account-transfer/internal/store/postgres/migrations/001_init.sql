-- Translation of Apache Fineract account transfers, standing instructions, and external asset owner schema.

CREATE TABLE IF NOT EXISTS m_account_transfer_details (
    id BIGSERIAL PRIMARY KEY,
    from_office_id BIGINT NOT NULL,
    from_client_id BIGINT NOT NULL,
    from_savings_account_id BIGINT,
    from_loan_account_id BIGINT,
    to_office_id BIGINT NOT NULL,
    to_client_id BIGINT NOT NULL,
    to_savings_account_id BIGINT,
    to_loan_account_id BIGINT,
    transfer_type SMALLINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS m_account_transfer_transaction (
    id BIGSERIAL PRIMARY KEY,
    account_transfer_details_id BIGINT NOT NULL REFERENCES m_account_transfer_details (id),
    from_savings_transaction_id BIGINT,
    from_loan_transaction_id BIGINT,
    to_savings_transaction_id BIGINT,
    to_loan_transaction_id BIGINT,
    is_reversed BOOLEAN NOT NULL DEFAULT FALSE,
    transaction_date DATE NOT NULL,
    currency_code VARCHAR(3) NOT NULL,
    amount NUMERIC(19, 6) NOT NULL,
    description VARCHAR(200),
    idempotency_key VARCHAR(128) UNIQUE,
    status VARCHAR(32) NOT NULL DEFAULT 'COMPLETED',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_account_transfer_standing_instructions (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(250) NOT NULL UNIQUE,
    account_transfer_details_id BIGINT NOT NULL REFERENCES m_account_transfer_details (id),
    priority SMALLINT NOT NULL DEFAULT 2,
    status SMALLINT NOT NULL DEFAULT 1,
    instruction_type SMALLINT NOT NULL DEFAULT 1,
    amount NUMERIC(19, 6),
    valid_from DATE NOT NULL,
    valid_till DATE,
    recurrence_type SMALLINT NOT NULL DEFAULT 1,
    recurrence_frequency SMALLINT,
    recurrence_interval SMALLINT,
    last_run_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_account_transfer_standing_instructions_history (
    id BIGSERIAL PRIMARY KEY,
    standing_instruction_id BIGINT NOT NULL REFERENCES m_account_transfer_standing_instructions (id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL,
    execution_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    amount NUMERIC(19, 6),
    error_log VARCHAR(500)
);

CREATE TABLE IF NOT EXISTS m_external_asset_owner (
    id BIGSERIAL PRIMARY KEY,
    external_id VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_external_asset_owner_transfer (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES m_external_asset_owner (id),
    external_id VARCHAR(100) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL,
    purchase_price_ratio VARCHAR(50),
    settlement_date DATE NOT NULL,
    loan_id BIGINT NOT NULL,
    effective_date_from DATE NOT NULL,
    effective_date_to DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_ext_asset_owner_loan_idx ON m_external_asset_owner_transfer (loan_id);
