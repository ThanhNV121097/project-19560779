<<<<<<< refs/heads/feature/site-data-from-the-database-be
-- One delivery stop. The API field `late` of an open order has no column: it is computed on read
-- by the board story from settings and the business clock, so a client can never write it.
-- delivered_late is the one stored verdict, written at the moment of delivery.
CREATE TABLE orders (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    code           text        NOT NULL,
    customer       text        NOT NULL,
    address        text        NOT NULL,
    driver_id      uuid        REFERENCES accounts (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    due_by         time,
    date           date        NOT NULL,
    status         text        NOT NULL DEFAULT 'waiting',
    delivered_at   timestamptz,
    delivered_late boolean     NOT NULL DEFAULT false,
    items          text        NOT NULL DEFAULT '',
    notes          text        NOT NULL DEFAULT '',
    source         text        NOT NULL DEFAULT 'owner',
    position       bigint      GENERATED ALWAYS AS IDENTITY,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_orders_code_form CHECK (code = btrim(code) AND char_length(code) BETWEEN 1 AND 12),
    CONSTRAINT ck_orders_customer_length CHECK (char_length(btrim(customer)) BETWEEN 1 AND 60),
    CONSTRAINT ck_orders_address_length CHECK (char_length(btrim(address)) BETWEEN 1 AND 120),
    CONSTRAINT ck_orders_items_length CHECK (char_length(items) <= 80),
    CONSTRAINT ck_orders_notes_length CHECK (char_length(notes) <= 200),
    CONSTRAINT ck_orders_source CHECK (source IN ('owner', 'demo')),
    CONSTRAINT ck_orders_status_consistent CHECK (
        (status = 'waiting'  AND driver_id IS NULL     AND delivered_at IS NULL)
        OR (status = 'assigned'  AND driver_id IS NOT NULL AND delivered_at IS NULL)
        OR (status = 'delivered' AND driver_id IS NOT NULL AND delivered_at IS NOT NULL)
    ),
    CONSTRAINT ck_orders_late_only_when_delivered CHECK (delivered_late = false OR status = 'delivered')
);

CREATE UNIQUE INDEX uq_orders_code ON orders (code);
=======
CREATE TABLE orders (
  id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
  code           text        NOT NULL,
  customer       text        NOT NULL,
  address        text        NOT NULL,
  driver_id      uuid        REFERENCES accounts (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
  due_by         time,
  date           date        NOT NULL,
  status         text        NOT NULL DEFAULT 'waiting',
  delivered_at   timestamptz,
  delivered_late boolean     NOT NULL DEFAULT false,
  items          text        NOT NULL DEFAULT '',
  notes          text        NOT NULL DEFAULT '',
  source         text        NOT NULL DEFAULT 'owner',
  position       bigint      GENERATED ALWAYS AS IDENTITY,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_orders_code UNIQUE (code),
  CONSTRAINT ck_orders_code_form CHECK (code = btrim(code) AND char_length(code) BETWEEN 1 AND 12),
  CONSTRAINT ck_orders_customer_length CHECK (char_length(btrim(customer)) BETWEEN 1 AND 60),
  CONSTRAINT ck_orders_address_length CHECK (char_length(btrim(address)) BETWEEN 1 AND 120),
  CONSTRAINT ck_orders_items_length CHECK (char_length(items) <= 80),
  CONSTRAINT ck_orders_notes_length CHECK (char_length(notes) <= 200),
  CONSTRAINT ck_orders_source CHECK (source IN ('owner', 'demo')),
  CONSTRAINT ck_orders_status_consistent CHECK (
    (status = 'waiting' AND driver_id IS NULL AND delivered_at IS NULL) OR
    (status = 'assigned' AND driver_id IS NOT NULL AND delivered_at IS NULL) OR
    (status = 'delivered' AND driver_id IS NOT NULL AND delivered_at IS NOT NULL)
  ),
  CONSTRAINT ck_orders_late_only_when_delivered CHECK (delivered_late = false OR status = 'delivered')
);

>>>>>>> refs/heads/main
CREATE INDEX idx_orders_date ON orders (date);
CREATE INDEX idx_orders_driver_id_date ON orders (driver_id, date);
CREATE INDEX idx_orders_open_date ON orders (date) WHERE status <> 'delivered';
CREATE INDEX idx_orders_delivered_at ON orders (delivered_at) WHERE delivered_at IS NOT NULL;
CREATE INDEX idx_orders_updated_at ON orders (updated_at DESC, id);

<<<<<<< refs/heads/feature/site-data-from-the-database-be
CREATE TRIGGER trg_orders_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
=======
CREATE TRIGGER trg_orders_updated_at
  BEFORE UPDATE ON orders
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
>>>>>>> refs/heads/main
