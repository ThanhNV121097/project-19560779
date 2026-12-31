# Database Design (ERD) — Runsheet

Engine: PostgreSQL 16
Last updated: 2026-12-31
Source requirements: `docs/auth/SRS.md`, `docs/board/SRS.md`, `docs/data/SRS.md`, `docs/orders/SRS.md`, `docs/reports/SRS.md`, `docs/site/SRS.md` (the `site` module stores nothing). Stack and conventions: `docs/architecture/overview.md`.

## 1. Overview

Five tables. `accounts` (the eight-person team: manager and drivers) and `orders` are the two aggregate roots; `sessions` belongs to an account; `settings` is the single late-rule row; `app_state` is a tiny key/value table that remembers whether demo data was already loaded.

Deliberately **not** in the database:

- **The late flag of an open order.** It is computed on every read from the `settings` row and the business clock, so a rule change shows on the next read with no job (BOARD-001.9). Only `delivered_late`, the verdict at the moment of delivery, is stored, because old deliveries must not be rewritten when the rule changes (BOARD-001.6).
- **Weekly totals, board figures, per-driver counts.** Always `GROUP BY` over `orders` (REP-001.4, BOARD-002); no summary table, no cache.
- **The delivering driver.** A delivered order's driver cannot change (ORD-005.4) and the manager's "Mark delivered" records the assigned driver (ORD-007.3), so `orders.driver_id` already is the delivering driver. A second column could only disagree with it.
- **Photos, signatures, proof, chat, tracking, locations.** The owner left them out; nothing else in the brief needs a table for them.
- **Files.** No collection has a picture field (DATA scope).

Keys: every table uses `uuid` with `gen_random_uuid()` (ids appear in URLs: `/orders/:id`), except the two single-purpose tables noted in their sections.

## 2. Diagram

```mermaid
erDiagram
    ACCOUNTS ||--o{ SESSIONS : "signs in with"
    ACCOUNTS |o--o{ ORDERS : "drives (driver_id)"

    ACCOUNTS {
        uuid id PK
        text name
        text email UK
        text role
        text password_hash "null = cannot sign in"
        text source "owner or demo"
        bigint position
        timestamptz created_at
        timestamptz updated_at
    }
    SESSIONS {
        uuid id PK
        uuid account_id FK
        bytea token_hash UK
        timestamptz expires_at
        timestamptz created_at
    }
    ORDERS {
        uuid id PK
        text code UK
        text customer
        text address
        uuid driver_id FK "null = no driver"
        time due_by "null = any time"
        date date
        text status
        timestamptz delivered_at "null = open"
        boolean delivered_late
        text items
        text notes
        text source "owner or demo"
        bigint position
        timestamptz created_at
        timestamptz updated_at
    }
    SETTINGS {
        text id PK "always rules"
        integer grace_minutes
        time day_cutoff
        text order_intake
        timestamptz created_at
        timestamptz updated_at
    }
    APP_STATE {
        text key PK
        text value
        timestamptz updated_at
    }
```

`SETTINGS` and `APP_STATE` have no foreign keys: one is the single late-rule row read by every module, the other a flag store.

## 3. Entities

### 3.1 `accounts`

**Purpose** — every person with a login, plus the made-up demo members who cannot sign in. **Traces to** — AUTH-001..005, DATA-001 (collection `accounts`), DATA-004.2, DATA-005.1, SITE-002.2 (team counts).

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | API `id` |
| `name` | `text` | no | | | Trimmed, 1–60 characters |
| `email` | `text` | no | | `uq_accounts_email` | Trimmed and **lower-cased on write**, 3–100 characters; the API never accepts a mixed-case value into this column, so a plain unique index is case-insensitive (AUTH-001.5). Not `citext`: the baseline migration installs only `unaccent` |
| `role` | `text` | no | `'driver'` | | `manager` or `driver` (AUTH-001.4) |
| `password_hash` | `text` | yes | | | bcrypt hash from `password.Hash`; never returned by any query that feeds a response |
| `source` | `text` | no | `'owner'` | | `owner` (a person who signed up) or `demo` (made-up member), DATA-005.1 |
| `position` | `bigint` | no | `GENERATED ALWAYS AS IDENTITY` | | List order when no sort is asked: `position`, then `id` (DATA-001.1) |
| `created_at` | `timestamptz` | no | `now()` | | |
| `updated_at` | `timestamptz` | no | `now()` | | Stamped by trigger `trg_accounts_updated_at` on every update (DATA-003.3) |

