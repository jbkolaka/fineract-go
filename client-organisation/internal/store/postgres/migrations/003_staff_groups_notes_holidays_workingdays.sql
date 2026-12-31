-- Wave 1: Working days, holidays, groups/centers, group membership, notes, and client KYC identifiers.

CREATE TABLE IF NOT EXISTS m_working_days (
    id BIGSERIAL PRIMARY KEY,
    recurrence VARCHAR(100) NOT NULL DEFAULT 'FREQ=WEEKLY;INTERVAL=1;BYDAY=MO,TU,WE,TH,FR',
    repayment_rescheduling_enum SMALLINT NOT NULL DEFAULT 2,
    extend_term_daily_repayments BOOLEAN NOT NULL DEFAULT FALSE,
    extend_term_holiday_repayment BOOLEAN NOT NULL DEFAULT FALSE
);

INSERT INTO m_working_days (id, recurrence, repayment_rescheduling_enum)
VALUES (1, 'FREQ=WEEKLY;INTERVAL=1;BYDAY=MO,TU,WE,TH,FR', 2)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS m_holiday (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    repayments_rescheduled_to DATE,
    status_enum INT NOT NULL DEFAULT 100,
    rescheduling_type INT NOT NULL DEFAULT 2,
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    description VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS m_holiday_office (
    holiday_id BIGINT NOT NULL REFERENCES m_holiday (id) ON DELETE CASCADE,
    office_id BIGINT NOT NULL REFERENCES m_office (id) ON DELETE CASCADE,
    PRIMARY KEY (holiday_id, office_id)
);

CREATE TABLE IF NOT EXISTS m_group (
    id BIGSERIAL PRIMARY KEY,
    external_id VARCHAR(100) UNIQUE,
    status_enum INT NOT NULL DEFAULT 100,
    activation_date DATE,
    office_id BIGINT NOT NULL REFERENCES m_office (id),
    staff_id BIGINT REFERENCES m_staff (id),
    parent_id BIGINT REFERENCES m_group (id),
    level_id INT NOT NULL DEFAULT 2,
    display_name VARCHAR(100) NOT NULL,
    hierarchy VARCHAR(100),
    closure_reason_cv_id INT REFERENCES m_code_value (id),
    closedon_date DATE,
    submittedon_date DATE,
    account_no VARCHAR(20) UNIQUE,
    CONSTRAINT m_group_office_name_uniq UNIQUE (office_id, display_name)
);

CREATE INDEX IF NOT EXISTS m_group_office_id_idx ON m_group (office_id);
CREATE INDEX IF NOT EXISTS m_group_hierarchy_idx ON m_group (hierarchy);

CREATE TABLE IF NOT EXISTS m_group_client (
    group_id BIGINT NOT NULL REFERENCES m_group (id) ON DELETE CASCADE,
    client_id BIGINT NOT NULL REFERENCES m_client (id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, client_id)
);

CREATE TABLE IF NOT EXISTS m_client_identifier (
    id BIGSERIAL PRIMARY KEY,
    client_id BIGINT NOT NULL REFERENCES m_client (id) ON DELETE CASCADE,
    document_type_id INT NOT NULL REFERENCES m_code_value (id),
    document_key VARCHAR(50) NOT NULL,
    description VARCHAR(500),
    status INT NOT NULL DEFAULT 200,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT m_client_identifier_doc_uniq UNIQUE (document_type_id, document_key)
);

CREATE INDEX IF NOT EXISTS m_client_identifier_client_idx ON m_client_identifier (client_id);

CREATE TABLE IF NOT EXISTS m_note (
    id BIGSERIAL PRIMARY KEY,
    client_id BIGINT REFERENCES m_client (id) ON DELETE CASCADE,
    group_id BIGINT REFERENCES m_group (id) ON DELETE CASCADE,
    office_id BIGINT REFERENCES m_office (id) ON DELETE CASCADE,
    note_type_enum SMALLINT NOT NULL DEFAULT 100,
    note VARCHAR(1000) NOT NULL,
    created_by_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_note_client_idx ON m_note (client_id);
CREATE INDEX IF NOT EXISTS m_note_group_idx ON m_note (group_id);
