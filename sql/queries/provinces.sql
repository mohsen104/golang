-- name: CreateProvince :one
INSERT INTO provinces (id, title, code, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
RETURNING id, title, code, created_at, updated_at, deleted_at;

-- name: GetProvinceByID :one
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetProvinceByTitle :one
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE title = $1 AND deleted_at IS NULL;

-- name: GetProvinceByCode :one
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE code = $1 AND deleted_at IS NULL;

-- name: UpdateProvince :one
UPDATE provinces
SET
    title = coalesce(sqlc.narg(title), title),
    code = coalesce(sqlc.narg(code), code),
    updated_at = now()
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING id, title, code, created_at, updated_at, deleted_at;

-- name: SoftDeleteProvince :execrows
UPDATE provinces
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CountProvinces :one
SELECT count(*)
FROM provinces
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR title ILIKE '%' || sqlc.narg(search)::text || '%'
        OR code ILIKE '%' || sqlc.narg(search)::text || '%'
    );

-- name: ListProvincesByCreatedAt :many
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR title ILIKE '%' || sqlc.narg(search)::text || '%'
        OR code ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN created_at END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ListProvincesByTitle :many
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR title ILIKE '%' || sqlc.narg(search)::text || '%'
        OR code ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN title END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN title END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: ListProvincesByCode :many
SELECT id, title, code, created_at, updated_at, deleted_at
FROM provinces
WHERE deleted_at IS NULL
    AND (
        sqlc.narg(search)::text IS NULL
        OR title ILIKE '%' || sqlc.narg(search)::text || '%'
        OR code ILIKE '%' || sqlc.narg(search)::text || '%'
    )
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN code END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN code END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
