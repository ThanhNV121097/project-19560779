# ERD extension — Driver view: my orders and mark delivered

Story: `docs/orders/stories/driver-view-my-orders-and-mark-delivered.md` · Requirements: ORD-008, ORD-009, ORD-010, ORD-011 · Extends the `orders` entity (§3.3 of the project ERD).

## 1. Result: no schema change

This story adds no table, no column, no constraint and no index. Everything it reads or writes already exists on `orders`:

| Need of the story | Where it already lives |
|---|---|
| Whose stop it is | `orders.driver_id` — the session account is matched in SQL, never a request value (ORD-008.3) |
| Delivering driver (ORD-009.2, ORD-007 AC-7) | `orders.driver_id` itself. A delivered order's driver cannot change (409 `DELIVERED_LOCKED`), so a second "delivered by" column could only disagree with it. A manager's press records the assigned driver by simply not touching `driver_id` |
| Delivery time | `orders.delivered_at` (`timestamptz`, server clock via `bizclock.Now()`) |
| Delivered-late verdict | `orders.delivered_late` (`boolean`, stored at the moment of delivery) |
| Delivery day ("delivered today") | the business-zone day of `delivered_at`, cut by `bizclock` into a `[start, next start)` range passed as parameters |
| Late flag and minutes past of an open stop | computed on read from `settings` and the business clock; no column |

Rejected alternative: a `delivered_by uuid` column (a literal reading of "stamps the delivering driver"). It would duplicate `driver_id`, need its own consistency check and give the weekly report two sources for one fact.

## 2. How the story uses the existing table

### 2.1 The driver's list — `GET /v1/me/stops`

One query for the signed-in account `$driver`, with `$today`, `$day_start`, `$next_day_start`, `$now_min` computed by `bizclock`:

```sql
SELECT … FROM orders o JOIN settings s ON s.id = 'rules'
WHERE o.driver_id = $driver
  AND ( (o.status <> 'delivered' AND o.date <= $today)
     OR (o.status = 'delivered' AND (o.date = $today
                                     OR (o.delivered_at >= $day_start AND o.delivered_at < $next_day_start))) )
```

The result is split in the application into `open` (sorted by `date`, then limit in integer minutes `mins(due_by) + grace_minutes`, or `mins(day_cutoff)` with no grace when `due_by IS NULL`, then `code`) and `delivered` (by `delivered_at` descending). Limits are compared as integer minutes of the day, never `due_by + interval` (the late-arithmetic trap in §3.3 of the project ERD).

Index: `idx_orders_driver_id_date (driver_id, date)` narrows the scan to one driver's rows (a driver has dozens of rows a day, a few thousand in a year); the delivered-yesterday-but-delivered-today arm is a filter over those rows, so no new index is justified. The query is bounded by one driver's open backlog plus one day, so it is not paged.

### 2.2 Delivering — `POST /v1/orders/{id}/deliver`

One transaction, one row lock:

1. `SELECT … FROM orders WHERE id = $1 FOR UPDATE` (the lock makes two simultaneous presses serial; the second sees `delivered` and returns the first one's order).
2. Permission by the locked row: driver → `driver_id = $session` else 403; manager → `driver_id IS NOT NULL` else 409 `NO_DRIVER`.
3. Already `delivered` → return unchanged (idempotent, first `delivered_at` kept).
4. `UPDATE orders SET status = 'delivered', delivered_at = $now, delivered_late = $late WHERE id = $1`, where `$now` is `bizclock.Now()` and `$late` is computed in Go from the locked row and the `settings` row: `date < $delivery_day OR (date = $delivery_day AND $now_min > mins(due_by) + grace_minutes)` for an order with a time, `… > mins(day_cutoff)` without one. A future-dated order delivered early is not late. `driver_id` is not written.

The existing constraints are the backstop: `ck_orders_status_consistent` (delivered needs a driver and `delivered_at`), `ck_orders_late_only_when_delivered`.

### 2.3 Undoing — `POST /v1/orders/{id}/undo-delivery`

Same lock and permission shape. A delivered order becomes `UPDATE orders SET status = 'assigned', delivered_at = NULL, delivered_late = false WHERE id = $1` in one statement (the checks are evaluated on the finished row). A non-delivered order is returned unchanged. `driver_id` is not touched. `updated_at` moves by the existing trigger on every real change; an idempotent no-op writes nothing.

## 3. Migration plan

| Step | Content | Safe on a populated table? |
|---|---|---|
| Forward | none — no DDL | n/a |
| Backward | none — nothing to undo | n/a |
| Data | none; existing rows already satisfy the constraints the story relies on | n/a |

The story ships as code only. Because there is no migration, it has no ordering dependency with the `data` story's migrations beyond "the `orders` and `settings` tables exist".

## 4. Consistency and privacy notes

- **Concurrency.** Deliver and undo lock the order row (`FOR UPDATE`); reassigning a driver (`PUT /v1/orders/{id}`, manager) and deleting take the same lock in their own transactions. A driver pressing while the manager reassigns therefore sees either the old state (success) or the new one (403, order no longer theirs) and never a half state; a deleted order gives 404.
- **Privacy (ORD NFR, SC-34).** The list query is filtered by `driver_id = $session` in SQL; no other driver's `name` can be joined into the response. The only driver name present is the signed-in driver's own, as `driverName`.
- **Delivery day is derived, not stored.** Storing `delivered_on date` would freeze a zone decision; `bizclock` computes the range from `delivered_at` each time, as the board and the Orders `deliveredOn` filter already do, so the three screens cannot disagree.
