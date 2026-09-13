-- Seed audit_logs.read and attach it to the existing superuser role.

INSERT INTO permissions (id, key, description, created_at, updated_at) VALUES
    ('018f1000-0000-7000-8000-000000000011', 'audit_logs.read', 'List and view audit logs', now(), now())
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id, created_at)
VALUES (
    '018f1000-0000-7000-8000-000000000100',
    '018f1000-0000-7000-8000-000000000011',
    now()
)
ON CONFLICT DO NOTHING;
