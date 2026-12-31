# ERD extension — Order record: delete and delivery panel

Story: `docs/orders/stories/order-record-delete-and-delivery-panel.md` · Requirements: ORD-006, ORD-007 · Extends the `orders` entity (§3.3 of the project ERD).

## 1. Result: no schema change

This story adds no table, no column, no constraint and no index. Everything it needs already exists on `orders`:

| Need of the story | Where it already lives |
|---|---|
| Refuse deleting a delivered order (ORD-006.2) | `orders.status = 'delivered'`; the rule is a condition on the delete statement, not a constraint (a constraint cannot veto a `DELETE` of one row by its own state) |
| Nothing blocks deleting an open order | No table references `orders`: `orders` holds the only foreign key (`driver_id → accounts`), so there is no child row, no `ON DELETE` to choose and no cascade |
| Manager's "Mark delivered" records the assigned driver (ORD-007.3, AC-7) | `orders.driver_id` is not written by deliver, so it stays the delivering driver; the manager's account id is stored nowhere (deliberately: the owner left audit out) |
| Undo clears delivery time and delivered-late mark (ORD-007.3, AC-5) | `delivered_at = NULL`, `delivered_late = false`, `status = 'assigned'`, written in one `UPDATE`; `ck_orders_status_consistent` and `ck_orders_late_only_when_delivered` are evaluated on the finished row |
| "N minutes past its time" (ORD-007.1) | Computed on read from `due_by`, `date`, `settings.day_cutoff` and the business clock; **no column** (a stored figure would be wrong a minute later) |

Rejected alternatives:

- **Soft delete** (`deleted_at`): the story rules it out, and every list, count and weekly `GROUP BY` would need `WHERE deleted_at IS NULL` forever. A hard delete of an open order loses nothing the weekly totals count, because only delivered orders are counted as delivered and they cannot be deleted.
- **A `delivered_by uuid` column**: duplicates `driver_id`, which a delivered order cannot change (409 `DELIVERED_LOCKED`); already rejected by the driver-view design.
- **A `minutes_past` column or view**: stale by definition.

## 2. How the story uses the table

### 2.1 Delete — one conditional statement, no transaction

```sql
DELETE FROM orders WHERE id = $1 AND status <> 'delivered' RETURNING id;
```

- A row came back → `204`.
- No row → one follow-up `SELECT status FROM orders WHERE id = $1`: a row means it is delivered → `409 CONFLICT` (`DELIVERED_LOCKED`); no row → `404 NOT_FOUND`.

Why one conditional statement rather than "read, then delete": under READ COMMITTED a `DELETE` that waits on a row lock re-checks its `WHERE` against the committed new version of the row. So a driver's deliver that commits between the manager's press and the delete makes the delete match nothing, and the order is never lost after it was delivered. The follow-up `SELECT` only chooses the message; if the row vanished or changed in between, the answer is still correct for the instant it is read (404, or 409).

The deliver and undo statements of the driver-view design take `SELECT … FOR UPDATE` first, so a deliver arriving after a delete finds no row and answers 404.

Index: the primary key (`orders_pkey`) serves the `WHERE id = $1`. A non-uuid path value never reaches SQL (404 from the handler).

### 2.2 Manager deliver and undo

Exactly the statements of the driver-view ERD §2.2 and §2.3; the only difference is the permission check on the locked row (manager: `driver_id IS NOT NULL`, else `409 NO_DRIVER`). One rule, written once in `internal/orders`.

### 2.3 `minutesPast` (read path)

Computed in Go by the shared order view builder (the one that already builds `late`), from the row, the `settings` row and `bizclock` — in whole minutes of the day, never `due_by + interval`:

```
open order, date = today, limit = mins(due_by)            when due_by IS NOT NULL
                                 mins(day_cutoff)         when due_by IS NULL
late  = now_min > limit + (grace_minutes if due_by IS NOT NULL else 0)
minutesPast = now_min - limit        only when late; otherwise NULL
```

Grace decides whether the order is late; it is not subtracted from the figure (SC-11: due 10:00, now 10:25 → 25; SC-12: cut-off 18:00, now 18:25 → 25). An open late order dated before today, a delivered order, and an order that is not late all get `minutesPast: null` (SC-13). No query changes: the figure rides on the existing reads (`GET /v1/orders/{id}`, the list, `PUT`, `deliver`, `undo-delivery`, `/me/stops`, the board).

## 3. Migration plan

| Step | Content | Safe on a populated table? |
|---|---|---|
| Forward | none — no DDL | n/a |
| Backward | none — nothing to undo | n/a |
| Data | none. Existing delivered rows already satisfy the constraints the story relies on | n/a |

The story ships as code only; it needs the `orders` and `settings` tables from the `data` story and nothing else.
