-- Wave 1: Two-factor authentication (TOTP) and opaque refresh-token revocation tables.

CREATE TABLE IF NOT EXISTS m_appuser_twofactor (
    user_id BIGINT PRIMARY KEY REFERENCES m_appuser (id) ON DELETE CASCADE,
    secret VARCHAR(128) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    verified_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS m_appuser_refresh_token (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES m_appuser (id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS m_appuser_refresh_token_user_idx ON m_appuser_refresh_token (user_id);

CREATE TABLE IF NOT EXISTS twofactor_configuration (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(40) NOT NULL UNIQUE,
    value VARCHAR(1024)
);

INSERT INTO twofactor_configuration (name, value) VALUES
    ('otp-delivery-email-enable', 'false'),
    ('otp-delivery-sms-enable', 'false'),
    ('otp-token-live-time', '300'),
    ('otp-token-length', '6')
ON CONFLICT (name) DO NOTHING;
