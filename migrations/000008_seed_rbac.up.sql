-- Seed all application permission keys and a superuser role that holds them.
-- No user is auto-assigned; grant via: INSERT INTO user_roles (user_id, role_id) VALUES (...);

INSERT INTO permissions (id, key, description, created_at, updated_at) VALUES
    ('018f1000-0000-7000-8000-000000000001', 'users.read', 'List and view users', now(), now()),
    ('018f1000-0000-7000-8000-000000000002', 'users.create', 'Create users', now(), now()),
    ('018f1000-0000-7000-8000-000000000003', 'users.update', 'Update users', now(), now()),
    ('018f1000-0000-7000-8000-000000000004', 'users.delete', 'Delete users', now(), now()),
    ('018f1000-0000-7000-8000-000000000005', 'users.assign_role', 'Assign roles to users', now(), now()),
    ('018f1000-0000-7000-8000-000000000006', 'users.revoke_role', 'Revoke roles from users', now(), now()),
    ('018f1000-0000-7000-8000-000000000007', 'roles.read', 'List and view roles', now(), now()),
    ('018f1000-0000-7000-8000-000000000008', 'roles.create', 'Create roles', now(), now()),
    ('018f1000-0000-7000-8000-000000000009', 'roles.update', 'Update roles', now(), now()),
    ('018f1000-0000-7000-8000-00000000000a', 'roles.delete', 'Delete roles', now(), now()),
    ('018f1000-0000-7000-8000-00000000000b', 'roles.assign_permission', 'Assign permissions to roles', now(), now()),
    ('018f1000-0000-7000-8000-00000000000c', 'roles.revoke_permission', 'Revoke permissions from roles', now(), now()),
    ('018f1000-0000-7000-8000-00000000000d', 'permissions.read', 'List and view permissions', now(), now()),
    ('018f1000-0000-7000-8000-00000000000e', 'permissions.create', 'Create permissions', now(), now()),
    ('018f1000-0000-7000-8000-00000000000f', 'permissions.update', 'Update permissions', now(), now()),
    ('018f1000-0000-7000-8000-000000000010', 'permissions.delete', 'Delete permissions', now(), now())
ON CONFLICT DO NOTHING;

INSERT INTO roles (id, name, description, created_at, updated_at) VALUES
    ('018f1000-0000-7000-8000-000000000100', 'superuser', 'Full access to all permissions', now(), now())
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id, created_at)
SELECT '018f1000-0000-7000-8000-000000000100', id, now()
FROM permissions
WHERE deleted_at IS NULL
ON CONFLICT DO NOTHING;
