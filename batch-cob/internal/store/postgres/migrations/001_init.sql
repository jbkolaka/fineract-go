-- Translation of Apache Fineract command, maker-checker audit, COB lock, scheduler job, and batch execution schema.

CREATE TABLE IF NOT EXISTS m_command (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key VARCHAR(128) NOT NULL UNIQUE,
    command_name VARCHAR(128) NOT NULL,
    request_payload TEXT NOT NULL,
    response_payload TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_portfolio_command_source (
    id BIGSERIAL PRIMARY KEY,
    action_name VARCHAR(50) NOT NULL,
    entity_name VARCHAR(50) NOT NULL,
    office_id BIGINT,
    client_id BIGINT,
    loan_id BIGINT,
    savings_account_id BIGINT,
    api_get_url VARCHAR(200),
    resource_id BIGINT,
    command_as_json TEXT NOT NULL,
    maker_id BIGINT NOT NULL,
    made_on_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    checker_id BIGINT,
    checked_on_date TIMESTAMPTZ,
    processing_result_enum SMALLINT NOT NULL DEFAULT 1,
    status VARCHAR(32) NOT NULL DEFAULT 'AWAITING_APPROVAL'
);

CREATE INDEX IF NOT EXISTS m_portfolio_cmd_src_status_idx ON m_portfolio_command_source (processing_result_enum, made_on_date);

CREATE TABLE IF NOT EXISTS m_loan_account_locks (
    loan_id BIGINT PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    lock_owner VARCHAR(50) NOT NULL,
    lock_placed_on TIMESTAMPTZ NOT NULL DEFAULT now(),
    error TEXT,
    stacktrace TEXT,
    lock_placed_on_cob_business_date DATE
);

CREATE TABLE IF NOT EXISTS batch_business_step (
    id BIGSERIAL PRIMARY KEY,
    job_name VARCHAR(100) NOT NULL,
    step_name VARCHAR(150) NOT NULL,
    step_order INT NOT NULL,
    UNIQUE (job_name, step_name)
);

CREATE TABLE IF NOT EXISTS job (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    display_name VARCHAR(150) NOT NULL,
    cron_expression VARCHAR(50) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_currently_running BOOLEAN NOT NULL DEFAULT FALSE,
    last_run_time TIMESTAMPTZ,
    next_run_time TIMESTAMPTZ,
    initializing_errorlog TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS job_run_history (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES job (id) ON DELETE CASCADE,
    version BIGINT NOT NULL DEFAULT 1,
    start_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    end_time TIMESTAMPTZ,
    status VARCHAR(32) NOT NULL,
    error_message TEXT,
    trigger_type VARCHAR(32) NOT NULL DEFAULT 'MANUAL'
);

CREATE TABLE IF NOT EXISTS m_import_document (
    id BIGSERIAL PRIMARY KEY,
    entity_type INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    total_records INT NOT NULL DEFAULT 0,
    success_count INT NOT NULL DEFAULT 0,
    failure_count INT NOT NULL DEFAULT 0,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    import_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    end_time TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS m_batch_execution (
    id BIGSERIAL PRIMARY KEY,
    enclosing_transaction BOOLEAN NOT NULL DEFAULT FALSE,
    total_requests INT NOT NULL,
    succeeded_requests INT NOT NULL DEFAULT 0,
    failed_requests INT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