**Nullable columns**

- `password_hash` — absence means "this account can never sign in" (demo members, AUTH-002.6). An empty string would be a sentinel; sign-in treats NULL as "no match". "Can sign in" in AUTH-001.4 and AUTH-005.4 is exactly `password_hash IS NOT NULL`.

**Foreign keys** — none.

**Constraints**

| Name | Rule |
|---|---|
| `ck_accounts_name_length` | `name = btrim(name) AND char_length(name) BETWEEN 1 AND 60` |
| `ck_accounts_email_form` | `email = lower(btrim(email)) AND char_length(email) BETWEEN 3 AND 100` |
| `ck_accounts_role` | `role IN ('manager','driver')` |
| `ck_accounts_source` | `source IN ('owner','demo')` |
| `ck_accounts_demo_no_password` | `source = 'owner' OR password_hash IS NULL` — a made-up member can never hold a password |
| `ck_accounts_owner_has_password` | `source = 'demo' OR password_hash IS NOT NULL` — every real sign-up has a password (AUTH-001) |

Enforced by the application inside one transaction, not by the database (a constraint cannot count other rows): the last manager that can sign in cannot be demoted or deleted (AUTH-005.4); a manager cannot delete themselves (AUTH-005.5); the first sign-up becomes manager when none exists (AUTH-001.4). Sign-up and these two checks take `pg_advisory_xact_lock(hashtext('accounts.roles'))` so two concurrent requests cannot both pass.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_accounts_email` | `email` | unique btree | Sign-in lookup by email; sign-up and edit duplicate check (AUTH-001.5, AUTH-005.7) |

No index on `role`, `name` or `position`: the table holds about eight rows, so the Team search/filter (`unaccent(name) ILIKE`, `role = $1`, AUTH-005.6) and the default order are answered by a sequential scan.

**Lifecycle** — hard delete, only through the Team page or demo clear. Refused while any order references the account (`RESTRICT`, below). `sessions` of a deleted account go with it. `updated_at` moves on every change.

### 3.2 `sessions`

**Purpose** — one row per signed-in browser; the cookie holds a random token, the table holds only its hash. **Traces to** — AUTH-002.4, AUTH-003.1–4, AUTH-004.2.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | |
| `account_id` | `uuid` | no | | | Whose session |
| `token_hash` | `bytea` | no | | `uq_sessions_token_hash` | SHA-256 of the 32-byte random cookie value (32 bytes). A database leak does not hand out working cookies. `bytea` because it is a fixed 32-byte digest, not a file |
| `expires_at` | `timestamptz` | no | | | Sign-in instant + 14 days, set by the application (AUTH-003.2) |
| `created_at` | `timestamptz` | no | `now()` | | |

No `updated_at`: a session row is never updated (deviation from the every-table rule, because there is no update path).

**Nullable columns** — none.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `account_id` | `accounts(id)` | CASCADE | RESTRICT | A session has no meaning without its account. Blast radius: the deleted person's own logins only, and only a manager can delete an account |

**Constraints** — `ck_sessions_token_hash_length`: `octet_length(token_hash) = 32`. `ck_sessions_expiry_after_creation`: `expires_at > created_at`.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_sessions_token_hash` | `token_hash` | unique btree | Every authenticated request: `JOIN accounts ON id = account_id WHERE token_hash = $1 AND expires_at > now()`. The join reads `role` from `accounts` each time, so a role change applies on the next request (AUTH-003.4) |
| `idx_sessions_account_id` | `account_id` | btree | The `CASCADE` delete when an account is removed; "end this person's sessions" |
| `idx_sessions_expires_at` | `expires_at` | btree | The purge `DELETE ... WHERE expires_at < now()`, run opportunistically at sign-in |

