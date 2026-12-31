# Service contract extension — Order record: delete and delivery panel

Story: `docs/orders/stories/order-record-delete-and-delivery-panel.md` · Requirements: ORD-006, ORD-007.

The project contract (`_base`) defines the endpoints, the **Order** shape (§2.7), the error catalog (§2.3), idempotency (§2.6) and the SC-by-SC rules. The driver-view extension already fixed the behaviour of `deliver` and `undo-delivery` (its §2.3, §2.4, D3, D4). This file does not restate them. It (1) settles who builds which route, (2) pins the points the contract leaves open for this story, (3) lists the endpoints with only what is specific to the manager, and (4) states what the frontend changes when the mock is replaced.

## 1. Decisions

### D1 — Route ownership: one route, one story

| Route | Built by | This story |
|---|---|---|
| `DELETE /v1/orders/{id}` (§3.18) | **this story**, as its own handler in `internal/orders`, mounted with one line in `routes()` of `cmd/api/main.go` | builds and tests it |
| `POST /v1/orders/{id}/deliver` (§3.19), `POST /v1/orders/{id}/undo-delivery` (§3.20) | the driver-view story (one handler for both roles, its §2.3/§2.4) | adds the **manager arm** tests (§3 below). If this story's backend is built first, it builds the handlers exactly as the driver-view design says and the other story skips them. Before mounting, Dev greps `routes()` for `/deliver` and `/undo-delivery`: **never mount a pattern twice** (Go's mux panics at start on a duplicate) |
| `GET /v1/orders/{id}` manager arm, `PUT`, `POST`, list | "Manager orders: add, edit and assign" | none; relies on `GET /v1/orders/{id}` carrying `driverName`, `late`, `minutesPast` |

`DELETE` is **not** routed through the generic `internal/collections` writer: it needs the conditional statement of ERD §2.1 and its own 409. The collections transport must not register `DELETE /v1/orders/{id}`; the manager story's backend is told so by this line.

### D2 — Order of checks on delete

`RequireRole(manager)` first (401 no session, 403 driver — the same answer for an existing, another's or a missing id, because the role gate runs before any lookup). Then the id (a non-uuid is `404`, §3 preamble), then the conditional delete (ERD §2.1): row gone → `204`; delivered → `409`; absent → `404`. Never `403` for a missing order.

### D3 — Body-less writes

`DELETE`, `deliver` and `undo-delivery` accept an **empty** body only; a non-empty body or any query parameter is `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD` / `UNKNOWN_PARAMETER`). `Content-Type` is not checked (same as driver-view D3). The frontend sends no body.

### D4 — The `NO_DRIVER` message gets a fixed text

§3.19 names only the code. The mock shipped a message and SC-19 requires the refusal to "name that a driver is needed". Decision: `409 CONFLICT`, `details[0] = {code:"NO_DRIVER"}`, `message: "A driver is needed before an order can be marked delivered."`. It joins the word-for-word messages of §2.3 (the UI shows `error.message`). Nothing changes in the order.

### D5 — `minutesPast` is defined here, once

The field exists in §2.7 but its arithmetic was described only in words. Definition (ERD §2.3): non-null only for an **open** order, **dated today**, that is **late** by BOARD-001; value = whole minutes between now (cut to the minute, business zone) and its limit, where the limit is `dueBy` (grace not subtracted) or `dayCutoff` for an order with no time. Always an integer ≥ 1 when present. A delivered order, an order dated earlier or later, and an order not yet late are `null`. The panel's "N minutes past its time" and the board's "+N min" read this one field. A mismatch between them is a bug in the one function that builds it, which Dev writes once in `internal/orders` (the driver-view and board stories reuse it; whichever backend lands first creates it).

## 2. Endpoint this story builds

### 2.1 `DELETE /v1/orders/{id}` — contract §3.18

**Auth** — manager. **Request** — no body, no query (D3). **Success** — `204`, empty body.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | a non-empty body or any query parameter |
| `UNAUTHENTICATED` | 401 | no valid session |
| `PERMISSION_DENIED` | 403 | a driver (decided before any lookup) |
| `NOT_FOUND` | 404 | no order with that id, or an id that is not a uuid |
| `CONFLICT` | 409 | `details[0].code = DELIVERED_LOCKED`, message exactly `"A delivered order stays in the records."`; the order remains |
| `INTERNAL` | 500 | a failed query (details logged, never returned) |
| `UNAVAILABLE` | 503 | the database refused the connection or the process is draining |

