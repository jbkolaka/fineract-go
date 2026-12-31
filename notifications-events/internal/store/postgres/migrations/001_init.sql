-- Translation of Apache Fineract notifications, external event outbox, documents, SMS, credit bureau, and interoperation schema.

CREATE TABLE IF NOT EXISTS notification_generator (
    id BIGSERIAL PRIMARY KEY,
    object_type VARCHAR(100) NOT NULL,
    object_identifier BIGINT NOT NULL,
    action VARCHAR(100) NOT NULL,
    actor BIGINT,
    is_system_generated BOOLEAN NOT NULL DEFAULT FALSE,
    notification_content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notification_mapper (
    id BIGSERIAL PRIMARY KEY,
    notification_id BIGINT NOT NULL REFERENCES notification_generator (id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS notification_mapper_user_idx ON notification_mapper (user_id, is_read);

CREATE TABLE IF NOT EXISTS m_external_event_configuration (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(100) NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS m_external_event (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(100) NOT NULL,
    category VARCHAR(100) NOT NULL,
    schema VARCHAR(150) NOT NULL,
    data BYTEA NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'QUEUED',
    idempotency_key VARCHAR(128) NOT NULL UNIQUE,
    retry_count INT NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at TIMESTAMPTZ,
    aggregate_root_id BIGINT
);

CREATE INDEX IF NOT EXISTS m_external_event_status_idx ON m_external_event (status, next_retry_at);

CREATE TABLE IF NOT EXISTS m_document (
    id BIGSERIAL PRIMARY KEY,
    parent_entity_type VARCHAR(50) NOT NULL,
    parent_entity_id BIGINT NOT NULL,
    name VARCHAR(250) NOT NULL,
    file_name VARCHAR(250) NOT NULL,
    size BIGINT NOT NULL,
    type VARCHAR(250) NOT NULL,
    description VARCHAR(500),
    location VARCHAR(500) NOT NULL,
    storage_type_enum SMALLINT NOT NULL DEFAULT 1,
    sha256 VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_document_parent_idx ON m_document (parent_entity_type, parent_entity_id);

CREATE TABLE IF NOT EXISTS sms_messages_outbound (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT,
    client_id BIGINT,
    staff_id BIGINT,
    status_enum INT NOT NULL DEFAULT 100,
    mobile_no VARCHAR(50) NOT NULL,
    message VARCHAR(1000) NOT NULL,
    external_id VARCHAR(100),
    submittedon_date DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS m_creditbureau (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    product VARCHAR(100) NOT NULL,
    country VARCHAR(100) NOT NULL,
    implementation_key VARCHAR(100) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS interop_identifier (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL,
    type VARCHAR(32) NOT NULL,
    a_value VARCHAR(128) NOT NULL,
    sub_value_or_type VARCHAR(128),
    created_by VARCHAR(100),
    created_on TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (type, a_value)
);
