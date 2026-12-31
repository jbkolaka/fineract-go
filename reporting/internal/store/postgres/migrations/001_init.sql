-- Translation of Apache Fineract reporting, ad-hoc query, template, datatable registry, and SPM survey schema.

CREATE TABLE IF NOT EXISTS stretchy_report (
    id BIGSERIAL PRIMARY KEY,
    report_name VARCHAR(100) NOT NULL UNIQUE,
    report_type VARCHAR(20) NOT NULL,
    report_subtype VARCHAR(20),
    report_category VARCHAR(45),
    report_sql TEXT,
    description VARCHAR(500),
    core_report BOOLEAN NOT NULL DEFAULT FALSE,
    use_report BOOLEAN NOT NULL DEFAULT TRUE,
    self_service_user_report BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS stretchy_parameter (
    id BIGSERIAL PRIMARY KEY,
    parameter_name VARCHAR(45) NOT NULL UNIQUE,
    parameter_variable VARCHAR(45),
    parameter_label VARCHAR(45) NOT NULL,
    parameter_displaytype VARCHAR(45) NOT NULL,
    parameter_format_type VARCHAR(10) NOT NULL,
    parameter_default VARCHAR(45) NOT NULL,
    select_one VARCHAR(1),
    select_all VARCHAR(1),
    parameter_sql TEXT
);

CREATE TABLE IF NOT EXISTS stretchy_report_parameter (
    id BIGSERIAL PRIMARY KEY,
    report_id BIGINT NOT NULL REFERENCES stretchy_report (id) ON DELETE CASCADE,
    parameter_id BIGINT NOT NULL REFERENCES stretchy_parameter (id) ON DELETE CASCADE,
    report_parameter_name VARCHAR(45),
    UNIQUE (report_id, parameter_id)
);

CREATE TABLE IF NOT EXISTS m_adhoc (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    query VARCHAR(2000) NOT NULL,
    table_name VARCHAR(100) NOT NULL,
    table_fields VARCHAR(1000) NOT NULL,
    email VARCHAR(500),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    report_run_frequency_code INT,
    report_run_every INT,
    last_run TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_template (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    text TEXT NOT NULL,
    entity INT NOT NULL,
    type INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS x_registered_table (
    registered_table_name VARCHAR(50) PRIMARY KEY,
    application_table_name VARCHAR(50) NOT NULL,
    entity_subtype VARCHAR(50),
    category INT NOT NULL DEFAULT 100
);

CREATE TABLE IF NOT EXISTS m_entity_datatable_check (
    id BIGSERIAL PRIMARY KEY,
    application_table_name VARCHAR(200) NOT NULL,
    x_registered_table_name VARCHAR(50) NOT NULL REFERENCES x_registered_table (registered_table_name) ON DELETE CASCADE,
    status_enum INT NOT NULL,
    system_defined BOOLEAN NOT NULL DEFAULT FALSE,
    product_id BIGINT
);

CREATE TABLE IF NOT EXISTS m_surveys (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    country_code VARCHAR(10) NOT NULL,
    description VARCHAR(500),
    valid_from TIMESTAMPTZ NOT NULL,
    valid_to TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS m_survey_scorecards (
    id BIGSERIAL PRIMARY KEY,
    survey_id BIGINT NOT NULL REFERENCES m_surveys (id) ON DELETE CASCADE,
    client_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    total_score NUMERIC(19, 6) NOT NULL DEFAULT 0,
    created_on TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_survey_lookup_tables (
    id BIGSERIAL PRIMARY KEY,
    survey_id BIGINT NOT NULL REFERENCES m_surveys (id) ON DELETE CASCADE,
    a_key VARCHAR(255) NOT NULL,
    description VARCHAR(500),
    value_from INT NOT NULL,
    value_to INT NOT NULL,
    score NUMERIC(19, 6) NOT NULL
);

CREATE TABLE IF NOT EXISTS m_report_mailing_job (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(500),
    start_datetime TIMESTAMPTZ NOT NULL,
    recurrence VARCHAR(100),
    email_recipients VARCHAR(500) NOT NULL,
    email_subject VARCHAR(100) NOT NULL,
    email_message TEXT NOT NULL,
    stretchy_report_id BIGINT NOT NULL REFERENCES stretchy_report (id),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
