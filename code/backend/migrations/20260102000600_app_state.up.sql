-- Remembers that first-start demo data was loaded, so a restart after "Clear all data" does not bring it back.
CREATE TABLE app_state (
    key        text        PRIMARY KEY,
    value      text        NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_app_state_key_length CHECK (char_length(key) BETWEEN 1 AND 60)
);
