-- name: CreateRole :one
INSERT INTO roles (id, name, description, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
RETURNING id, name, description, created_at, updated_at, deleted_at;

-- name: GetRoleByID :one
SELECT id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetRoleByName :one
SELECT id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE name = $1 AND deleted_at IS NULL;

-- name: UpdateRole :one
UPDATE roles
SET
    name = coalesce(sqlc.narg(name), name),
    description = coalesce(sqlc.narg(description), description),
    updated_at = now()
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING id, name, description, created_at, updated_at, deleted_at;

-- name: SoftDeleteRole :execrows
UPDATE roles
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CountRoles :one
SELECT count(*)
FROM roles
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR name ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    );

-- name: ListRolesByCreatedAt :many
SELECT id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR name ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN created_at END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ListRolesByName :many
SELECT id, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR name ILIKE '%' || sqlc.narg(search)::text || '%'
        OR description ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN name END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN name END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