**Lifecycle** — hard delete: sign-out deletes the row (the old cookie then gets 401, AUTH-003.3); expired rows are purged at sign-in; account deletion cascades.

### 3.3 `orders`

**Purpose** — one delivery stop: who it is for, where, when it is due, who has it, and whether and when it was delivered. **Traces to** — ORD-001..011, BOARD-001..004, REP-001..003, DATA-001..005, SITE-002.3.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | API `id` |
| `code` | `text` | no | | `uq_orders_code` | `#1001`, `#1002`, … (ORD-003.3); editable by the manager but unique (ORD-004.4); 1–12 characters. API `code` |
| `customer` | `text` | no | | | 1–60 characters |
| `address` | `text` | no | | | 1–120 characters |
| `driver_id` | `uuid` | yes | | | The assigned driver; API `driverId` |
| `due_by` | `time` | yes | | | Deliver-by time of day, minute precision; API `dueBy` as `HH:MM` |
| `date` | `date` | no | | | Delivery date in the business zone; the **order date** key for charts, gauge and the weekly report (BOARD-002.7b) |
| `status` | `text` | no | `'waiting'` | | `waiting` / `assigned` / `delivered`; written only by the server (ORD-005.1) |
| `delivered_at` | `timestamptz` | yes | | | The instant the server recorded the delivery; its business-zone calendar day is the **delivery day** (BOARD-002.7a) |
| `delivered_late` | `boolean` | no | `false` | | Verdict stored at delivery (ORD-009.2). The open-order `late` flag is **not** stored |
| `items` | `text` | no | `''` | | 0–80 characters; "not set" and "empty" mean the same |
| `notes` | `text` | no | `''` | | 0–200 characters; API `notes` |
| `source` | `text` | no | `'owner'` | | `owner` or `demo` |
| `position` | `bigint` | no | `GENERATED ALWAYS AS IDENTITY` | | Default list order, then `id` (DATA-001.1) |
| `created_at` | `timestamptz` | no | `now()` | | |
| `updated_at` | `timestamptz` | no | `now()` | | Stamped by trigger `trg_orders_updated_at`; the "just edited" sort (DATA-002.4) |

The API field `late` (`overdue` / `ok`) is computed on read and has no column (DATA-001.5): a client can never write it.

**Nullable columns**

- `driver_id` — NULL means "No driver yet" (status `waiting`). An all-zero uuid would be a sentinel.
- `due_by` — NULL means "Any time that day"; the late limit then is the settings cut-off (BOARD-001.3). `00:00` is a real time, so it cannot stand for "none".
- `delivered_at` — NULL means "not delivered"; set at delivery, cleared by undo (ORD-010.1).

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `driver_id` | `accounts(id)` | RESTRICT | RESTRICT | An account that owns orders cannot be deleted; the server answers 409 (AUTH-005.5). Weekly totals depend on the history. Demo clear deletes orders before demo members, so it never trips this |

**Constraints**

| Name | Rule |
|---|---|
| `ck_orders_code_form` | `code = btrim(code) AND char_length(code) BETWEEN 1 AND 12` |
| `ck_orders_customer_length` | `char_length(btrim(customer)) BETWEEN 1 AND 60` |
| `ck_orders_address_length` | `char_length(btrim(address)) BETWEEN 1 AND 120` |
| `ck_orders_items_length` | `char_length(items) <= 80` |
| `ck_orders_notes_length` | `char_length(notes) <= 200` |
| `ck_orders_source` | `source IN ('owner','demo')` |
| `ck_orders_status_consistent` | `(status = 'waiting' AND driver_id IS NULL AND delivered_at IS NULL) OR (status = 'assigned' AND driver_id IS NOT NULL AND delivered_at IS NULL) OR (status = 'delivered' AND driver_id IS NOT NULL AND delivered_at IS NOT NULL)` — status, driver and delivery moment can never disagree (ORD-005.1–2, ORD-009, ORD-010; a delivered order always has the driver who delivered it) |
| `ck_orders_late_only_when_delivered` | `delivered_late = false OR status = 'delivered'` — undo clears the mark (ORD-007.3) |

