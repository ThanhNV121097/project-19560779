CREATE TABLE sessions (
  id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
  account_id uuid        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT,
  token_hash bytea       NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_sessions_token_hash UNIQUE (token_hash),
  CONSTRAINT ck_sessions_token_hash_length CHECK (octet_length(token_hash) = 32),
  CONSTRAINT ck_sessions_expiry_after_creation CHECK (expires_at > created_at)
);

CREATE INDEX idx_sessions_account_id ON sessions (account_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);
