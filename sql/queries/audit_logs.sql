-- name: CreateAuditLog :one
INSERT INTO audit_logs (
    id,
    actor_id,
    action,
    resource,
    resource_id,
    status,
    ip_address,
    user_agent,
    request_id,
    metadata,
    created_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now()
)
RETURNING
    id,
    actor_id,
    action,
    resource,
    resource_id,
    status,
    ip_address,
    user_agent,
    request_id,
    metadata,
    created_at;

-- name: GetAuditLogByID :one
SELECT
    id,
    actor_id,
    action,
    resource,
    resource_id,
    status,
    ip_address,
    user_agent,
    request_id,
    metadata,
    created_at
FROM audit_logs
WHERE id = $1;

-- name: CountAuditLogs :one
SELECT count(*)
FROM audit_logs
WHERE
    (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id))
    AND (sqlc.narg(action)::text IS NULL OR action = sqlc.narg(action))
    AND (sqlc.narg(resource)::text IS NULL OR resource = sqlc.narg(resource))
    AND (sqlc.narg(resource_id)::uuid IS NULL OR resource_id = sqlc.narg(resource_id))
    AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
    AND (sqlc.narg(created_from)::timestamptz IS NULL OR created_at >= sqlc.narg(created_from))
    AND (sqlc.narg(created_to)::timestamptz IS NULL OR created_at <= sqlc.narg(created_to));

-- name: ListAuditLogsByCreatedAt :many
SELECT
    id,
    actor_id,
    action,
    resource,
    resource_id,
    status,
    ip_address,
    user_agent,
    request_id,
    metadata,
    created_at
FROM audit_logs
WHERE
    (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id))
    AND (sqlc.narg(action)::text IS NULL OR action = sqlc.narg(action))
    AND (sqlc.narg(resource)::text IS NULL OR resource = sqlc.narg(resource))
    AND (sqlc.narg(resource_id)::uuid IS NULL OR resource_id = sqlc.narg(resource_id))
    AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
    AND (sqlc.narg(created_from)::timestamptz IS NULL OR created_at >= sqlc.narg(created_from))
    AND (sqlc.narg(created_to)::timestamptz IS NULL OR created_at <= sqlc.narg(created_to))
ORDER BY
    CASE WHEN sqlc.arg(sort_dir)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort_dir)::text = 'desc' THEN created_at END DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);
