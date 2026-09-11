-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
RETURNING id, email, password_hash, created_at, updated_at, deleted_at;

-- name: GetUserByID :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL;

-- name: UpdateUser :one
UPDATE users
SET
    email = coalesce(sqlc.narg(email), email),
    password_hash = coalesce(sqlc.narg(password_hash), password_hash),
    updated_at = now()
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING id, email, password_hash, created_at, updated_at, deleted_at;

-- name: SoftDeleteUser :execrows
UPDATE users
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CountUsers :one
SELECT count(*)
FROM users
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR email ILIKE '%' || sqlc.narg(search)::text || '%'
    );

-- name: ListUsersByCreatedAt :many
SELECT id, email, password_hash, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR email ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN created_at END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ListUsersByEmail :many
SELECT id, email, password_hash, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR email ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN email END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN email END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
