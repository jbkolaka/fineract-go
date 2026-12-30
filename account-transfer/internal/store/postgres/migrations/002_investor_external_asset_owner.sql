-- Translation of Apache Fineract m_external_asset_owner_journal_entry_mapping (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_journal_entry_mapping (
    id BIGSERIAL PRIMARY KEY,
    journal_entry_id bigint NOT NULL,
    owner_id bigint NOT NULL,
    created_by bigint,
    created_on_utc TIMESTAMPTZ,
    last_modified_by bigint,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_loan_attribute (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_loan_attribute (
    id BIGSERIAL PRIMARY KEY,
    snapshot_id BIGINT NOT NULL,
    attribute_key VARCHAR(255) NOT NULL,
    attribute_value VARCHAR(2000) NOT NULL,
    created_by BIGINT,
    created_on_utc TIMESTAMPTZ,
    last_modified_by BIGINT,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_loan_attribute_snapshot (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_loan_attribute_snapshot (
    id BIGSERIAL PRIMARY KEY,
    loan_id BIGINT NOT NULL UNIQUE,
    external_asset_owner_transfer_id BIGINT NOT NULL,
    created_by BIGINT,
    created_on_utc TIMESTAMPTZ,
    last_modified_by BIGINT,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_loan_product_configurable_attributes (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_loan_product_configurable_attributes (
    id BIGSERIAL PRIMARY KEY,
    loan_product_id BIGINT NOT NULL,
    attribute_key VARCHAR(255) NOT NULL,
    attribute_value VARCHAR(255) NOT NULL,
    created_by BIGINT,
    created_on_utc TIMESTAMPTZ,
    last_modified_by BIGINT,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_transfer_details (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_transfer_details (
    id BIGSERIAL PRIMARY KEY,
    asset_owner_transfer_id BIGINT NOT NULL UNIQUE,
    total_outstanding_derived DECIMAL(19, 6) NOT NULL,
    principal_outstanding_derived DECIMAL(19, 6) NOT NULL,
    interest_outstanding_derived DECIMAL(19, 6) NOT NULL,
    fee_charges_outstanding_derived DECIMAL(19, 6) NOT NULL,
    penalty_charges_outstanding_derived DECIMAL(19, 6) NOT NULL,
    total_overpaid_derived DECIMAL(19, 6) NOT NULL,
    created_by BIGINT,
    created_on_utc TIMESTAMPTZ,
    last_modified_by BIGINT,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_transfer_journal_entry_mapping (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_transfer_journal_entry_mapping (
    id BIGSERIAL PRIMARY KEY,
    journal_entry_id bigint NOT NULL,
    owner_transfer_id bigint NOT NULL,
    created_by bigint,
    created_on_utc TIMESTAMPTZ,
    last_modified_by bigint,
    last_modified_on_utc TIMESTAMPTZ
);

-- Translation of Apache Fineract m_external_asset_owner_transfer_loan_mapping (extracted from Liquibase changelogs).
CREATE TABLE IF NOT EXISTS m_external_asset_owner_transfer_loan_mapping (
    id BIGSERIAL PRIMARY KEY,
    loan_id bigint NOT NULL,
    owner_transfer_id bigint,
    created_by bigint,
    created_on_utc TIMESTAMPTZ,
    last_modified_by bigint,
    last_modified_on_utc TIMESTAMPTZ
);
