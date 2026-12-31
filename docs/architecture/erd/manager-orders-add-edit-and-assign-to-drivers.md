# ERD extension — Manager orders: add, edit and assign to drivers

Story: `docs/orders/stories/manager-orders-add-edit-and-assign-to-drivers.md` · Requirements: ORD-001 to ORD-005 · Extends the `orders` entity (§3.3 of the project ERD); reads `accounts` (§3.1) and `settings` (§3.4).

## 1. Result: no schema change

No table, column, constraint, index or migration is added. Everything the story needs already exists on `orders`:

| Need of the story | Where it already lives |
|---|---|
| Code, customer, address, items, notes limits (ORD-003.2, ORD-004.1) | `ck_orders_code_form`, `ck_orders_customer_length`, `ck_orders_address_length`, `ck_orders_items_length`, `ck_orders_notes_length`. The handler answers 422 first; the checks are the backstop |
| Unique code (ORD-004.4) | `uq_orders_code`; a `23505` on that name is mapped to `422 ALREADY_USED` naming `code` |
| Status decided only by the server (ORD-005.1-2) | `ck_orders_status_consistent` ties `status` to `driver_id` and `delivered_at`; the application writes `waiting` / `assigned` itself |
| Table order, filters, paging (ORD-001) | `idx_orders_date`, `idx_orders_driver_id_date`, `idx_orders_delivered_at`, `idx_orders_updated_at`, `uq_orders_code` (queries in section 2) |
| `deliveredOn` filter (ORD-001.5) | `idx_orders_delivered_at`, range cut by `bizclock` |
| Driver name in the table and the CSV | `LEFT JOIN accounts` on `driver_id`; no copy of the name is stored |

Rejected alternatives:

- **A `code_number bigint` column** to make "highest code + 1" an index lookup. Already rejected in the project ERD (§3.3): a few dozen orders a day, a scan under the lock over 10,000 rows is milliseconds, and the manager can type any text as a code.
- **A stored `late` column** so the Timing filter could use an index: stale a minute later (BOARD-001.9). The filter calls the board's `is_open_late(...)` instead.
- **`pg_trgm` for the search**: the extension is not installed and 10,000 rows scan inside the 500 ms target (project ERD §3.3, "Not indexed").
- **A `status` or `delivered_by` write path from this story**: the delivered state is reachable only through `deliver` (driver-view story).

## 2. How the story uses the schema

Every business day or minute is a parameter cut by `bizclock` and read once per request; SQL never calls `now()` or `current_date` for a business day. Per request that needs the late test the handler reads, once: `rules` (`grace_minutes`, `day_cutoff` as minute of day), `today`, `now_min`. SQL text is assembled from constant fragments plus `$n`; no identifier and no value comes from the request into the text (golangci rejects `Sprintf` SQL).

### 2.1 Order list — `GET /v1/orders`

Run in one `REPEATABLE READ, READ ONLY` transaction so `total` and `items` describe the same instant.

```sql
-- items
SELECT o.id, o.code, o.customer, o.address, o.driver_id, a.name,
       to_char(o.due_by, 'HH24:MI'), to_char(o.date, 'YYYY-MM-DD'),
       o.status, o.delivered_late, o.items, o.notes, o.updated_at
FROM orders o LEFT JOIN accounts a ON a.id = o.driver_id
WHERE <conditions> ORDER BY <whitelisted sort>, o.id LIMIT $n OFFSET $m;

-- total: same FROM and WHERE, no join needed unless a condition uses it
SELECT count(*) FROM orders o WHERE <conditions>;
```

`<conditions>` is the AND of the filters present, each a fixed fragment:

