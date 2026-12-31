<<<<<<< refs/heads/feature/site-data-from-the-database-be
-- Every person with a login, plus the made-up demo members who cannot sign in.
CREATE TABLE accounts (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text        NOT NULL,
    email         text        NOT NULL,
    role          text        NOT NULL DEFAULT 'driver',
    password_hash text,
    source        text        NOT NULL DEFAULT 'owner',
    position      bigint      GENERATED ALWAYS AS IDENTITY,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_accounts_name_length CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 60),
    CONSTRAINT ck_accounts_email_form CHECK (email = lower(btrim(email)) AND char_length(email) BETWEEN 3 AND 100),
    CONSTRAINT ck_accounts_role CHECK (role IN ('manager', 'driver')),
    CONSTRAINT ck_accounts_source CHECK (source IN ('owner', 'demo')),
    CONSTRAINT ck_accounts_demo_no_password CHECK (source = 'owner' OR password_hash IS NULL),
    CONSTRAINT ck_accounts_owner_has_password CHECK (source = 'demo' OR password_hash IS NOT NULL)
);

CREATE UNIQUE INDEX uq_accounts_email ON accounts (email);

CREATE TRIGGER trg_accounts_updated_at BEFORE UPDATE ON accounts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
=======
CREATE TABLE accounts (
  id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
  name          text        NOT NULL,
  email         text        NOT NULL,
  role          text        NOT NULL DEFAULT 'driver',
  password_hash text,
  source        text        NOT NULL DEFAULT 'owner',
  position      bigint      GENERATED ALWAYS AS IDENTITY,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_accounts_email UNIQUE (email),
  CONSTRAINT ck_accounts_name_length CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 60),
  CONSTRAINT ck_accounts_email_form CHECK (email = lower(btrim(email)) AND char_length(email) BETWEEN 3 AND 100),
  CONSTRAINT ck_accounts_role CHECK (role IN ('manager', 'driver')),
  CONSTRAINT ck_accounts_source CHECK (source IN ('owner', 'demo')),
  CONSTRAINT ck_accounts_demo_no_password CHECK (source = 'owner' OR password_hash IS NULL),
  CONSTRAINT ck_accounts_owner_has_password CHECK (source = 'demo' OR password_hash IS NOT NULL)
);

CREATE TRIGGER trg_accounts_updated_at
  BEFORE UPDATE ON accounts
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
>>>>>>> refs/heads/main
