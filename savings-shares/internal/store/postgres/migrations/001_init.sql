-- Translation of Apache Fineract funds, savings accounts, and share accounts schema.

CREATE TABLE IF NOT EXISTS m_currency (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(3) NOT NULL UNIQUE,
    decimal_places SMALLINT NOT NULL DEFAULT 2,
    display_symbol VARCHAR(10),
    name VARCHAR(50) NOT NULL,
    internationalized_name_code VARCHAR(50) NOT NULL
);

INSERT INTO m_currency (code, decimal_places, display_symbol, name, internationalized_name_code) VALUES
    ('USD', 2, '$', 'US Dollar', 'currency.USD'),
    ('EUR', 2, '€', 'Euro', 'currency.EUR'),
    ('GBP', 2, '£', 'Pound Sterling', 'currency.GBP'),
    ('KES', 2, 'KSh', 'Kenyan Shilling', 'currency.KES'),
    ('TZS', 2, 'TSh', 'Tanzanian Shilling', 'currency.TZS'),
    ('NGN', 2, '₦', 'Nigerian Naira', 'currency.NGN'),
    ('ZAR', 2, 'R', 'South African Rand', 'currency.ZAR')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS m_fund (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    external_id VARCHAR(100) UNIQUE
);

CREATE TABLE IF NOT EXISTS m_savings_product (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    short_name VARCHAR(4) NOT NULL UNIQUE,
    description VARCHAR(500),
    currency_code VARCHAR(3) NOT NULL REFERENCES m_currency (code),
    currency_digits SMALLINT NOT NULL DEFAULT 2,
    nominal_annual_interest_rate NUMERIC(19, 6) NOT NULL DEFAULT 0,
    interest_compounding_period_enum SMALLINT NOT NULL DEFAULT 1,
    interest_posting_period_enum SMALLINT NOT NULL DEFAULT 4,
    interest_calculation_type_enum SMALLINT NOT NULL DEFAULT 1,
    interest_calculation_days_in_year_type_enum SMALLINT NOT NULL DEFAULT 365,
    min_required_opening_balance NUMERIC(19, 6),
    allow_overdraft BOOLEAN NOT NULL DEFAULT FALSE,
    overdraft_limit NUMERIC(19, 6) NOT NULL DEFAULT 0,
    accounting_type SMALLINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS m_savings_account (
    id BIGSERIAL PRIMARY KEY,
    account_no VARCHAR(20) NOT NULL UNIQUE,
    external_id VARCHAR(100) UNIQUE,
    client_id BIGINT,
    group_id BIGINT,
    product_id BIGINT NOT NULL REFERENCES m_savings_product (id),
    office_id BIGINT NOT NULL,
    status_enum INT NOT NULL DEFAULT 100,
    currency_code VARCHAR(3) NOT NULL REFERENCES m_currency (code),
    currency_digits SMALLINT NOT NULL DEFAULT 2,
    nominal_annual_interest_rate NUMERIC(19, 6) NOT NULL DEFAULT 0,
    allow_overdraft BOOLEAN NOT NULL DEFAULT FALSE,
    overdraft_limit NUMERIC(19, 6) NOT NULL DEFAULT 0,
    account_balance_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    total_deposits_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    total_withdrawals_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    total_interest_posted_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    submittedon_date DATE NOT NULL,
    approvedon_date DATE,
    activatedon_date DATE,
    closedon_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_savings_account_transaction (
    id BIGSERIAL PRIMARY KEY,
    savings_account_id BIGINT NOT NULL REFERENCES m_savings_account (id) ON DELETE CASCADE,
    office_id BIGINT NOT NULL,
    transaction_type_enum SMALLINT NOT NULL,
    transaction_date DATE NOT NULL,
    amount NUMERIC(19, 6) NOT NULL,
    running_balance_derived NUMERIC(19, 6) NOT NULL DEFAULT 0,
    is_reversed BOOLEAN NOT NULL DEFAULT FALSE,
    external_id VARCHAR(100) UNIQUE,
    note VARCHAR(500),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_share_product (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL UNIQUE,
    short_name VARCHAR(4) NOT NULL UNIQUE,
    description VARCHAR(500),
    currency_code VARCHAR(3) NOT NULL REFERENCES m_currency (code),
    currency_digits SMALLINT NOT NULL DEFAULT 2,
    total_shares BIGINT NOT NULL DEFAULT 0,
    issued_shares BIGINT NOT NULL DEFAULT 0,
    unit_price NUMERIC(19, 6) NOT NULL,
    nominal_client_shares BIGINT NOT NULL DEFAULT 1,
    accounting_type SMALLINT NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS m_share_account (
    id BIGSERIAL PRIMARY KEY,
    account_no VARCHAR(20) NOT NULL UNIQUE,
    external_id VARCHAR(100) UNIQUE,
    client_id BIGINT NOT NULL,
    product_id BIGINT NOT NULL REFERENCES m_share_product (id),
    office_id BIGINT NOT NULL,
    status_enum INT NOT NULL DEFAULT 100,
    total_approved_shares BIGINT NOT NULL DEFAULT 0,
    total_pending_shares BIGINT NOT NULL DEFAULT 0,
    submitted_date DATE NOT NULL,
    approved_date DATE,
    activated_date DATE,
    closed_date DATE
);

CREATE TABLE IF NOT EXISTS m_share_account_transactions (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES m_share_account (id) ON DELETE CASCADE,
    transaction_date DATE NOT NULL,
    total_shares BIGINT NOT NULL,
    unit_price NUMERIC(19, 6) NOT NULL,
    amount NUMERIC(19, 6) NOT NULL,
    status_enum SMALLINT NOT NULL DEFAULT 100,
    type_enum SMALLINT NOT NULL DEFAULT 500,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_savings_account_client_idx ON m_savings_account (client_id);
CREATE INDEX IF NOT EXISTS m_savings_tx_account_date_idx ON m_savings_account_transaction (savings_account_id, transaction_date);
CREATE INDEX IF NOT EXISTS m_share_account_client_idx ON m_share_account (client_id);
