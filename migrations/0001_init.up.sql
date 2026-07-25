-- 0001_init.sql
--
-- Sentinel migration. Establishes a pigskin_meta table so the migration
-- runner and schema_migrations infrastructure are exercised end-to-end
-- before real aggregate schemas land in 0002_planning (Phase 3).

CREATE TABLE pigskin_meta (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO pigskin_meta (key, value)
VALUES ('schema_version', 'v0.1.0-init');