| Filter | Fragment | Index |
|---|---|---|
| `q` over `code`, `customer`, `address`, `items`, `notes` (any of the `search` fields) | `(unaccent(o.code) ILIKE unaccent($n) ESCAPE '\' OR unaccent(o.customer) ILIKE … OR …)`; `$n` is `'%' \|\| q \|\| '%'` built in Go after escaping `\`, `%`, `_` | none: scan, 10,000 rows is inside the target; `unaccent` is not immutable so no expression index |
| `status` (repeatable) | `o.status = ANY($n::text[])` | none (low selectivity) |
| `driverId` (repeatable) | `o.driver_id = ANY($n::uuid[])` | `idx_orders_driver_id_date` |
| `late=overdue` | `((o.status <> 'delivered' AND is_open_late(o.date, o.due_by, $today::date, $now_min, $grace, $cutoff)) OR (o.status = 'delivered' AND o.delivered_late))` | scan of the filtered set |
| `late=ok` | `NOT (` the fragment above `)` | same |
| `date` | `o.date = $n::date` | `idx_orders_date` |
| `date_from` / `date_to` | `o.date >= $n::date` / `o.date <= $n::date` | `idx_orders_date` |
| `deliveredOn` | `o.delivered_at >= $start AND o.delivered_at < $next_start` (cut in the business zone with `time.Date(y, m, d, 0, 0, 0, 0, zone)`, not `+24h`) | `idx_orders_delivered_at` |
| exact `code`, `customer`, `address`, `items`, `notes`, `dueBy` | `o.<column> = ANY($n::…[])` | `uq_orders_code` for `code` |

`is_open_late` is the SQL function of the board design (`docs/architecture/erd/today-board-with-late-orders-flag-and-late-rule.md` §1.1). It is not redefined here.

Sort whitelist (constant `ORDER BY` fragments, direction appended from a two-value switch). `id` is always the last key; `position` is unique so it makes `id` unreachable where it appears:

| `sort` | Key | Why |
|---|---|---|
| `code` | `CASE WHEN o.code ~ '^#[0-9]{1,10}$' THEN substring(o.code from 2)::bigint END NULLS LAST, o.code` | `#999` before `#1001`: a text sort would put it after. A code that is not `#<number>` sorts last in both directions |
| `customer`, `address` | `lower(unaccent(o.customer))`, then the raw column | "Pressing Customer twice" must give a stable, case-blind order |
| `driverId` | `lower(unaccent(a.name)) NULLS LAST` | the driver's **name**, not the uuid; no driver last in both directions (ORD-001.2 shows a name) |
| `dueBy` | `o.due_by NULLS LAST` | "Any time" last |
| `status` | `CASE o.status WHEN 'waiting' THEN 1 WHEN 'assigned' THEN 2 ELSE 3 END` | workflow rank, not alphabet |
| `date` | `o.date, o.position` | within one day the newest-added order is first when descending; a bare `id` tiebreak would be an arbitrary uuid order |
| `updated_at` | `o.updated_at` | `idx_orders_updated_at` when it is the only key |
| none | `o.position, o.id` | the project default (DATA-001.1) |

A `page` past the end is `200` with `items: []` and the true `total`. Plan notes: the Orders screen opens at `sort=-date`, answered from `idx_orders_date` (backward) plus the `position` key; a search or the `late` filter scans the matching rows. 10,000 orders, p95 target 500 ms: a test seeds 10,000 rows.

### 2.2 Day options, code preview

```sql
-- GET /v1/orders/dates
SELECT to_char(date, 'YYYY-MM-DD') FROM orders GROUP BY date ORDER BY date DESC LIMIT 31;   -- idx_orders_date, backward

-- GET /v1/orders/next-code (also the allocation read, below)
SELECT COALESCE(max(substring(code from 2)::bigint), 1000) + 1
FROM orders WHERE code ~ '^#[0-9]{1,10}$';
```

The regex counts only codes of at most **ten** digits, so the next code is at most `#` plus eleven digits, twelve characters, and can never break `ck_orders_code_form` (a manager may edit a code to `#99999999999`; that one is simply not counted). The preview takes no lock and reserves nothing (ORD-003.1).

### 2.3 Create — one transaction, one lock order

1. Validate every field that needs no database (400 / 422) before opening it.
2. `BEGIN`; `SELECT pg_advisory_xact_lock(hashtext('orders.code'))` — **first**.
3. If `driverId` is present: `SELECT role FROM accounts WHERE id = $1 FOR SHARE`; no row or role `manager` → `422 NOT_A_DRIVER` naming `driverId`, rollback. `FOR SHARE` keeps the account from being deleted before the commit.
4. Allocate with the statement of 2.2 and `INSERT INTO orders (code, customer, address, driver_id, due_by, date, status, items, notes) VALUES ('#' || $next, …, CASE WHEN $driver IS NULL THEN 'waiting' ELSE 'assigned' END, …) RETURNING id`; `source` takes its default `owner`, `delivered_at` stays NULL, `delivered_late` false.
5. Re-read the row with the list's `SELECT … WHERE o.id = $1` (this gives `driver_name`), `COMMIT`.

