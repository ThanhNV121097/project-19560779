-- The one late rule. No row here: the backend inserts it at start (internal/demo EnsureRules).
CREATE TABLE settings (
    id            text        PRIMARY KEY DEFAULT 'rules',
    grace_minutes integer     NOT NULL DEFAULT 10,
    day_cutoff    time        NOT NULL DEFAULT '18:00',
    order_intake  text        NOT NULL DEFAULT 'Typed in by the manager',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_settings_single_row CHECK (id = 'rules'),
    CONSTRAINT ck_settings_grace_range CHECK (grace_minutes BETWEEN 0 AND 240),
    CONSTRAINT ck_settings_intake_length CHECK (char_length(order_intake) <= 80)
);

CREATE TRIGGER trg_settings_updated_at BEFORE UPDATE ON settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
