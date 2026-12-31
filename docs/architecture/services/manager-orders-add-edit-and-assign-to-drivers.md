# Service contract extension — Manager orders: add, edit and assign to drivers

Story: `docs/orders/stories/manager-orders-add-edit-and-assign-to-drivers.md` · Requirements: ORD-001 to ORD-005.

The project contract (`_base`) already defines the endpoints (§3.12 to §3.17, §3.21), the **Order** shape (§2.7), the error catalog (§2.3), pagination (§2.4) and the validation boundary (§2.5). This file does not restate them. It (1) settles who builds which route and one place where the merged text and the story disagree, (2) pins the points the contract leaves open, (3) lists the endpoints this story builds with only what is specific to the manager, (4) says what the frontend changes when the mock is replaced, and where the mock was wrong, and (5) maps every SC to a test.

## 1. Decisions

### D1 — The order list is manager-only (merged §3.12 narrowed)

Merged §3.12 says "any session: a driver sees only their own orders". ORD-001 AC-11 and SC-11 say a driver opening `/orders` gets "the API answers 403". Both cannot hold for `GET /v1/orders`. Decision: **`GET /v1/orders` is manager-only** (`RequireRole("manager")`: 401 no session, 403 driver, before any query). A driver reads orders through `GET /v1/orders/{id}` (own order, else 404, built by the driver-view story) and `GET /v1/me/stops`. Why: the SRS sentence is explicit and testable; a driver's own-orders list would duplicate `/v1/me/stops` with a worse shape (no open/delivered split, no figures) and a second route to keep private. DATA-004.1 ("each person reads only theirs") still holds: a driver reads none of another's, and reads their own by id and by stops.

Effects: the visibility table row "orders read" is read as "list: manager; by id: own orders for a driver"; the `driverId` sentence "ignored for a driver session" in §3.12 no longer applies (no driver reaches it). Cost: any driver screen that still lists orders through `useCollection("orders")` gets 403 until the driver-view backend replaces it with `/v1/me/stops`; that story's frontend change does exactly that, so the gap is only between two merges. Rejected: keeping the driver's own-orders list and weakening SC-11 to "the page shows the notice" — it breaks an acceptance criterion that the SRS words as an API answer.

### D2 — Route ownership: one route, one story

| Route | Built by | This story |
|---|---|---|
| `GET /v1/orders` (§3.12), `GET /v1/orders/dates` (§3.14), `GET /v1/orders/next-code` (§3.15), `POST /v1/orders` (§3.16), `PUT /v1/orders/{id}` (§3.17), `GET /v1/orders/export` (§3.21) | **this story**, package `internal/orders` | builds and tests them |
| `GET /v1/orders/{id}` (§3.13) | **one handler, both arms**: manager sees any order, a driver only `driver_id = <session>` else `404`. The driver-view story owns the driver arm's tests, this story the manager arm's | whichever backend lands first writes the handler with **both** arms; the other skips it. Before mounting, Dev greps `routes()` for `GET /v1/orders/{id}` — Go's mux **panics at start** on a duplicate pattern |
| `DELETE /v1/orders/{id}`, `POST …/deliver`, `POST …/undo-delivery` | order-record and driver-view stories | none. `internal/collections` must not register `DELETE /v1/orders/{id}` |
| `GET /v1/me/stops` | driver-view | none |

Literal routes (`/v1/orders/dates`, `/next-code`, `/export`) and `/v1/orders/{id}` coexist: Go 1.22 prefers the more specific pattern, so an id can never shadow them, and `dates`, `next-code`, `export` are never valid uuids.

`internal/collections` (created by the auth story) supplies the query parser (`page`, `limit` clamp, `q`, `search`, repeated values, `sort` whitelist, `UNKNOWN_PARAMETER` → 400) and the `{items,total,page,limit}` envelope. Orders builds its own SQL (ERD §2) and mounts its routes itself, one line per route group in `routes()` of `cmd/api/main.go`, e.g. `mux.Handle("GET /v1/orders", auth.RequireRole("manager")(orders.List(pool)))`.