Two dialogs that both previewed `#1211` (SC-30): the second `INSERT` waits at step 2 for the first commit, reads `#1211` as the highest, and takes `#1212`. `uq_orders_code` is the backstop and is never hit by two creates.

### 2.4 Update — one transaction, same lock order

1. `BEGIN`. When the body carries a `code` key, take `pg_advisory_xact_lock(hashtext('orders.code'))` **before anything else**: a rename to `#1211` must not interleave with a create that just read `#1210` as the highest. The Orders screen always sends `code`, so every edit takes it; edits are a few dozen a day.
2. `SELECT … FROM orders WHERE id = $1 FOR UPDATE` — no row: `404`, rollback.
3. Pure field checks on the merged result (422, every wrong field listed).
4. If `driverId` is present and non-null: `SELECT role FROM accounts WHERE id = $1 FOR SHARE` — not a driver: `422 NOT_A_DRIVER`.
5. If the order is `delivered` and the requested driver differs from `driver_id` (null counts as different): `409 DELIVERED_LOCKED`, nothing written.
6. If every resulting value equals the stored one: no `UPDATE` (so `updated_at` does not move and the "-updated_at" order is not disturbed); otherwise
   `UPDATE orders SET code = $2, customer = $3, address = $4, driver_id = $5, due_by = $6, date = $7, items = $8, notes = $9, status = $10 WHERE id = $1` where `$10` is the old status for a delivered order, else `CASE WHEN driver_id IS NULL THEN 'waiting' ELSE 'assigned' END` decided in Go. `delivered_at`, `delivered_late` and `source` are never in the statement. A `23505` on `uq_orders_code` becomes `422 ALREADY_USED` naming `code`.
7. Re-read with the list's `SELECT`, `COMMIT`.

**Lock order, stated once** (it prevents a deadlock with demo clear and with deliver): advisory `orders.code` → order row → account share lock. Create takes advisory then account; update takes advisory (when `code` is sent) then order row then account; demo clear takes advisory, then deletes orders, then accounts; deliver and undo take the order row only. No path takes them in another order.

### 2.5 Export — `GET /v1/orders/export`

Same `WHERE` and `ORDER BY` as 2.1, in one `REPEATABLE READ, READ ONLY` transaction: first `SELECT count(*)` (for the `X-Row-Count` header, which must be written before the body), then the rows with the 2.1 `SELECT`, with `LIMIT/OFFSET` only when the request carries `page` and `limit`. Rows are written to the response as they are scanned, so memory does not grow with the file. The late column uses the same `View` code as the list, so the file and the screen cannot disagree.

## 3. Migration plan

| Step | Content | Safe on a populated table? |
|---|---|---|
| Forward | none — no DDL in this story | n/a |
| Backward | none — nothing to undo | n/a |
| Data | none; existing rows already satisfy every constraint the story relies on | n/a |

Dependencies, not migrations: the `orders` and `accounts` tables (data story, migrations 3 and 7) and the SQL function `is_open_late` (migration `20260105000000_is_open_late`, owned by the board story). If this backend lands before the board's, Dev adds that file **byte for byte** from the board ERD §1.1 (up and down) after checking `code/backend/migrations/` does not already hold it; identical content added on two branches merges without a conflict, and the runner records the version once. Never a second function under another name.

## 4. Consistency, privacy

- The browser sends no time, no flag, no status: `status` is derived in the write statement from `driver_id`; `late` and `minutesPast` are computed on read; a body key `status`, `late`, `minutesPast`, `driverName`, `id`, `updated_at` is a read-only echo (services §2.5) and is not read.
- Customer name and address are returned to a manager and, by `GET /v1/orders/{id}` and `/v1/me/stops`, to the assigned driver only. A driver session on the list, create, update, dates, next-code and export answers `403` before any query.
- Concurrent saves of one order are serial (row lock): last write wins, the later `updated_at` shows it. Two creates never share a code (2.3).
- No customer name, address or search text is logged (project services §7).

## 5. Open questions

None blocking. One conflict with a merged statement is decided in the services file (D1): the order **list** is manager-only (SC-11), which narrows the merged §3.12 line "a driver sees only their own orders" to the by-id read and `/v1/me/stops`.
