-- name: AssignUserRole :one
INSERT INTO user_roles (user_id, role_id, created_at)
VALUES ($1, $2, now())
RETURNING user_id, role_id, created_at;

-- name: RevokeUserRole :execrows
DELETE FROM user_roles
WHERE user_id = $1 AND role_id = $2;

-- name: GetUserRole :one
SELECT user_id, role_id, created_at
FROM user_roles
WHERE user_id = $1 AND role_id = $2;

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

-- name: UserHasPermission :one
SELECT EXISTS (
    SELECT 1
    FROM user_roles ur
    INNER JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
    INNER JOIN role_permissions rp ON rp.role_id = r.id
    INNER JOIN permissions p ON p.id = rp.permission_id AND p.deleted_at IS NULL
    WHERE ur.user_id = $1
      AND p.key = $2
) AS has_permission;
