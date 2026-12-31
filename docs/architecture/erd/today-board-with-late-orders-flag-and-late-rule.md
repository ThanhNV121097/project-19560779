# ERD extension — Today board with late orders flag and late rule

Story: `docs/board/stories/today-board-with-late-orders-flag-and-late-rule.md` · Requirements: BOARD-001 … BOARD-005 · Extends `orders` (§3.3) and `settings` (§3.4) of the project ERD; reads `accounts` (§3.1).

## 1. Result: no table, column, constraint or index change; one SQL function

Everything the board stores already exists. The late flag of an open order stays **unstored** (ERD §1); `orders.delivered_late` is the stored verdict at delivery and is never rewritten by this story; `settings` already holds `grace_minutes`, `day_cutoff`, `order_intake` with their range and length checks.

| Need of the story | Where it lives |
|---|---|
| Grace 0–240, cut-off a time, intake ≤ 80 (BOARD-005.2) | `ck_settings_grace_range`, `ck_settings_intake_length`, `day_cutoff time NOT NULL`. The handler answers 422 first; the constraints are the backstop |
| "Rule cannot be added or deleted" (BOARD-005.4) | `ck_settings_single_row` plus the 405 of the API; no code path inserts or deletes the row after the seed |
| Today's list: open orders dated ≤ today, delivered orders dated today or delivered today (BOARD-002.1) | `idx_orders_open_date` (open branch), `idx_orders_date` (date = today), `idx_orders_delivered_at` (delivery-day range) |
| Charts and on-time rate by **order date** (BOARD-002.4–5, 7b) | `idx_orders_date`; `GROUP BY date` with `FILTER` |
| Per-driver counts, idle drivers included (BOARD-002.3) | `accounts` read (`role = 'driver'`, about 8 rows) joined in Go to the day's orders; no query on `orders` by driver |
| "+N min" (BOARD-001.8) | Computed in Go from the row, the rule and the minute clock; no column |

### 1.1 The one addition: `is_open_late(...)` (SQL function, no table)

The project already needs the late test **in SQL** in three places the contract names — the Orders `late` filter (§3.12), the board's two charts and the report's `late` counts (§3.24) — and a SQL string cannot be assembled with `Sprintf` here (golangci rejects it), so an inline predicate would be copied into each query with its own `$n` numbering. One immutable function keeps one definition:

```sql
CREATE FUNCTION is_open_late(d date, due time, today date, now_min integer, grace integer, cutoff_min integer)
RETURNS boolean LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT CASE
    WHEN d < today THEN true                                   -- BOARD-001.4
    WHEN d > today THEN false                                  -- BOARD-001.5
    WHEN due IS NOT NULL THEN now_min > extract(hour from due)::integer * 60
                                      + extract(minute from due)::integer + grace   -- BOARD-001.2
    ELSE now_min > cutoff_min                                  -- BOARD-001.3, no grace
  END
$$;
```

- It answers only for **open** orders; the caller adds `status <> 'delivered'`. A delivered order is "late" only through `delivered_late` (BOARD-001.6).
- Minutes are compared as **integers of the day** (the trap in ERD §3.3): never `due + interval`, which wraps at midnight. `now_min` is the business clock cut to the whole minute (10:10:59 → 610), computed in Go from `bizclock.Now()`; `today` is `bizclock.Today()`; `grace` and `cutoff_min` are read from the `settings` row in the same request. The function reads no table and no clock, so it can never disagree with the Go side about *when* it is, only about *what the rule says*, and a parity test pins that (services file §6, SC-17).
- Go has the twin `orders.Evaluate(...)` (services file D2) because the response also needs `minutesPast`, which SQL does not return. Two implementations exist by necessity; they are tied together by one table-driven test that runs every fixture SC-1…SC-15 through both.
- Rejected: **a stored `late` column** (stale a minute later; BOARD-001.9 says no job); **a view** `orders_with_late` (a view cannot take the injectable clock as a parameter, and the clock must stay a request value so a test can pin it); **inline predicates per query** (three copies and a drift nobody sees until a number differs on screen).

## 2. How the story uses the schema

Every business day boundary is a parameter from `bizclock`, never `now()` / `current_date`. Per request the handler first reads, once: `rules` (`grace_minutes`, `day_cutoff` as minutes of the day), `today`, `weekStart` (Monday of `today`), `now_min`, and the delivery-day range `[dayStart, nextDayStart)` cut in the business zone with `time.Date(y, m, d, 0, 0, 0, 0, zone)` (not `+24h`).

### 2.1 Today view — one read-only snapshot

All of the board's queries run in **one transaction** `REPEATABLE READ, READ ONLY`, so the list, the figures, the charts and the rate describe the same instant even while a driver delivers (SC-18 and the "every figure agrees" purpose). `READ COMMITTED` would let a delivery land between the list and the chart query.

