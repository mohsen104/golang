CREATE TABLE IF NOT EXISTS provinces (
    id UUID PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    code VARCHAR(10) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_provinces_title
    ON provinces (title)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_provinces_code
    ON provinces (code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_provinces_deleted_at ON provinces (deleted_at);
