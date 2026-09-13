CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY,
    key VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_permissions_key
    ON permissions (key)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_permissions_deleted_at ON permissions (deleted_at);
