# Service contract extension — Driver view: my orders and mark delivered

Story: `docs/orders/stories/driver-view-my-orders-and-mark-delivered.md` · Requirements: ORD-008, ORD-009, ORD-010, ORD-011.

The project contract (`_base`) already defines the endpoints this story needs, with their errors, the shared **Order** shape (§2.7), the error catalog (§2.3) and idempotency (§2.6). This file does not restate them. It (1) fixes four points where the story text and the contract disagree or are silent, (2) lists the endpoints this story **builds and tests** with only what is specific to the driver, and (3) states what the frontend changes when the mock is replaced.

## 1. Decisions

### D1 — Path names: the merged contract wins over the story text

| Story text | Contract (kept) | Reason |
|---|---|---|
| `GET /v1/my-orders` | `GET /v1/me/stops` (§3.22) | The visibility table, the traceability table and the Today-board/Orders designs are written against `/v1/me/stops`; renaming it is a breaking edit of a merged document |
| `POST /v1/orders/{id}/undeliver` | `POST /v1/orders/{id}/undo-delivery` (§3.20) | The order-record story's UI (PR #23) is built to call `/undo-delivery`; two names for one write would mean two handlers or a broken manager button |

Rejected: mounting both names. Two routes for one rule means two test surfaces and a client that can drift; the cost of one rename in the story text is lower. The story file was corrected to the contract names in this PR. The page route stays `/my-orders` (a screen, not an API path).

### D2 — `driverId` on the list is ignored, not refused (SC-8)

§3.22 says any query parameter is `400`. ORD-008 AC-8 and SC-8 require that a request carrying `driverId=<B>` "still returns only A's orders". Decision: `GET /v1/me/stops` accepts exactly one tolerated parameter, `driverId` (any value, including a malformed one), reads nothing from it and answers `200` with the session driver's stops. Every other parameter stays `400 MALFORMED_REQUEST` (`UNKNOWN_PARAMETER`). This is the same rule §3.12 already applies to a driver session. The test is that the response is identical with and without the parameter.

### D3 — Body-less writes ignore `Content-Type`

§2.1 refuses a write whose `Content-Type` is not `application/json`. `deliver` and `undo-delivery` carry no body, so a client has no reason to send one. Decision: for these two endpoints an **empty** body is the only valid body and its `Content-Type` is not checked; a non-empty body (any type) is `400 MALFORMED_REQUEST`. The frontend sends `POST` with no body and no `Content-Type`.

### D4 — A driver's refusals are decided by the locked row, 404 before 403

For `deliver` and `undo-delivery`: unknown or non-uuid id → `404`; existing order that is not the driver's, or has no driver → `403` and nothing changes (ORD-009.4, SC-19, SC-23, SC-28). For `GET /v1/orders/{id}` as a driver the same order is `404` (SC-10; the read never confirms another driver's order exists). The asymmetry is the SRS's own (404 by id, 403 by write); it is kept, not smoothed over.

## 2. Endpoints this story builds

Auth for all four: session cookie, §2.2. `RequireRole` runs first (401 / 403), then the handler applies the per-order scope in SQL. All paths are written as the backend mounts them (no `/api`). Handlers are mounted with one line each in `routes()` of `cmd/api/main.go`, in package `internal/orders`.

### 2.1 `GET /v1/me/stops` — contract §3.22

**Auth** — driver only; manager → `403 PERMISSION_DENIED` (the page shows the access notice); no session → `401 UNAUTHENTICATED`.

**Request** — no body; query: none (D2 tolerates `driverId`).

**Response `200`** — exactly §3.22:

```json
{
  "today": "2026-12-31",
  "figures": { "total": 3, "left": 2, "delivered": 1, "late": 1 },
  "open": [
    { "id": "6f1c…", "code": "#1209", "customer": "Harbour Cafe", "address": "3 Quay Street",
      "driverId": "a1b2…", "driverName": "Priya Nair", "dueBy": "09:00", "date": "2026-12-31",
      "status": "assigned", "late": "overdue", "minutesPast": 12, "items": "2 boxes", "notes": "Ring twice",
      "updated_at": "2026-12-31T03:04:05+00:00" }
  ],
  "delivered": [ /* Order, same shape; status "delivered", late "overdue" only when delivered late, minutesPast null */ ]
}
```

