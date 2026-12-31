-- Wave 2: Provisioning entries and criteria tables.

CREATE TABLE IF NOT EXISTS m_provisioning_criteria (
    id BIGSERIAL PRIMARY KEY,
    criteria_name VARCHAR(200) NOT NULL UNIQUE,
    createdby_id BIGINT,
    created_date TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_provisioning_entry (
    id BIGSERIAL PRIMARY KEY,
    journal_entry_created BOOLEAN NOT NULL DEFAULT FALSE,
    provisioning_date DATE NOT NULL,
    createdby_id BIGINT,
    created_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    lastmodifiedby_id BIGINT,
    lastmodified_date TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS m_loanproduct_provisioning_entry (
    id BIGSERIAL PRIMARY KEY,
    history_id BIGINT NOT NULL REFERENCES m_provisioning_entry (id) ON DELETE CASCADE,
    criteria_id BIGINT REFERENCES m_provisioning_criteria (id),
    currency_code VARCHAR(3) NOT NULL,
    office_id BIGINT NOT NULL REFERENCES m_office (id),
    product_id BIGINT NOT NULL,
    category_id BIGINT NOT NULL,
    overdue_in_days BIGINT NOT NULL DEFAULT 0,
    reserved_amount NUMERIC(19, 6) NOT NULL DEFAULT 0,
    liability_account BIGINT REFERENCES acc_gl_account (id),
    expense_account BIGINT REFERENCES acc_gl_account (id)
);
