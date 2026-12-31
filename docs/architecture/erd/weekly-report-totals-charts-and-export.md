# ERD extension — Weekly report: totals, charts and export

Story: `docs/reports/stories/weekly-report-totals-charts-and-export.md` · Requirements: REP-001, REP-002, REP-003 · Reads `orders` (§3.3), `accounts` (§3.1) and `settings` (§3.4) of the project ERD; writes nothing.

## 1. Result: no table, column, constraint, index or migration

The report is three `GROUP BY` reads over data that already exists. Nothing is stored for it: no summary table, no cache (project ERD §1: weekly totals are always aggregated from `orders`).

| Need of the story | Where it lives |
|---|---|
| Week and day of an order = its **order date** (REP-001.3) | `orders.date` (`date`, NOT NULL), served by `idx_orders_date` (`WHERE date BETWEEN $from AND $through`). A week holds a few hundred rows at most, so the aggregate never reads the other ~10,000 |
| Delivered | `orders.status = 'delivered'` |
| Delivered late (stored verdict, ORD-009.2) | `orders.delivered_late`, true only when delivered (`ck_orders_late_only_when_delivered`) |
| Open and late **now** | `is_open_late(...)` — the one SQL function added by the Today board story (`today-board-with-late-orders-flag-and-late-rule.md` ERD §1.1). Reused, never redefined or inlined |
| Late = open late + delivered late | one `FILTER` expression, identical to the board's Q4 (below) |
| One row per driver, idle ones included (REP-001.1) | `accounts WHERE role = 'driver'` full-joined to the week's aggregate by `orders.driver_id` |
| The "No driver" row | the aggregate's `driver_id IS NULL` group. `ck_orders_status_consistent` makes `delivered` impossible for it, so its `delivered` is 0 by construction |
| By-driver aggregate | `idx_orders_driver_id_date` is not needed: the week's rows are already narrowed by `idx_orders_date` and grouped in memory (hash aggregate over ≤ a few hundred rows) |

No index is added. A query-plan check at 10,000 orders: the `date BETWEEN` range selects the week (index range scan), the `GROUP BY` runs on that set, `is_open_late` is evaluated only on it. Rejected: a composite `(date, driver_id)` index — it would serve a grouping that never touches more than a week of rows; revisit past ~500,000 orders.

**Dependency on the board story's SQL function.** `is_open_late` and its migration (`20260105000000_is_open_late.up.sql`, board ERD §3) are required. Whichever of the board and report backends lands first creates that exact file; the other skips it (grep `migrations/` for `is_open_late` before writing). Never a second migration with a different name that re-creates it.

## 2. Queries

Per request the handler reads, once, from `bizclock` and `settings`: `today`, `nowMin` (minute of the day, seconds dropped), `grace`, `cutoffMin` (same `settings` read as board Q1, via `orders.LoadRules`). The week is then cut in Go on the business calendar:

```
monday          = today − ((weekday(today) + 6) mod 7) days        -- Monday = 0
from            = monday          (this)   |  monday − 7 days (last)
to              = from + 6 days
countedThrough  = today           (this)   |  to              (last)
```

Dates are plain `YYYY-MM-DD` values added with `time.Date` in UTC (calendar arithmetic, never `+24h` on a zoned time). All three queries run in **one `REPEATABLE READ, READ ONLY` transaction** (same reason as board D3), so totals, days, drivers and rate describe one instant. `$1 from`, `$2 countedThrough`, `$3 today`, `$4 nowMin`, `$5 grace`, `$6 cutoffMin`. The late filter is the same text as the board's Q4:

