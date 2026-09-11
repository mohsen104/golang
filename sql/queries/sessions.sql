-- name: CreateSession :one
INSERT INTO sessions (
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, now(), now())
RETURNING
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at;

-- name: GetSessionByRefreshTokenHash :one
SELECT
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at
FROM sessions
WHERE refresh_token_hash = $1;

-- name: RevokeSession :one
UPDATE sessions
SET
    revoked_at = now(),
    updated_at = now()
WHERE id = $1
  AND revoked_at IS NULL
RETURNING
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at;

-- name: MarkSessionReplaced :one
UPDATE sessions
SET
    revoked_at = coalesce(revoked_at, now()),
    replaced_by = $2,
    updated_at = now()
WHERE id = $1
RETURNING
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at;

-- name: RevokeAllUserSessions :execrows
UPDATE sessions
SET
    revoked_at = now(),
    updated_at = now()
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: GetSessionByID :one
SELECT
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at
FROM sessions
WHERE id = $1;

-- name: ListSessionsByUserID :many
SELECT
    id,
    user_id,
    refresh_token_hash,
    user_agent,
    ip_address,
    expires_at,
    revoked_at,
    replaced_by,
    created_at,
    updated_at
FROM sessions
WHERE user_id = $1
ORDER BY created_at DESC;
