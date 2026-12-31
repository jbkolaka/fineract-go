-- Translation of Apache Fineract charges, tax, rates, floating rates, and payment types schema.

CREATE TABLE IF NOT EXISTS m_currency (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(3) NOT NULL UNIQUE,
    decimal_places SMALLINT NOT NULL DEFAULT 2,
    currency_multiplesof SMALLINT,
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

CREATE TABLE IF NOT EXISTS m_tax_component (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    percentage NUMERIC(19, 6) NOT NULL,
    debit_account_type_enum SMALLINT,
    debit_account_id BIGINT,
    credit_account_type_enum SMALLINT,
    credit_account_id BIGINT,
    start_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_tax_component_history (
    id BIGSERIAL PRIMARY KEY,
    tax_component_id BIGINT NOT NULL REFERENCES m_tax_component (id) ON DELETE CASCADE,
    percentage NUMERIC(19, 6) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS m_tax_group (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_tax_group_mappings (
    id BIGSERIAL PRIMARY KEY,
    tax_group_id BIGINT NOT NULL REFERENCES m_tax_group (id) ON DELETE CASCADE,
    tax_component_id BIGINT NOT NULL REFERENCES m_tax_component (id),
    start_date DATE NOT NULL,
    end_date DATE
);

CREATE TABLE IF NOT EXISTS m_charge (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    currency_code VARCHAR(3) NOT NULL REFERENCES m_currency (code),
    charge_applies_to_enum SMALLINT NOT NULL,
    charge_time_enum SMALLINT NOT NULL,
    charge_calculation_enum SMALLINT NOT NULL,
    charge_payment_mode_enum SMALLINT NOT NULL DEFAULT 0,
    fee_on_day SMALLINT,
    fee_interval SMALLINT,
    fee_on_month SMALLINT,
    amount NUMERIC(19, 6) NOT NULL,
    min_cap NUMERIC(19, 6),
    max_cap NUMERIC(19, 6),
    fee_frequency SMALLINT,
    is_penalty BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    tax_group_id BIGINT REFERENCES m_tax_group (id),
    income_or_liability_account_id BIGINT,
    enable_free_withdrawal BOOLEAN NOT NULL DEFAULT FALSE,
    free_withdrawal_frequency INT,
    restart_frequency INT,
    restart_frequency_enum SMALLINT,
    enable_payment_type BOOLEAN NOT NULL DEFAULT FALSE,
    payment_type_id INT
);

CREATE TABLE IF NOT EXISTS m_rate (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(250) NOT NULL UNIQUE,
    percentage NUMERIC(10, 6) NOT NULL,
    product_apply SMALLINT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    approve_user BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_floating_rates (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL UNIQUE,
    is_base_lending_rate BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_floating_rates_periods (
    id BIGSERIAL PRIMARY KEY,
    floating_rates_id BIGINT NOT NULL REFERENCES m_floating_rates (id) ON DELETE CASCADE,
    from_date DATE NOT NULL,
    interest_rate NUMERIC(19, 6) NOT NULL,
    is_differential_to_base_lending_rate BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS m_payment_type (
    id SERIAL PRIMARY KEY,
    value VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(500),
    is_cash_payment BOOLEAN NOT NULL DEFAULT FALSE,
    order_position INT NOT NULL DEFAULT 0,
    is_system_defined BOOLEAN NOT NULL DEFAULT FALSE,
    code_name VARCHAR(100)
);

CREATE INDEX IF NOT EXISTS m_charge_active_idx ON m_charge (is_deleted, is_active);
CREATE INDEX IF NOT EXISTS m_tax_group_mappings_group_idx ON m_tax_group_mappings (tax_group_id);
CREATE INDEX IF NOT EXISTS m_floating_rates_periods_rate_idx ON m_floating_rates_periods (floating_rates_id, from_date);