The application, not the database, enforces: `driver_id` points to an account whose role is `driver` (a foreign key cannot test another column's value; 422 naming `driverId`, ORD-005.3) — the check runs in the same transaction as the write, reading the account `FOR SHARE`; a delivered order's driver cannot change and it cannot be deleted (409, ORD-005.4, ORD-006.2); the code allocation below.

**Code allocation** (ORD-003.3, ORD-003 AC-10): inside the insert transaction take `pg_advisory_xact_lock(hashtext('orders.code'))`, read `max((substring(code from '^#([0-9]+)$'))::bigint)` over codes of that form (none → start at 1001), insert `'#' || (max + 1)`. The lock makes two concurrent adds serial; the unique index is the backstop. A generated "code number" column is deliberately not added: a few dozen orders a day, a scan under the lock over 10,000 rows is milliseconds, and a manager can edit a code to any text.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_orders_code` | `code` | unique btree | Duplicate-code refusal (ORD-004.4); code lookup; `?q=` search by exact code prefix is answered by the scan below |
| `idx_orders_date` | `date` | btree | Weekly report and both Today charts: `WHERE date BETWEEN $monday AND $today GROUP BY date`; the Orders "Day" filter and its list of distinct dates; `date_from/date_to` (DATA-002.2) |
| `idx_orders_driver_id_date` | `driver_id, date` | btree | The driver's own stops `WHERE driver_id = $session AND date <= $today` (ORD-008.3, DATA-004.1); the Orders "Driver" filter; by-driver report `GROUP BY driver_id`; the FK lookup when an account is deleted |
| `idx_orders_open_date` | `date` `WHERE status <> 'delivered'` | partial btree | The board's open orders `status <> 'delivered' AND date <= $today` and the late counts. Stays small as delivered history grows |
| `idx_orders_delivered_at` | `delivered_at` `WHERE delivered_at IS NOT NULL` | partial btree | "Delivered today" and `deliveredOn=<day>`: `delivered_at >= $start_of_day AND delivered_at < $start_of_next_day`, both bounds cut in the business zone by `bizclock` and passed as parameters |

Not indexed, and why that is acceptable: free-text search (`unaccent(code|customer|address) ILIKE '%q%'`) and sort on arbitrary fields run as a scan plus sort — 10,000 rows is well inside the 500 ms target (DATA NFR) and `unaccent` is not immutable, so it cannot back an expression index without a wrapper; `pg_trgm` is not installed. Revisit past ~100,000 rows. `status`, `source`, `updated_at`, `position` alone: low selectivity or the table is small enough.

**Late arithmetic trap (for Dev):** compare the limit in whole **minutes of the day as integers** (`extract(hour from due_by)*60 + extract(minute from due_by) + grace_minutes` against the clock's minute of day), never `due_by + interval`. A `time` plus 240 minutes wraps past midnight, so an order due 23:50 would read as due 03:50 and be late all day.

**Lifecycle** — hard delete, open orders only (ORD-006). Delivered orders are never deleted (weekly totals); demo clear is the one exception and deletes all orders by design (DATA-005.3). Undo clears `delivered_at`/`delivered_late` and sets status back to `assigned`.

### 3.4 `settings`

**Purpose** — the one late rule every module reads: grace, cut-off, and the order-intake note. **Traces to** — BOARD-001, BOARD-005, DATA-001.4, DATA-003.4, DATA-004.3.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `'rules'` | PK | Always `rules`: the SRS names this record's id (DATA-001.4), so this table is the one place a text key is used; `ck_settings_single_row` makes a second row impossible |
| `grace_minutes` | `integer` | no | `10` | | Whole minutes 0–240; API `graceMinutes` |
| `day_cutoff` | `time` | no | `'18:00'` | | Limit for an order with no deliver-by time; API `dayCutoff` as `HH:MM` |
| `order_intake` | `text` | no | `'Typed in by the manager'` | | At most 80 characters, may be empty; API `orderIntake`. A note for the team, read by nothing |
| `created_at` | `timestamptz` | no | `now()` | | |
| `updated_at` | `timestamptz` | no | `now()` | | Stamped by `trg_settings_updated_at` |

**Nullable columns** — none.

**Foreign keys** — none.

**Constraints** — `ck_settings_single_row`: `id = 'rules'`. `ck_settings_grace_range`: `grace_minutes BETWEEN 0 AND 240`. `ck_settings_intake_length`: `char_length(order_intake) <= 80`. The business time zone is **not** a column (BOARD-001.1: it is `site.timeZone`, else the language's country, else `Asia/Ho_Chi_Minh`; configuration, not a Settings field).

**Indexes** — none beyond the primary key: one row, read by primary key.

**Lifecycle** — the row is inserted by a seed migration and updated in place; never deleted, never cleared by demo clear (API answers 405 to add or delete).

### 3.5 `app_state`

**Purpose** — remembers that first-start demo data has been loaded, so a restart after "Clear all data" does not bring it back. **Traces to** — DATA-005.1, DATA-005.3 (AC-5).

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `key` | `text` | no | | PK | A fixed name written by the backend, never user input and never changed; a natural key is safe here only for that reason (deviation from the surrogate-key rule) |
| `value` | `text` | no | | | Today one key: `demo_first_start` = `done` |
| `updated_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — none. **Foreign keys** — none. **Constraints** — `ck_app_state_key_length`: `char_length(key) BETWEEN 1 AND 60`. **Indexes** — primary key only.

**Lifecycle** — upsert only, never deleted. First start: in one transaction `INSERT ... ON CONFLICT (key) DO NOTHING RETURNING`; load demo rows only if the insert took effect. "Load demo data" (`POST /v1/admin/demo/load`) does not consult it.

## 4. Enumerations

| Name | Values | Mechanism | Why |
|---|---|---|---|
| `accounts.role` | `manager`, `driver` | check constraint | Fixed by the brief; only a deploy adds a role |
| `orders.status` | `waiting`, `assigned`, `delivered` | check constraint, tied to driver/delivered_at | Fixed workflow; the combined check stops impossible rows |
| `accounts.source`, `orders.source` | `owner`, `demo` | check constraint | Marks demo rows for DATA-005 counts and clear |
| `orders.late` (API only) | `overdue`, `ok` | computed, no column | Depends on the clock and the rule |

No pg enums: removing a value needs a type rewrite.

## 5. Access patterns

Day and week boundaries are always computed by `bizclock` (business zone) and passed in as `$n` parameters; the SQL never calls `now()` or `current_date` for a business day (overview §4). The late test for an open order is, in integer minutes: `date < $today OR (date = $today AND (due_by IS NOT NULL AND $now_min > mins(due_by) + grace_minutes OR due_by IS NULL AND $now_min > mins(day_cutoff)))`, with `$now_min` cut to the whole minute (BOARD-001.1–5). Delivered orders are never "late now"; they are `delivered_late`.

| # | Pattern | Frequency | Index used |
|---|---|---|---|
| 1 | Authenticate a request: session by `token_hash` joined to its account (role from the row) | Every request | `uq_sessions_token_hash`, accounts PK |
| 2 | Sign-in / sign-up by email | A few a day | `uq_accounts_email` |
| 3 | Today view: open orders `date <= $today` plus delivered orders with `date = $today` or `delivered_at` in today's range, with driver names; figures and per-driver counts as `GROUP BY` with `FILTER` | Each board load, then every 60 s per open board | `idx_orders_open_date`, `idx_orders_date`, `idx_orders_delivered_at` (bitmap OR), accounts PK |
| 4 | Charts: per `date`, count delivered and late over the last 9 days with orders and Monday→today; the on-time rate over delivered orders of the week | Same as 3 | `idx_orders_date` |
| 5 | Driver's stops: `driver_id = $session AND (status <> 'delivered' AND date <= $today OR status = 'delivered' AND (date = $today OR delivered_at in today's range))` | Driver screen load and after each press | `idx_orders_driver_id_date` |
| 6 | Mark delivered / undo: update one order by id, only when `driver_id = $session` for a driver; idempotent (`WHERE status = 'assigned'`, existing delivery returns success unchanged) | A few dozen a day | `orders` PK |
| 7 | Weekly report: totals, per-day series and the by-driver table (`GROUP BY driver_id` incl. NULL, left-joined to every driver account so idle drivers show zeros) for `date BETWEEN monday AND sunday-or-today` | Few a day | `idx_orders_date`, `idx_orders_driver_id_date` |
| 8 | Orders list: paged, filtered (`status`, `driver_id`, `date`, `date_from/to`, `deliveredOn`, Timing = the late test above), searched (`unaccent(...) ILIKE`), sorted by any schema field, with a `COUNT(*)` for `total`; the Export reads the same query without paging | Frequent | `idx_orders_date`, `idx_orders_driver_id_date`; search and arbitrary sorts scan (acceptable, §3.3) |
| 9 | Distinct dates for the Day filter: `SELECT DISTINCT date ... ORDER BY date DESC LIMIT 31` | On opening `/orders` | `idx_orders_date` |
| 10 | Next order code under the advisory lock | Each "Add order" | `uq_orders_code` (scan of ≤ 10,000 rows under the lock) |
| 11 | Team list: search `unaccent(name\|email) ILIKE`, filter `role` | Rare | None: ~8 rows |
| 12 | Late rule read/write by `id = 'rules'` | Every board, table, phone and report read | PK |
| 13 | Demo counts, clear, load (`source = 'demo'`; clear deletes orders first, then demo accounts) | Rare, manager-only | None: rare and bounded |
| 14 | Purge expired sessions | At each sign-in | `idx_sessions_expires_at` |

## 6. Data volume and growth

| Table | Rows at launch | Growth | Retention |
|---|---|---|---|
| `accounts` | ~16 with demo (8 demo + sign-ups) | ≤ 1 a month | Until a manager deletes it |
| `sessions` | 0 | A few per person per fortnight; expired rows purged | 14 days |
| `orders` | ~30–60 demo rows, or 0 after clear | A few dozen a day, ~1,000–1,500 a month | Kept for the weekly totals; delivered orders cannot be deleted |
| `settings` | 1 | none | Forever |
| `app_state` | 1 | none | Forever |

No table approaches 10M rows; at ~15,000 orders a year, partitioning and archival are not needed. The 10,000-order performance targets in the SRS are met by the indexes above on a single node.

## 7. Integrity, privacy, and security

- **In the database:** uniqueness of email, code and token hash; status/driver/delivery consistency; length and range limits; the single settings row; `RESTRICT` on deleting a driver with orders; `CASCADE` of sessions. The API validates the same limits first so the user gets a 422 naming the field; the constraints are the backstop, not the message.
- **In the application, and why:** role of the driver account (cross-column), last-manager and self-delete rules and the first-manager rule (counts over other rows, serialised by an advisory lock), order-code allocation (advisory lock), and delivered-order reassign/delete refusals (they need a specific 409 message). A driver's scope is also applied in SQL (`WHERE driver_id = $session account`), never from request input (DATA-004.1).
- **Personal data:** `accounts.name`, `accounts.email` (visible only to managers and the person, AUTH-004.4) and `orders.customer`, `orders.address` (customers' names and delivery addresses). Retention: accounts until deleted; orders are kept with their history for the weekly totals, and "Clear all data" is the manager's way to wipe them. No customer phone or email is stored.
- **Secrets:** `accounts.password_hash` is bcrypt (cost 12) from `internal/password`; `sessions.token_hash` is SHA-256 of a 32-byte random token held only in the HTTP-only cookie. Neither is selected by the generic collection reader; a response shape is a whitelist of columns, not `SELECT *`.
- **Row-level rules:** none in Postgres (no RLS): the API is the only client and applies the scope in each query.
- **SQL:** identifiers for the generic list come from a whitelist built from `schema.json` mapped to columns (`driverId`→`driver_id`, `dueBy`→`due_by`); values are always `$n` parameters.
- **API ↔ column map:** `driverId`=`driver_id`, `dueBy`=`due_by` (`HH:MM`), `graceMinutes`=`grace_minutes`, `dayCutoff`=`day_cutoff` (`HH:MM`), `orderIntake`=`order_intake`; `notes`, `items`, `date`, `code`, `status` are unchanged; `late` is derived; `delivered_at`/`delivered_late` are internal and appear only through derived fields (`late`) and the delivered-today filters.

## 8. Migrations

All migrations are created by the **data** story (plan item 2) so that no later story creates a table; later stories add code, not schema. Files live in `code/backend/migrations/` and follow the runner's naming (`YYYYMMDDHHMMSS_<name>.up.sql` / `.down.sql`). Each file is one logical change; the runner wraps each in a transaction. The first row exists already.

| # | Change | Forward | Backward | Safe on non-empty table |
|---|---|---|---|---|
| 1 | Baseline: `unaccent` extension (exists) | `20260101000000_extensions.up.sql` | `20260101000000_extensions.down.sql` | Yes |
| 2 | Shared trigger function `set_updated_at()` (`NEW.updated_at = now()`) | `20260102000000_updated_at_fn.up.sql` | `.down.sql`: `DROP FUNCTION set_updated_at()` | Yes; nothing uses it yet |
| 3 | `accounts` + `uq_accounts_email` + trigger | `20260102000100_accounts.up.sql` | `.down.sql`: drop trigger, drop table | Empty at this point; down loses all accounts |
| 4 | `sessions` + indexes | `20260102000200_sessions.up.sql` | `.down.sql`: drop table | Down only signs everyone out |
| 5 | `settings` table + trigger | `20260102000300_settings.up.sql` | `.down.sql`: drop table | Empty at this point |
| 6 | Seed the one rule: `INSERT INTO settings (id, grace_minutes, day_cutoff, order_intake) VALUES ('rules', 10, '18:00', 'Typed in by the manager') ON CONFLICT (id) DO NOTHING` | `20260102000400_settings_seed.up.sql` | `.down.sql`: `DELETE FROM settings WHERE id = 'rules'` | Yes, idempotent; kept separate from the schema change (data migration) |
| 7 | `orders` + constraints + five indexes + trigger | `20260102000500_orders.up.sql` | `.down.sql`: drop table | Empty at this point; down loses all orders (irreversible data loss, schema reversible) |
| 8 | `app_state` | `20260102000600_app_state.up.sql` | `.down.sql`: drop table | Yes |

Migrations 2–8 run once on a database that has only the baseline, so none needs a backfill. For any later change: add a column nullable → backfill in batches → set `NOT NULL`; indexes on a populated `orders` with `CREATE INDEX CONCURRENTLY` in a file by itself (the runner executes that outside a transaction); renames as expand → migrate → contract. Never edit an applied file. Demo data is **not** a migration: it is loaded by the backend at first start (DATA-005) so it can be dated relative to that day and cleared.

## 9. Open questions

| Question | Owner | Blocking |
|---|---|---|
| AUTH-005 lets a manager change an account's role but says nothing about promoting a driver who still owns orders: the orders would then point at a manager's account, which ORD-005.3 forbids for new assignments. Default used here: the schema permits it (a foreign key cannot test the role); Dev refuses nothing until PM says whether to answer 409 "Reassign this person's orders first." | PM / stakeholder | no |
| The demo-data panel has no screen (DATA open question). The schema holds the flag it will need (`app_state`, `source`); nothing changes when a panel is added | PM / stakeholder | no |