Not idempotent in the HTTP sense, by design: a second delete of a deleted id is `404` (the dialog of a second tab shows the server's message and stays open). Repeating it deletes nothing else.

## 3. Manager arm of deliver and undo (tests owned here)

Contract §3.19 and §3.20 as restated by driver-view §2.3/§2.4, with D4 above. What this story's tests pin, in manager terms:

| SC | Request | Expected |
|---|---|---|
| SC-8, SC-15 | manager `POST /deliver` on an assigned open order of Priya | `200`, `status: "delivered"`; reading the row shows `driver_id` = Priya, and no column holds the manager's id |
| SC-9, SC-14 | manager `POST /undo-delivery` on a delivered-late order | `200`, `status: "assigned"`, `late` recomputed by the rule now (an open earlier-dated order comes back `overdue` as an *open* late order, not as "Delivered late"), `delivered_at` NULL and `delivered_late` false in the row |
| SC-16 | manager deliver; the request carries a `Date` header or any time value in the body | the body is refused (`400`); the stored delivery time is the server's `bizclock.Now()` |
| SC-17 | deliver twice | both `200`, `delivered_at` and `updated_at` of the first press unchanged |
| SC-18 | driver `POST /undo-delivery` on another driver's order → `403`; no session → `401`; unknown id → `404`; manager on an unknown id → `404` | nothing changes |
| SC-19 | manager deliver on an order with no driver | `409 NO_DRIVER`, D4 message, row unchanged |

## 4. Order shape used by the panel

The panel reads the **Order** of §2.7 as is, no second shape: `status`, `late`, `minutesPast`, `driverId`, `driverName`. No field is added. The panel's two lines map as: status badge ← `status` plus `late` ("Late" for an open order, "Delivered late" for a delivered one); driver ← `driverName` or "No driver yet" when `null`; figure ← `minutesPast` when non-null.

## 5. Frontend change when the mock is replaced (departures from the mock)

The mock (`src/lib/mock/order-record-delete-and-delivery-panel.ts`) writes through the browser's board store, decides `late`, `minutesPast` and the delivered-late verdict with the device clock (`lib/orders.ts`: `deliver`, `undoDeliver`, `minutesOver`), and takes the driver's name from the accounts list. Against the contract that is wrong in three ways, so its shape is **not** carried over; the visible components and words stay.

| Mock behaviour | Real behaviour | Frontend change |
|---|---|---|
| `deliverOrder(order, rules, now)` computes the delivered order locally and saves it | The server decides state, delivery time and delivered-late (SC-16) | `src/lib/order-record.ts`: `orderActions` becomes `{ deliver(id), undo(id) }` → `POST /api/v1/orders/{id}/deliver` and `/undo-delivery`, no body, `credentials: "same-origin"`, resolving to the returned **Order** |
| `minutesPast(order, rules, now)` from the device clock | `order.minutesPast` from the server (D5) | `OrderStatePanel` drops its `rules` and `now` props and reads `order.minutesPast`; shows `{minutesPast} minutes past its time` when it is a number. `OrderRecord.tsx` stops reading `useBoard` for `accounts`, `rules` and `now`; the driver line is `item.driverName` (`null` → "No driver yet"). The badge shows the server's `status` and `late`, not `statusOf`/`isLate` of `lib/orders.ts` |
| `removeOrder` refuses a delivered order in the browser, then deletes from the local store | The server refuses (409) and the message is its own | `deleteOrder(order)` → `deleteRecord("orders", order.id)` of the data layer (`DELETE /v1/orders/{id}`, resolves on `204`); the browser check on `statusOf` is removed. A failure is an `ApiError` whose `message` is the server's (data design §3.5), which `failureText` already prints. The "Delivered" 409 therefore reaches the dialog without a client rule |
| Local store makes every view update at once | Views read the server | After a successful `deliver` / `undo`, the hook caches must refetch. The data layer's counter bump is private, so add **one additive export** to `src/data/index.ts`: `refetch(name: string): void` — bumps the same per-collection counter a successful `saveRecord`/`deleteRecord` bumps, so every mounted `useRecord`/`useCollection` on `orders` re-reads. `order-record.ts` calls `refetch("orders")` after a 2xx. A failure bumps nothing and the panel keeps its status (SC-20) |

Unchanged: the dialog and panel markup and wording, the pending labels ("Deleting…", "Marking…", "Undoing…"), the disabled-while-sending guard (`busy` ref in the panel, `sending` in the dialog) which with server idempotency makes SC-17 and SC-20 hold, `removeDialog` on `ListPage`/`RecordPage`, the `deleted` note on the list. The mock module is deleted; `src/test/order-record.test.ts` is rewritten to stub `fetch` (204 for delete, 409 `DELIVERED_LOCKED` message shown, deliver/undo responses applied, `refetch` called only on success).

The Today board and `/my-orders` pick the change up on their next read (their own hooks, 60 s and on focus), as SC-8 states.

## 6. Requirement → endpoint

| Requirement | Endpoint / rule |
|---|---|
| ORD-006 AC-1, AC-2, AC-3, AC-4 (SC-1…SC-7, SC-21) | §2.1; AC-2 is frontend only (no request on cancel) |
| ORD-007.1 (SC-11…SC-13) | `minutesPast` on **Order** (D5, ERD §2.3) via `GET /v1/orders/{id}` |
| ORD-007.2 (SC-10) | frontend only: no driver → no button; server D4 is the backstop |
| ORD-007.3, AC-1, AC-2, AC-5, AC-7 (SC-8, SC-9, SC-14…SC-17) | §3, `deliver`/`undo-delivery` of driver-view §2.3/§2.4 |
| ORD-007.4 (SC-18, SC-19) | §3 |

## 7. Contract evolution

No shape of any merged object changes. Added: the message text of `NO_DRIVER` (D4), the arithmetic of `minutesPast` (D5), the body-less rule for `DELETE` (D3), route ownership (D1), and one frontend export `refetch` (§5). Nothing a merged consumer reads moves.
