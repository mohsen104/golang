-- name: AssignRolePermission :one
INSERT INTO role_permissions (role_id, permission_id, created_at)
VALUES ($1, $2, now())
RETURNING role_id, permission_id, created_at;

-- name: RevokeRolePermission :execrows
DELETE FROM role_permissions
WHERE role_id = $1 AND permission_id = $2;

-- name: GetRolePermission :one
SELECT role_id, permission_id, created_at
FROM role_permissions
WHERE role_id = $1 AND permission_id = $2;