```sql
-- Q1 rule (also the single place the rule is read for the request)
SELECT grace_minutes,
       extract(hour from day_cutoff)::integer * 60 + extract(minute from day_cutoff)::integer
FROM settings WHERE id = 'rules';

-- Q2 every driver account, idle ones included (BOARD-002.3)
SELECT id, name FROM accounts WHERE role = 'driver' ORDER BY position, id;

-- Q3 the day's orders (BOARD-002.1). $1 today, $2 dayStart, $3 nextDayStart
SELECT o.id, o.code, o.customer, o.address, o.driver_id, a.name,
       to_char(o.due_by, 'HH24:MI'), to_char(o.date, 'YYYY-MM-DD'),
       o.status, o.delivered_late, o.items, o.notes, o.updated_at
FROM orders o LEFT JOIN accounts a ON a.id = o.driver_id
WHERE (o.status <> 'delivered' AND o.date <= $1::date)
   OR (o.status = 'delivered' AND (o.date = $1::date
        OR (o.delivered_at >= $2 AND o.delivered_at < $3)));

-- Q4 both charts in one statement (BOARD-002.4). $1 today, $2 now_min, $3 grace, $4 cutoff_min
SELECT to_char(o.date, 'YYYY-MM-DD') AS date,
       count(*) FILTER (WHERE o.status = 'delivered') AS delivered,
       count(*) FILTER (WHERE (o.status = 'delivered' AND o.delivered_late)
                           OR (o.status <> 'delivered'
                               AND is_open_late(o.date, o.due_by, $1::date, $2, $3, $4))) AS late
FROM orders o
WHERE o.date IN (SELECT date FROM orders WHERE date <= $1::date GROUP BY date ORDER BY date DESC LIMIT 9)
GROUP BY o.date ORDER BY o.date;

-- Q5 on-time rate: one function shared with the report (services file D5)
SELECT count(*) FILTER (WHERE NOT delivered_late), count(*)
FROM orders WHERE status = 'delivered' AND date BETWEEN $1::date AND $2::date;   -- weekStart, today
```

- **Figures and per-driver counts are counted in Go over the Q3 rows** (`total = len`, `delivered` = delivered members, `open`, `assigned`, `noDriver`, `lateNow` = open members whose computed flag is `overdue`). They must equal the list on screen by construction, and the list is bounded by one day plus the open backlog, so there is nothing to push into SQL. The charts and the rate are **not** in Q3's set (they use order date over other rows), so they are `GROUP BY` in the database (convention: counts by SQL, REP-001.4).
- **The week chart is the line chart cut at `weekStart`.** A week has at most 7 dates; the line chart holds the last 9 distinct dates ≤ today that have orders; so every date of this week that has orders is inside the line chart's set. `weekChart = lineChart where date >= weekStart`. One query, and the two can never disagree about a day.
- Dated-after-today orders are excluded from Q4 by construction (`date <= today`) and from Q3's open branch; a **delivered** order dated tomorrow and delivered today is listed (BOARD-002.1 "delivered today") but is in no chart or rate (BOARD-002.4).
- `delivered_late` rides on a delivered row as the stored verdict; `late` of a delivered order is `overdue` iff `delivered_late`; `minutesPast` is `null` for it.

Query-plan notes. Q3's three-way `OR` is answered by a BitmapOr over `idx_orders_open_date`, `idx_orders_date` and `idx_orders_delivered_at` (ERD §5 #3). At 10,000 orders the open and the delivered-today sets are a few dozen rows, so the NFR (p95 ≤ 500 ms) holds; a test seeds 10,000 orders and asserts the read under 500 ms. Q4's inner `GROUP BY date ORDER BY date DESC LIMIT 9` walks `idx_orders_date` backwards, stopping after nine groups. No index is added: `is_open_late` is evaluated only on the ≤ 9 days' rows.

### 2.2 Settings write — one statement

```sql
UPDATE settings
SET grace_minutes = COALESCE($1, grace_minutes),
    day_cutoff    = COALESCE($2::time, day_cutoff),
    order_intake  = COALESCE($3, order_intake)
WHERE id = 'rules'
RETURNING grace_minutes, to_char(day_cutoff, 'HH24:MI'), order_intake, updated_at;
```

Absent field → `NULL` parameter → unchanged (partial write, services §3.11). `trg_settings_updated_at` stamps `updated_at`. No transaction or lock: one row, one statement; concurrent saves are last-write-wins (SRS "Conflict"). The next read of any order, the board, the report or the stops uses the new values because the rule is read per request and nothing caches it (BOARD-001.9, SC-9/SC-10: a delivered-late order keeps `delivered_late = true`, because that column is not touched).

### 2.3 Assigning from the board

No new statement. The board's "Give to…" is `PUT /v1/orders/{id}` with `{ "driverId": … }` (services §3.17), built by "Manager orders"; this story only calls it, so BOARD-004 and ORD-005 are one rule and `ck_orders_status_consistent` stays the backstop.

## 3. Migration plan

| Step | Content | Safe on a populated database? |
|---|---|---|
| Forward | `code/backend/migrations/20260105000000_is_open_late.up.sql` — the `CREATE FUNCTION` of §1.1 | Yes. Creates an object only; takes no lock on `orders` or `settings`; no rewrite, no backfill. Runs in the runner's one transaction |
| Backward | `20260105000000_is_open_late.down.sql` — `DROP FUNCTION is_open_late(date, time, date, integer, integer, integer);` | Yes **provided no deployed code calls it**: roll the code back first, then the migration. The down file loses no data |
| Data | none | n/a |

The timestamp sorts after the data story's last file (`20260102000600_app_state`). If another story's migration with a later stamp lands first, nothing depends on order — the function references no table.

This is a deviation from "all migrations belong to the data story" (ERD §8), stated once: that rule exists so no story creates a **table**; this is a function that the data story could not know it needed.

## 4. Consistency and privacy

- The browser sends no time and no flag; `late`, `minutesPast`, the figures and the series are the server's. A client cannot write `late` (read-only echo, services §2.5).
- Customer names and addresses appear in `orders[]` of the board view for managers only; a driver gets `403` before any query.
- The board response is `Cache-Control: no-store` so the 60-second re-read is never answered from a browser cache.
- **Risk, recorded:** the open backlog is unbounded in principle (orders left open for weeks stay late and stay listed, BOARD-002.1). The list is not capped, because a capped list would make `total` / `lateNow` wrong. Revisit if open past-dated orders exceed about 2,000.