- `open` and `delivered` hold the **Order** of §2.7, no second shape. `dueBy` is `null` for "any time"; `minutesPast` is non-null only for an open late order dated today; `driverName` is the signed-in driver's own name.
- Rules: stops are the orders whose `driver_id` is the session account that are open and dated today or earlier, or delivered and dated today or delivered today; `open` is ordered by `date`, then limit, then `code`; `delivered` by delivery time descending (ERD extension §2.1).
- `figures` are derived from the two arrays after the split; `late` counts `open` items whose `late` is `overdue`. `total = left + delivered`.
- A driver with no stops gets `200` with both arrays empty and all figures `0` (not 404): "No stops are assigned to you yet" is decided by `figures.total = 0`; "All done for today" by `total > 0 && left = 0`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | any query parameter other than `driverId` (`UNKNOWN_PARAMETER`) |
| `UNAUTHENTICATED` | 401 | no valid session |
| `PERMISSION_DENIED` | 403 | a manager |
| `INTERNAL` | 500 | a failed query (details logged, not returned) |
| `UNAVAILABLE` | 503 | the database refused the connection or the process is draining |

Privacy test (SC-34): with drivers A and B holding orders, A's response contains no id, code, customer, address or name belonging to B.

### 2.2 `GET /v1/orders/{id}` as a driver — contract §3.13

Builds the driver arm only (manager arm belongs to "Manager orders"). `200` **Order** when `driver_id` is the session account; otherwise `404 NOT_FOUND` — another driver's order, an unassigned order, an unknown or non-uuid id alike (same body, so the three cannot be told apart). `401` without a session. No parameters (`400` for any).

### 2.3 `POST /v1/orders/{id}/deliver` — contract §3.19

**Auth** — a driver for their own order; a manager for any order that has a driver. **Request** — no body (D3).

**Behaviour (the part Dev must not get wrong)**

1. One transaction; `SELECT … FOR UPDATE` on the order row first (ERD extension §2.2).
2. Permission from the locked row (D4): driver and `driver_id` ≠ session or null → `403`; manager and no driver → `409 CONFLICT` (`NO_DRIVER`).
3. Already delivered → `200` with the same order; `delivered_at` and `delivered_late` are not rewritten, `updated_at` does not move (SC-18, SC-31).
4. Otherwise set `status='delivered'`, `delivered_at = bizclock.Now()` (never a client value — the endpoint reads no input), `delivered_late` per ORD-009.2: true when the order's date is before the delivery day, or it is the delivery day and the delivery minute (cut to the whole minute) is later than the limit (`dueBy` + grace, or `dayCutoff` with no grace). SC-16 (due 10:00, grace 10, 10:30 → late), SC-17 (10:05 → not late), SC-25 (dated yesterday, 08:00 today → late).
5. `driver_id` is never written: a manager's press records the assigned driver (SC-26).

**Response `200`** — **Order** with `status: "delivered"`, `late: "overdue"` iff delivered late, `minutesPast: null`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | a non-empty body |
| `UNAUTHENTICATED` | 401 | no session (SC-21) |
| `PERMISSION_DENIED` | 403 | a driver and the order is not theirs or has no driver; nothing changes (SC-19, SC-23) |
| `NOT_FOUND` | 404 | unknown or non-uuid id (SC-33) |
| `CONFLICT` | 409 | a manager and the order has no driver (`NO_DRIVER`) |
| `INTERNAL` / `UNAVAILABLE` | 500 / 503 | failed query / refused connection |

### 2.4 `POST /v1/orders/{id}/undo-delivery` — contract §3.20

**Auth** — a driver for their own order; a manager for any. **Request** — no body (D3).