Shared code, created by the first backend to land and reused by the rest (greps for each name first; never a second copy): `internal/orders/late.go` (`Rules`, `LoadRules`, `Evaluate`, `DeliveredLate`, exactly as the board design D2 specifies) and `internal/orders/view.go`:

```go
// One per request: the rule and the clock, read once, so a list never mixes two instants.
type Moment struct { Today string; NowMin int; Rules Rules }
// Wire shape of services §2.7; pointer fields are JSON null, never omitted.
type Order struct { ID, Code, Customer, Address string; DriverID, DriverName, DueBy *string
    Date, Status, Late string; MinutesPast *int; Items, Notes string; UpdatedAt time.Time }
func (m Moment) View(r Row) Order   // Row = the columns of ERD §2.1's SELECT
```

`late`, `minutesPast` and `driverName` come from `View`; no handler computes them itself. The story text says the late flag "reads false until the board lands": that is not built. `Evaluate` is fully specified (board D2), so this story ships the real flag and the `late` filter; there is no stub to remove later.

### D3 — Order of checks (every write)

`RequireRole(manager)` first (401, then 403 for a driver — the same answer for an own, another's and a missing id, and before the body is read) → `Content-Type: application/json` and a JSON **object** body (`400 MALFORMED_REQUEST`) → for `PUT`: an id that is not a uuid or names no order (`404`) → field validation, **every** wrong field listed in one `422` in the order `code, customer, address, date, dueBy, driverId, items, notes`, then any key outside the schema (`UNKNOWN_FIELD`) → driver check (`422 NOT_A_DRIVER`) → state rule (`409 DELIVERED_LOCKED`) → write. A wrong JSON type of a field is `422 INVALID_TYPE` naming it (collection-write exception, §2.5), not `400`. `null` for a required field (`customer`, `address`, `date`, and `code` on `PUT`) is `REQUIRED`; `null` for `items` or `notes` is `INVALID_TYPE`; `null` or `""` for `dueBy` and `driverId` clears them.

### D4 — Field rules, messages and the 409's field

| Field | Rule (after trimming; length counted in characters) | `details[].code` | Message (shown verbatim by the UI) |
|---|---|---|---|
| `code` | `PUT` only; 1–12; unique among orders (case-sensitive, as the unique index) | `REQUIRED`, `TOO_LONG`, `ALREADY_USED` | `Order is needed.` / `Order is at most 12 characters.` / `Another order already has this number.` |
| `customer` | 1–60 | `REQUIRED`, `TOO_LONG` | `Customer is needed.` / `Customer is at most 60 characters.` |
| `address` | 1–120 | `REQUIRED`, `TOO_LONG` | `Address is needed.` / `Address is at most 120 characters.` |
| `date` | a real calendar date `YYYY-MM-DD` (`2026-02-30` refused) | `REQUIRED`, `INVALID_FORMAT` | `Delivery date is needed.` / `Delivery date must be a date such as 2026-12-31.` |
| `dueBy` | `^([01][0-9]\|2[0-3]):[0-5][0-9]$` or empty/null | `INVALID_FORMAT` | `Deliver by must be a time such as 14:30.` |
| `driverId` | empty/null, or the uuid of an account whose role is `driver`; a non-uuid string, an unknown id and a manager's id are all the same refusal | `NOT_A_DRIVER` | `Choose one of the drivers.` |
| `items` | 0–80 | `TOO_LONG` | `What is in it is at most 80 characters.` |
| `notes` | 0–200 | `TOO_LONG` | `Note for the driver is at most 200 characters.` |

Every string with a NUL character is `INVALID_FORMAT` on its field (Postgres refuses it; it must not become a 500). `items` and `notes` are trimmed like the others (the contract names only the first five; this adds, never removes). Boundary: 60 / 120 / 80 / 200 / 12 accepted, one more refused. Unknown key: `{field:<key>, code:"UNKNOWN_FIELD", message:"<key> is not a field of an order."}`.

`409` has `details = [{field:"driverId", code:"DELIVERED_LOCKED", message:"A delivered order cannot be reassigned. Undo the delivery first."}]` and the same `error.message`. The `field` is additive to §2.3.1 and lets the dialog put the sentence under Driver, as the mock did.

### D5 — A no-op save writes nothing

`PUT` whose resulting values equal the stored ones sends no `UPDATE`: `200` with the current order, `updated_at` unchanged. The Orders screen sends the full form on every save, and the data layer round-trips whole records; without this a "Save changes" with no change would reorder a list sorted by `updated_at`. A delivered order's current `driverId` sent unchanged is such a no-op for that field (§3.17).

### D6 — Export is one code path for both buttons, and a mid-stream failure is not a short file

"Export all" calls `GET /v1/orders/export` with the screen's filters, `q`, `search` and `sort` and **no** `page`/`limit`; "Export these N" sends the same plus `page` and `limit` of the table. The row count and the rows come from one snapshot (ERD §2.5), so `X-Row-Count` equals the data rows. If the query fails **after** the headers went out the status cannot change; the handler then aborts the connection (`panic(http.ErrAbortHandler)`) so the browser's `fetch` rejects and no truncated file is ever presented as complete. A failure before the first byte is the normal `500 INTERNAL` envelope. `Cache-Control: no-store`. A value that starts with `=`, `+`, `-` or `@` is prefixed with `'` as §3.21 says; **a leading tab or carriage return is prefixed the same way** (spreadsheets treat those as formula starts too; this adds to the contract, never removes).

### D7 — The preview code and the dates are reads, not reservations

`GET /v1/orders/next-code` and `GET /v1/orders/dates` have the response shapes of §3.15 and §3.14 unchanged, answer `400` to any query parameter, take no lock, and are `Cache-Control: no-store`. `POST` ignores any `code` in the body (§3.16), so a dialog that sends the preview back cannot collide; the response carries the code actually saved (SC-30).

## 2. Endpoints this story builds

Auth for all: session cookie (§2.2). Paths as mounted (no `/api`). `INTERNAL` (500, a failed query or transaction, details logged) and `UNAVAILABLE` (503, refused connection or draining) are possible on every endpoint and not repeated.

### 2.1 `GET /v1/orders` — contract §3.12

**Auth** — manager (D1). **Request** — query parameters exactly those of §3.12 (`page`, `limit`, `q`, `search`, `status`, `driverId`, `late`, `date`, `date_from`, `date_to`, `deliveredOn`, `code`, `customer`, `address`, `items`, `notes`, `dueBy`, `sort`); anything else is `400 UNKNOWN_PARAMETER`. Filters combine with AND, repeated values of one filter with OR; an empty value filters nothing. **Response `200`** `{items:[Order], total, page, limit}`; each item is the full **Order** with `driverName`, `late` (`overdue` for an open late order and for a delivered-late one), `minutesPast`.

Behaviour pinned for the tests:

- Search ignores case and accents and matches over **every** order, not the page (SC-3: `1109` finds `#1109`). `q` that is only spaces filters nothing. `%`, `_` and `\` in `q` are literal characters.
- `late=overdue` lists open orders past their limit (BOARD-001) and delivered-late ones; `late=ok` is the complement (SC-6).
- `deliveredOn=<day>` lists orders whose recorded delivery moment falls in that business day, whatever their `date` (SC-13); an open order never matches. `status=delivered&deliveredOn=<today>` is the board's link.
- `status=waiting` is "No driver" (SC-5); `driverId=<uuid>` lists that driver's orders on every page (SC-4).
- Sorting is the whitelist of ERD §2.1 and covers all pages (SC-7). `limit` over 100 is clamped to 100 and the response says `limit: 100`.
- 45 orders, `limit=20`: pages 1–3 hold 20, 20 and 5, `total: 45` (SC-2).

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | unknown parameter |
| `VALIDATION_FAILED` | 422 | `page`/`limit` not a positive integer; a date that is not a real `YYYY-MM-DD`; `status` or `late` outside its set; `driverId` not a uuid; `sort` or `search` names a field outside the lists; `dueBy` not `HH:MM` |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / a driver (SC-11) |

### 2.2 `GET /v1/orders/{id}` — contract §3.13, manager arm

**Auth** — any session (D2). Manager: `200` **Order** for any id. `404 NOT_FOUND` for an unknown or non-uuid id (a driver also for another's or an unassigned order). No parameters (`400` for any). Used by `/orders/:id` and the Edit dialog's reload; SC-36 is the unknown-id page.

### 2.3 `GET /v1/orders/dates` and `GET /v1/orders/next-code` — contract §3.14, §3.15

**Auth** — manager. Shapes and queries: ERD §2.2. Errors: `400` (any parameter), `401`, `403`. `dates` is at most 31 strings, newest first, `[]` with no orders; `next-code` is `{ "code": "#1001" }` with no orders and one above the highest `#<number>` otherwise (SC-25).

### 2.4 `POST /v1/orders` — contract §3.16

**Auth** — manager. **Request** — `customer`, `address`, `date` required; `dueBy`, `driverId`, `items`, `notes` optional; `code` accepted and ignored; the §2.5 read-only echoes accepted and ignored; any other key `422 UNKNOWN_FIELD`. Field rules: D4. **Success** — `201`, `Location: /v1/orders/{id}`, **Order** (`status` `assigned` with a driver, else `waiting`; `late` and `minutesPast` computed now). Allocation and locking: ERD §2.3.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong content type, body not an object |
| `VALIDATION_FAILED` | 422 | D4: `REQUIRED`, `TOO_LONG`, `INVALID_FORMAT`, `INVALID_TYPE`, `NOT_A_DRIVER`, `UNKNOWN_FIELD` — SC-22 (empty customer and address), SC-26 (61 characters → `customer`), SC-29 (`25:99` → `dueBy`), SC-42/SC-43 (`driverId`) |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / a driver (SC-27); nothing is saved |

### 2.5 `PUT /v1/orders/{id}` — contract §3.17

**Auth** — manager. **Request** — partial: absent = unchanged, `null`/`""` clears `driverId` and `dueBy`; writable fields are those of 2.4 plus `code` (unique, 1–12). `status`, `late`, `minutesPast`, `driverName`, `id`, `updated_at` are echoes and **cannot change state** (SC-38: `status:"delivered"` leaves the order as it was). **Success** — `200` **Order**, `updated_at` moved unless D5.

Rules: giving a driver to an open order makes it `assigned`, clearing it makes it `waiting` (SC-40, SC-41); a delivered order stays `delivered` and a change or clear of its `driverId` is `409` (SC-44), after an undo it is accepted and the status is `assigned` (SC-45, the undo itself is the order-record/driver-view endpoints, tests seed the open state directly). Editing a delivered order's address, time, items, notes, code, customer or date is accepted and never rewrites its stored delivered-late verdict. Concurrent saves: row lock, last write wins.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong content type, body not an object |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / any driver, even for their own order (SC-37) |
| `NOT_FOUND` | 404 | unknown or non-uuid id (checked before field validation) |
| `VALIDATION_FAILED` | 422 | D4; `code` held by another order → `{field:"code", code:"ALREADY_USED"}` (SC-35); `driverId` unknown or a manager's account → `NOT_A_DRIVER` (SC-42, SC-43) |
| `CONFLICT` | 409 | `DELIVERED_LOCKED`, D4 (SC-44); nothing changes |

### 2.6 `GET /v1/orders/export` — contract §3.21

**Auth** — manager. **Request** — the list's parameters (2.1); `page` and `limit` together or not at all (`422` naming the missing one). **Success** — `200 text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="orders-<business today>.csv"`, `X-Row-Count: <N>`, `Cache-Control: no-store`, body starting with the UTF-8 byte-order mark `EF BB BF`. Header row `Order,Date,Deliver by,Customer,Address,What is in it,Driver,Status,Late,Note`; one row per order, in the list's sort. `Driver` is `driverName` or empty; `Status` is `No driver` / `Assigned` / `Delivered`; `Late` is `Yes` when `late` is `overdue`, else `No` (an open late order, or a delivered-late one); `Date` is `YYYY-MM-DD`; `Deliver by` is `HH:MM` or empty. Quoting: a value with a comma, a double quote, a CR or LF is wrapped in `"` with `"` doubled (SC-19); neutralising: D6 (SC-18). Lines end with CRLF. Written with a hand-written `csv` encoder over the streamed rows; `encoding/csv` alone does not neutralise formulas and its quoting of leading spaces is not relied on.

Timeout: the export's 30 s budget (§6 of the contract); the list's is 10 s.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | unknown parameter |
| `VALIDATION_FAILED` | 422 | as 2.1; `page` without `limit` or the reverse |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / a driver |

## 3. Frontend change when the mock is replaced (departures from the mock)

The mock (`src/lib/mock/manager-orders-add-edit-and-assign-to-drivers.ts`) is read as evidence and **deleted**; `src/lib/orderWrites.ts` stays as the one door and is rewritten over the API. Verdict on its shape: the **form shape is sound and kept** — `OrderInput` (eight strings, `""` meaning "none", which §2.1 already reads as `null`) and `OrderRefusal {status, message, field}` carry over unchanged, so `OrderFields`, `OrderFormDialog`, `describeFailure` and the dialogs' markup and words do not change. Its **behaviour is not carried over**, because it plays the server in the browser from the browser's own copy of the orders:

| Mock behaviour | Real behaviour | Frontend change |
|---|---|---|
| `createOrder(input, rules, now)` allocates the code from the browser's rows (`nextOrderCode`), checks, assigns locally and saves through the board store | The server allocates the code, checks and decides status (D4, ERD §2.3) | `orderWrites.ts`: `createOrder(input)` → `saveRecord("orders", body)` (`POST /v1/orders`; body is `input` without `code`) resolving to the server **Order**; `updateOrder(id, input)` → `saveRecord("orders", { id, ...input })` (`PUT`). The `rules` and `now` parameters go away |
| Refusals are thrown by browser checks (`"Customer is needed"` …) | Refusals are `ApiError`s (data design §3.5) | `orderWrites.ts` catches `ApiError` and rethrows `OrderRefusal(status, message, field)`: `message` is `error.message` (the server's text, D4 / the exact 409 sentence), `field` is `details[0].field` when it is one of `OrderInput`'s keys. A network failure is not wrapped: `describeFailure` already prints `writeError(err)` for it (SC-39). The dialog stays open with its entries as it does today |
| `nextOrderCode()` scans the browser's rows | The preview is `GET /v1/orders/next-code` (D7); the browser's copy holds at most one page of orders, so its guess can repeat a code held by an older order | New `useNextOrderCode()` in `src/lib/manager-orders-add-edit-and-assign-to-drivers.ts` (the story's API client): `GET /api/v1/orders/next-code` on mount through the data layer's request function, returns `string \| null`. `NewOrderDialog` titles itself `New order <code>` when it has the code and plain `New order` while it loads or if the read fails (the dialog works either way: the preview is never sent). Its `code` and `rules` props become **optional and unread** so the `/today` caller (the board story's file) compiles unchanged; the board story's backend removes them from its call. `Orders.tsx` stops importing `nextOrderCode` |
| `Orders.tsx` reads `orders` and `accounts` from `useBoard()` (the browser's copy, clamped to 100 rows by the data layer) and derives the day filter, the driver names, the late tag and the CSV from it | The page's rows are the server's page: `driverName`, `status`, `late` and `minutesPast` ride on each row (§2.7) | `Orders.tsx`: day options from `GET /v1/orders/dates` (`useOrderDays()` in the story client; "Today" and "Yesterday" are labelled from the dates the server returns together with `businessNow().day`); driver filter and the dialogs' driver list from `useCollection("accounts", { where: { role: "driver" }, pageSize: 100 })`; the Driver cell is `row.driverName`; `useBoard()` is no longer read by this page |
| The status cell and the 390px tag under the code call `isLate(order, rules, now)` of `lib/orders.ts` (browser clock) | The server's flag | `OrderBadge` takes the **Order** alone and reads `order.status` and `order.late === "overdue"` (`rules` and `now` props dropped). The order-record story (its §5) makes the same change to the same file; whichever merges second keeps the first's version. `lib/orders.ts` `Order` gains the optional read-only fields `driverName?: string \| null`, `late?: "overdue" \| "ok"`, `minutesPast?: number \| null` (additive; the board story adds the same) |
| "Export all" reads `useCollection("orders", { pageSize: 5000 })` — clamped to 100 rows by the data layer, so a 150-order export is 100 rows — and builds the CSV in the browser with `isLate` and the accounts list (`lib/orderExport.ts`) | One server path for both buttons (D6) | `Orders.tsx`: drop the `matching` hook; "Export all" is disabled when the list's own `total` is `0`. `exportOrders(filters, page?)` in the story client calls `GET /api/v1/orders/export` with the screen's `q`, `search`, filters and `sort` — plus `page` and `limit` for "Export these N" — and saves the file under the server's name; the notice is `${rows} ${words.exported}` with `rows` from `X-Row-Count`. `lib/orderExport.ts` and its `EXPORTED`/`exportRows` are **deleted**; `DataTable`'s own built-in `toCsv` stays for the other tables, and `exportLabel` stays |
| — | The file arrives as bytes with a header the page needs | One additive export in `src/data/index.ts` (same status as the order-record story's `refetch`): `download(path: string): Promise<{ blob: Blob; filename: string; rows: number }>` — same base URL, `credentials: "include"`, `track()` and `ApiError` mapping as `request`; `filename` from `Content-Disposition`, `rows` from `X-Row-Count`; a JSON error body is parsed into `ApiError`, so a 403 shows the server's message. The page saves the `Blob` with an anchor `download` (no re-encoding: the byte-order mark must survive) |
| `deliveredOn` is "passed to the data hook only" and matches nothing | The server filters on it | no change: `useCollection`'s `where.deliveredOn` already sends `deliveredOn=<day>` (data design §3.2) |
| `OrderRecord.tsx` reads one order with `useRecord` | Same hook, now `GET /v1/orders/{id}`; a `404` is `item: undefined`, `loading: false` (data design §3.4) — exactly the not-found state SC-36 asks for | none; `OrderEditor` saves through `updateOrder`, and the data layer refetches every mounted `orders` hook after a successful write, so the table and the record page show the saved values at once (SC-32). "Saved." appears after the promise resolves |

Unchanged: dialogs, labels, messages that the page itself owns (`<Label> is needed` is client-side in the edit dialog, SC-34), `useTableQuery`, the 20-per-page paging, URL-held state, the row menu (Delete is the follow-on item's), `content.json`. The `search` list the page sends is `code,customer,address`. **Edge:** an order a manager is editing that another manager deleted answers `404` on save; `describeFailure` shows the server's message and the dialog stays open.

## 4. Test map (SC → what proves it)

| SC | Backend test |
|---|---|
| SC-2, SC-3, SC-4, SC-5, SC-6, SC-7, SC-13 | `GET /v1/orders` over seeded orders: 45 rows → 20/20/5; `1109` ranks to page 1; driver and status filters across pages; `late=overdue` with a pinned clock (`BUSINESS_NOW`) for open late, delivered late and on time; `sort=customer` then `-customer`; an order dated yesterday and delivered today under `deliveredOn=<today>` |
| SC-1, SC-8, SC-9, SC-10, SC-12, SC-20, SC-21, SC-22, SC-28, SC-31, SC-34, SC-36 | Frontend tests over a stubbed `fetch` (title, filters, URL state, 390px tag, empty and no-match, dialogs, not-found) |
| SC-11, SC-27, SC-37 | Driver session on list, `POST`, `PUT`, `dates`, `next-code`, `export` → 403; no cookie → 401; nothing written |
| SC-14, SC-15, SC-16, SC-17, SC-18, SC-19 | `GET /v1/orders/export`: 45 rows + header, `X-Row-Count: 45`, BOM bytes first; driver filter → 7; `page=1&limit=20` → 20; Driver cell name and Status label, `Late` Yes/No, no uuid in the file; `=SUM(A1)` → `'=SUM(A1)`; comma and quote address parses back with `encoding/csv` |
| SC-23, SC-24, SC-25, SC-30 | `POST`: no driver → `waiting`; with Priya → `assigned` with `driverName`; highest `#1210` → `#1211`, none → `#1001`; two creates racing on the same preview (goroutines, `-race`) → `#1211` and `#1212`; a hand-edited `#99999999999` does not break the next create |
| SC-26, SC-29, SC-42, SC-43 | `POST`/`PUT` 422 naming `customer`, `dueBy`, `driverId` (unknown uuid, a non-uuid, the manager's id); boundary 60/120/80/200/12 accepted and one more refused |
| SC-32, SC-33, SC-35, SC-38, SC-39 | `PUT` address; `dueBy` 14:00 → 15:30 read back through the driver's `GET /v1/orders/{id}`; another order's `code` → 422 `ALREADY_USED`; `status:"delivered"` in the body changes nothing; a refused save leaves every column as it was |
| SC-40, SC-41, SC-44, SC-45 | `PUT` driver given → `assigned`; cleared → `waiting`; delivered order, other driver or `null` → 409 with the exact sentence and `driver_id` unchanged; the same order seeded open (`status='assigned'`, `delivered_at` NULL) → accepted |
| D5 | a `PUT` with every value equal leaves `updated_at` as it was |
| Lock order | `-race` test: a create racing a rename to the number it would take never answers 500 |

## 5. Requirement → endpoint

| Requirement | Endpoint |
|---|---|
| ORD-001 | §2.1, §2.3 (`dates`) |
| ORD-002 | §2.6 |
| ORD-003 | §2.3 (`next-code`), §2.4 |
| ORD-004 | §2.2, §2.5 |
| ORD-005 | §2.4, §2.5 (D4's 409) |

## 6. Contract evolution

Additive, except the one narrowing in D1.

- Additive: the `field` on the 409 detail (D4), trimming `items` and `notes` (D4), leading tab/CR neutralising (D6), the no-op save (D5), the message texts of D4, the frontend export `download` (§3), route ownership and the shared `Moment`/`View` types (D2).
- **Narrowed (D1):** `GET /v1/orders` is manager-only. Merged text that says otherwise (§3.12 "any session… a driver sees only…", the `driverId` "ignored for a driver session" sentence, and the visibility row "orders read: own orders only") is superseded by D1 for the list; by-id reads and `/v1/me/stops` keep their driver arm. The generated `services.md` carries this file after the merge, so the contradiction is resolved in the one document readers use. Test authors: DATA-004 tests for orders must assert a driver's **403** on the list and own-order reads by id, not a driver's own-orders list.
- Unchanged: every shape in §2.7, the error catalog, pagination, the `/v1` paths of every other endpoint.
