-- name: UpsertUserTwoFactor :exec
INSERT INTO m_appuser_twofactor (user_id, secret, enabled, created_at, verified_at)
VALUES ($1, $2, FALSE, now(), NULL)
ON CONFLICT (user_id) DO UPDATE
SET secret = EXCLUDED.secret, enabled = FALSE, verified_at = NULL, created_at = now();

-- name: GetUserTwoFactor :one
SELECT user_id, secret, enabled, created_at, verified_at
FROM m_appuser_twofactor
WHERE user_id = $1;

-- name: EnableUserTwoFactor :exec
UPDATE m_appuser_twofactor
SET enabled = TRUE, verified_at = now()
WHERE user_id = $1;

-- name: DeleteUserTwoFactor :exec
DELETE FROM m_appuser_twofactor WHERE user_id = $1;

-- name: CreateRefreshToken :one
INSERT INTO m_appuser_refresh_token (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
FROM m_appuser_refresh_token
WHERE token_hash = $1;

-- name: RevokeRefreshToken :execrows
UPDATE m_appuser_refresh_token
SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAllUserRefreshTokens :exec
UPDATE m_appuser_refresh_token
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;