**Behaviour** — locked row; driver and not theirs → `403` (also when the order is not delivered, SC-28); delivered → one `UPDATE` sets `status='assigned'`, `delivered_at=NULL`, `delivered_late=false`, `driver_id` untouched; not delivered → `200` unchanged. Response `200` **Order** (`status: "assigned"`, `late`/`minutesPast` recomputed by the rule now, so an undone earlier-dated order comes back `overdue`).

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | a non-empty body |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / a driver and not their order |
| `NOT_FOUND` | 404 | unknown or non-uuid id |
| `INTERNAL` / `UNAVAILABLE` | 500 / 503 | failed query / refused connection |

### 2.5 Every other order write by a driver — contract §3.16–3.18

Not built here (the manager story owns `POST`/`PUT`/`DELETE /v1/orders`), but this story's tests pin the driver arm: `PUT /v1/orders/{id}` (SC-20, own order's address), `POST /v1/orders` and `DELETE /v1/orders/{id}` as a driver answer `403 PERMISSION_DENIED`, decided by `RequireRole(manager)` before any lookup, so the answer is the same for an own, another's and a missing id; no session → `401`.

## 3. Frontend change when the mock is replaced (departures from the mock)

The mock (`src/lib/mock/driver-view-my-orders-and-mark-delivered.ts`) works on the browser's board store: it lists orders from `useBoard`, decides late and the delivery day with the device clock (`lib/orders.ts`) and "delivers" by writing a locally recomputed order. That is unsound against the contract in four ways, so the shape is **not** carried over:

| Mock behaviour | Real behaviour | Frontend change |
|---|---|---|
| Orders come from the shared board store, filtered by `driverId` in the browser | The server returns only the driver's stops, already split | New `src/lib/my-stops.ts`: `useMyStops()` reads `GET /api/v1/me/stops` and returns `{ today, figures, open, delivered, loading, error }`; `MyOrders.tsx` stops calling `useBoard` for stops |
| `now`/`rules` from the device decide late and "delivered today" | `late`, `minutesPast` and the day split are the server's (SRS Correctness NFR) | `StopLists.tsx` shows `order.late` / `order.minutesPast` (the same tag the Today board uses) instead of `isLate`/`minutesOver`; the date line and the ring come from `today` and `figures` |
| Delivered list sorted by deadline; counts computed by filtering | Delivered most recent first; counts are `figures` | Remove the client sorting and counting; the card is `open[0]`, "After that" is `open.slice(1)` |
| `sendDeliver/sendUndo` return `void` after a 700 ms timer and an `navigator.onLine` check | Real `fetch` | `sendDeliver(id)` → `POST /api/v1/orders/{id}/deliver`, `sendUndo(id)` → `POST …/undo-delivery`, no body, `credentials: "same-origin"`; any non-2xx or network error rejects, which `useStopSave` already turns into "Not saved. Check your signal and try again." |

After every write — success **or** failure — the hook refetches `GET /v1/me/stops`: on success it moves the stop and updates the counts; on 403/404 (the manager reassigned or deleted it, SC-33) the stop disappears on that read while the not-saved message stays under the pressed stop. The list is also re-read on window focus. `useStopSave` (pending, press guard, `aria-busy`) is kept unchanged. A `401` on any call sends the person to `/sign-in` through the existing session handling. The mock module and its imports are deleted in the backend step; `lib/orders.ts` helpers still used by other stories stay.

## 4. Requirement → endpoint

| Requirement | Endpoint |
|---|---|
| ORD-008 (list, AC-1…AC-9, AC-12, AC-13, privacy) | §2.1 |
| ORD-008 AC-10, AC-11 | §2.2; the access notice is the page's `RequireRole` plus §2.1's 403 |
| ORD-009 | §2.3, §2.5 |
| ORD-010 | §2.4 |
| ORD-011 | §2.3 and §2.4 failure behaviour; §3 (pending and not-saved states are frontend-only) |
| ORD-007 AC-7 | §2.3 step 5 |

Contract evolution: no change to the shape of any shared object; D2 and D3 only define behaviours §3.22 and §2.1 left open, so nothing a merged consumer reads changes.