```sql
-- Q1 per driver, "No driver" and idle drivers in one statement
WITH w AS (
  SELECT driver_id,
         count(*)                                                    AS orders,
         count(*) FILTER (WHERE status = 'delivered')                AS delivered,
         count(*) FILTER (WHERE status = 'delivered' AND NOT delivered_late) AS on_time,
         count(*) FILTER (WHERE (status = 'delivered' AND delivered_late)
                             OR (status <> 'delivered'
                                 AND is_open_late(date, due_by, $3::date, $4, $5, $6))) AS late
  FROM orders
  WHERE date BETWEEN $1::date AND $2::date
  GROUP BY driver_id)
SELECT a.id, a.name,
       coalesce(w.orders, 0), coalesce(w.delivered, 0), coalesce(w.late, 0), coalesce(w.on_time, 0)
FROM accounts a
FULL OUTER JOIN w ON w.driver_id = a.id
WHERE a.role = 'driver' OR w.orders IS NOT NULL
ORDER BY (a.id IS NULL), lower(a.name), a.id;       -- the NULL-id row is "No driver", last

-- Q2 per day (the chart), only dates that have orders
SELECT to_char(date, 'YYYY-MM-DD'),
       count(*),
       count(*) FILTER (WHERE status = 'delivered'),
       count(*) FILTER (WHERE (status = 'delivered' AND delivered_late)
                           OR (status <> 'delivered'
                               AND is_open_late(date, due_by, $3::date, $4, $5, $6)))
FROM orders
WHERE date BETWEEN $1::date AND $2::date
GROUP BY date ORDER BY date;

-- Q3 the on-time rate: the board's Q5, the one shared function orders.OnTimeRate(from, countedThrough)
SELECT count(*) FILTER (WHERE NOT delivered_late), count(*)
FROM orders WHERE status = 'delivered' AND date BETWEEN $1::date AND $2::date;
```

- **Totals are the sum of Q2's rows** (`orders`, `delivered`, `late`), not a fourth query: the day grouping covers every order of the week exactly once. Test invariant: sum of Q1 (drivers + No driver) equals the totals from Q2, for every fixture.
- **A non-driver account that owns an order dated in the week** (a driver whose role was later changed) appears in Q1 through `w.orders IS NOT NULL`, so no order is dropped from the table (contract §3.24 "plus any other account that owns an order dated in the week"). A manager with no orders does not.
- **Per-driver on-time %** is computed in Go from `on_time` and `delivered` with the same integer rounding as Q3: `(200*ok + n) / (2*n)` (half up), `null` when `n = 0`. 3 delivered, 1 late → `(400+3)/6 = 67`; 8 delivered, 2 late → `(1200+8)/16 = 75`.
- Q3 is the board's function so SC-13 (report equals the Today view) holds by construction; it is not derived from Q2 on purpose (D5 of the board design says one function).
- **Order-date key, not delivery day.** An order dated Sunday and delivered Monday is in last week's Q1/Q2/Q3 and never in this week's (SC-12). The `delivered_at` column and `idx_orders_delivered_at` are not used. A delivered order dated tomorrow is excluded by `date <= countedThrough`.
- **Rule note carried from the board design (D6).** An order dated Sunday and delivered Monday has `delivered_late = true` under the rule as stored; SC-12's fixture seeds the row directly (`status='delivered'`, `delivered_at` Monday, `delivered_late=false`) and asserts only what does not depend on the verdict: it is in `last`, counted delivered, on the Sunday point, not in `this`.
- Identifiers are never built from input: the three queries are constants, every value is `$n`.

## 3. Migration plan

| Step | Content | Safe on a populated database? |
|---|---|---|
| Forward | none — no DDL. The only prerequisite, `is_open_late`, is created by the board story's migration (or by this story's backend if it lands first, with the identical file name and body) | Yes. Creating a function takes no lock on `orders` and rewrites nothing |
| Backward | none for this story. Rolling the code back leaves the function in place, harmless | Yes |
| Data | none; no backfill, no seed. Demo orders from the data story already include a full previous week (data ERD: every day `P … D−1`) so `last` is non-empty on a demo install | n/a |

## 4. Data touched and privacy

Reads `orders.date`, `driver_id`, `status`, `delivered_late`, `due_by` and `accounts.id`, `accounts.name`. No customer name, address, email or delivery moment leaves the database in this read. The response is manager-only, `Cache-Control: no-store`.
