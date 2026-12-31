-- Translation of Apache Fineract's accounting schema.
-- Source: 0001_initial_schema.xml and JPA mappings in GLAccount.java,
-- JournalEntry.java, GLClosure.java, FinancialActivityAccount.java,
-- AccountingRule.java and AccountingTagRule.java.

CREATE TABLE IF NOT EXISTS m_office (
    id BIGSERIAL PRIMARY KEY,
    parent_id BIGINT REFERENCES m_office (id),
    hierarchy VARCHAR(100),
    external_id VARCHAR(100) UNIQUE,
    name VARCHAR(100) NOT NULL UNIQUE,
    opening_date DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS m_appuser (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(100),
    office_id BIGINT REFERENCES m_office (id)
);

CREATE TABLE IF NOT EXISTS m_currency (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(3) NOT NULL UNIQUE,
    decimal_places SMALLINT NOT NULL,
    currency_multiplesof SMALLINT,
    display_symbol VARCHAR(10),
    name VARCHAR(50) NOT NULL,
    internationalized_name_code VARCHAR(50) NOT NULL
);

CREATE TABLE IF NOT EXISTS m_code (
    id SERIAL PRIMARY KEY,
    code_name VARCHAR(100) UNIQUE,
    is_system_defined BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS m_code_value (
    id SERIAL PRIMARY KEY,
    code_id INT NOT NULL REFERENCES m_code (id),
    code_value VARCHAR(100),
    code_description VARCHAR(500),
    order_position INT NOT NULL DEFAULT 0,
    code_score INT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_mandatory BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT code_value UNIQUE (code_id, code_value)
);

CREATE TABLE IF NOT EXISTS m_payment_type (
    id SERIAL PRIMARY KEY,
    value VARCHAR(100),
    description VARCHAR(500),
    is_cash_payment BOOLEAN NOT NULL DEFAULT FALSE,
    order_position INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS m_payment_detail (
    id BIGSERIAL PRIMARY KEY,
    payment_type_id INT REFERENCES m_payment_type (id),
    account_number VARCHAR(100),
    check_number VARCHAR(100),
    receipt_number VARCHAR(100),
    bank_number VARCHAR(100),
    routing_code VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS acc_gl_account (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id BIGINT REFERENCES acc_gl_account (id),
    hierarchy VARCHAR(50),
    gl_code VARCHAR(45) NOT NULL,
    disabled BOOLEAN NOT NULL DEFAULT FALSE,
    manual_journal_entries_allowed BOOLEAN NOT NULL DEFAULT TRUE,
    account_usage SMALLINT NOT NULL DEFAULT 2,
    classification_enum SMALLINT NOT NULL,
    tag_id INT REFERENCES m_code_value (id),
    description VARCHAR(500),
    CONSTRAINT acc_gl_code UNIQUE (gl_code)
);

CREATE TABLE IF NOT EXISTS acc_gl_closure (
    id BIGSERIAL PRIMARY KEY,
    office_id BIGINT NOT NULL REFERENCES m_office (id),
    closing_date DATE NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    createdby_id BIGINT,
    lastmodifiedby_id BIGINT,
    created_date TIMESTAMPTZ,
    lastmodified_date TIMESTAMPTZ,
    comments VARCHAR(500),
    CONSTRAINT office_id_closing_date UNIQUE (office_id, closing_date)
);

CREATE TABLE IF NOT EXISTS acc_gl_journal_entry (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES acc_gl_account (id),
    office_id BIGINT NOT NULL REFERENCES m_office (id),
    reversal_id BIGINT REFERENCES acc_gl_journal_entry (id),
    currency_code VARCHAR(3) NOT NULL,
    transaction_id VARCHAR(50) NOT NULL,
    loan_transaction_id BIGINT,
    savings_transaction_id BIGINT,
    client_transaction_id BIGINT,
    share_transaction_id BIGINT,
    reversed BOOLEAN NOT NULL DEFAULT FALSE,
    ref_num VARCHAR(100),
    manual_entry BOOLEAN NOT NULL DEFAULT FALSE,
    entry_date DATE NOT NULL,
    type_enum SMALLINT NOT NULL,
    amount NUMERIC(19, 6) NOT NULL,
    description VARCHAR(500),
    entity_type_enum SMALLINT,
    entity_id BIGINT,
    created_by BIGINT,
    last_modified_by BIGINT,
    created_on_utc TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_modified_on_utc TIMESTAMPTZ NOT NULL DEFAULT now(),
    is_running_balance_calculated BOOLEAN NOT NULL DEFAULT FALSE,
    office_running_balance NUMERIC(19, 6) NOT NULL DEFAULT 0,
    organization_running_balance NUMERIC(19, 6) NOT NULL DEFAULT 0,
    payment_details_id BIGINT REFERENCES m_payment_detail (id),
    transaction_date DATE,
    submitted_on_date DATE NOT NULL DEFAULT CURRENT_DATE
);

CREATE TABLE IF NOT EXISTS acc_gl_financial_activity_account (
    id BIGSERIAL PRIMARY KEY,
    gl_account_id BIGINT NOT NULL REFERENCES acc_gl_account (id),
    financial_activity_type SMALLINT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS acc_accounting_rule (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(500),
    office_id BIGINT REFERENCES m_office (id),
    debit_account_id BIGINT REFERENCES acc_gl_account (id),
    allow_multiple_debits BOOLEAN NOT NULL DEFAULT FALSE,
    credit_account_id BIGINT REFERENCES acc_gl_account (id),
    allow_multiple_credits BOOLEAN NOT NULL DEFAULT FALSE,
    description VARCHAR(500),
    system_defined BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT accounting_rule_name_unique UNIQUE (name)
);

CREATE TABLE IF NOT EXISTS acc_rule_tags (
    id BIGSERIAL PRIMARY KEY,
    acc_rule_id BIGINT NOT NULL REFERENCES acc_accounting_rule (id) ON DELETE CASCADE,
    tag_id INT NOT NULL REFERENCES m_code_value (id),
    acc_type_enum SMALLINT NOT NULL,
    CONSTRAINT "UNIQUE_ACCOUNT_RULE_TAGS" UNIQUE (acc_rule_id, tag_id, acc_type_enum)
);

CREATE TABLE IF NOT EXISTS acc_product_mapping (
    id BIGSERIAL PRIMARY KEY,
    gl_account_id BIGINT REFERENCES acc_gl_account (id),
    product_id BIGINT,
    product_type SMALLINT,
    payment_type INT,
    charge_id BIGINT,
    financial_account_type SMALLINT,
    classification_id BIGINT,
    charge_off_reason_id BIGINT
);

INSERT INTO m_currency (code, decimal_places, currency_multiplesof, display_symbol, name, internationalized_name_code) VALUES
    ('USD', 2, NULL, '$', 'US Dollar', 'currency.USD'),
    ('EUR', 2, NULL, '€', 'Euro', 'currency.EUR'),
    ('GBP', 2, NULL, '£', 'Pound Sterling', 'currency.GBP'),
    ('KES', 2, NULL, 'KSh', 'Kenyan Shilling', 'currency.KES'),
    ('TZS', 2, NULL, 'TSh', 'Tanzanian Shilling', 'currency.TZS'),
    ('NGN', 2, NULL, '₦', 'Nigerian Naira', 'currency.NGN'),
    ('ZAR', 2, NULL, 'R', 'South African Rand', 'currency.ZAR')
ON CONFLICT (code) DO NOTHING;

INSERT INTO m_code (id, code_name, is_system_defined) VALUES
    (7, 'AssetAccountTags', TRUE),
    (8, 'LiabilityAccountTags', TRUE),
    (9, 'EquityAccountTags', TRUE),
    (10, 'IncomeAccountTags', TRUE),
    (11, 'ExpenseAccountTags', TRUE)
ON CONFLICT (code_name) DO NOTHING;

CREATE INDEX IF NOT EXISTS m_appuser_office_id_idx ON m_appuser (office_id);
CREATE INDEX IF NOT EXISTS acc_gl_account_parent_id_idx ON acc_gl_account (parent_id);
CREATE INDEX IF NOT EXISTS acc_gl_journal_entry_account_id_idx ON acc_gl_journal_entry (account_id);
CREATE INDEX IF NOT EXISTS acc_gl_journal_entry_office_id_idx ON acc_gl_journal_entry (office_id);
CREATE INDEX IF NOT EXISTS acc_gl_journal_entry_transaction_id_idx ON acc_gl_journal_entry (transaction_id);
CREATE INDEX IF NOT EXISTS acc_gl_journal_entry_submitted_on_date_idx ON acc_gl_journal_entry (submitted_on_date);
CREATE INDEX IF NOT EXISTS transaction_date_index ON acc_gl_journal_entry (entry_date);
CREATE INDEX IF NOT EXISTS acc_gl_closure_office_id_idx ON acc_gl_closure (office_id);
CREATE INDEX IF NOT EXISTS acc_product_mapping_gl_account_id_idx ON acc_product_mapping (gl_account_id);
