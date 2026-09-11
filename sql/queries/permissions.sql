-- name: CreatePermission :one
INSERT INTO permissions (id, key, description, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
RETURNING id, key, description, created_at, updated_at, deleted_at;

-- name: GetPermissionByID :one
SELECT id, key, description, created_at, updated_at, deleted_at
FROM permissions
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetPermissionByKey :one
SELECT id, key, description, created_at, updated_at, deleted_at
FROM permissions
WHERE key = $1 AND deleted_at IS NULL;

-- name: UpdatePermission :one
UPDATE permissions
SET
    key = coalesce(sqlc.narg(key), key),
    description = coalesce(sqlc.narg(description), description),
    updated_at = now()
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING id, key, description, created_at, updated_at, deleted_at;

-- name: SoftDeletePermission :execrows
UPDATE permissions
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CountPermissions :one
SELECT count(*)
FROM permissions
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR key ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    );

-- name: ListPermissionsByCreatedAt :many
SELECT id, key, description, created_at, updated_at, deleted_at
FROM permissions
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR key ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN created_at END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ListPermissionsByKey :many
SELECT id, key, description, created_at, updated_at, deleted_at
FROM permissions
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR key ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN key END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN key END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
