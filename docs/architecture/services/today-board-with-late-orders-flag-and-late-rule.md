# Service contract extension — Today board with late orders flag and late rule

Story: `docs/board/stories/today-board-with-late-orders-flag-and-late-rule.md` · Requirements: BOARD-001 … BOARD-005.

The project contract (`_base`) already defines the endpoints this story needs: `GET /v1/board/today` (§3.23), `GET /v1/settings` and `/rules` (§3.10), `PUT /v1/settings/rules` (§3.11), the **Order** shape with `late` and `minutesPast` (§2.7), the error catalog (§2.3) and `PUT /v1/orders/{id}` (§3.17). This file does not restate them. It (1) settles who builds which route, (2) fixes the points the contract leaves open, (3) pins the late rule's one implementation, (4) lists what each endpoint does that is specific to this story, (5) says what the frontend changes when the mock is replaced and where the mock was wrong, and (6) maps every SC to a test.

## 1. Decisions

### D1 — Route ownership: one route, one story

| Route | Built by | This story |
|---|---|---|
| `GET /v1/board/today` (§3.23) | **this story**, `internal/board`, mounted with one line in `routes()` of `cmd/api/main.go` | builds and tests it |
| `GET /v1/settings`, `GET /v1/settings/rules`, `PUT /v1/settings/rules`, `POST /v1/settings` and `DELETE /v1/settings/rules` → 405 | The data story's generic `internal/collections` transport **if it has merged them**; the rule's *validation and write* (`board.ValidateRules`, `board.UpdateRules`) belong to `internal/board` either way | Builds `ValidateRules` / `UpdateRules` and the handlers for `PUT /v1/settings/rules` and the 405s. Before mounting, Dev greps `routes()` for each pattern: **never mount a pattern twice** (Go's mux panics at start). If the data story already serves the reads, this story adds only the write and its tests |
| `PUT /v1/orders/{id}` (assign from the board) | "Manager orders: add, edit and assign" | none; relies on it. Called with `{"driverId": …}` only |
| Late flag on order reads (`GET /v1/orders`, `/{id}`, `me/stops`, `deliver`, `undo-delivery`, `PUT`, `POST`) | Each endpoint's own story calls the one function of D2 | This story **creates** the function if it is not there yet (below) and tests that every read agrees (SC-17); it builds no other order endpoint |

### D2 — The one late rule: one Go function, one SQL function, one parity test

Written once, in `internal/orders` (the package that already owns the Order view, per the order-record design D5); `internal/board` and `internal/reports` import it, nothing imports `internal/board` for it. Whichever backend lands first creates it; the others skip. Dev greps for `Evaluate` / `is_open_late` before writing.

```go
// internal/orders/late.go — pure, no clock, no database: now arrives as arguments.
type Rules struct{ GraceMinutes, CutoffMin int }          // CutoffMin = minute of day of day_cutoff
type Clock func() time.Time                               // default bizclock.Now; a test passes a fixed one

// Verdict of an OPEN order dated `date` with deliver-by `dueMin` (nil = no time).
func Evaluate(date string, dueMin *int, today string, nowMin int, r Rules) (late bool, minutesPast *int)
// Verdict stored at delivery (ORD-009.2); the delivery day and minute are cut in bizclock's zone.
func DeliveredLate(date string, dueMin *int, deliveredAt time.Time, r Rules) bool
func LoadRules(ctx context.Context, q Querier) (Rules, error)   // the one read of the settings row
func OnTimeRate(ctx context.Context, q Querier, from, through string) (*int, error)   // D5
```

Arithmetic, in whole **minutes of the day as integers** (never `time + interval`: ERD §3.3 trap), `nowMin` = `Hour()*60 + Minute()` of `bizclock.Now()` (seconds dropped, BOARD-001.1):

| Order (open) | Late when | `minutesPast` |
|---|---|---|
| `date` < today | always | `null` (BOARD-001.8: no figure for an earlier day) |
| `date` > today | never | `null` |
| `date` = today, `dueBy` set | `nowMin > dueMin + grace` | `nowMin - dueMin` (grace **not** subtracted) when late, else `null` |
| `date` = today, no `dueBy` | `nowMin > CutoffMin` (no grace) | `nowMin - CutoffMin` when late, else `null` |

`minutesPast`, when present, is an integer ≥ 1. At exactly the limit minute the order is not late (SC-1, SC-12). A delivered order is `late: overdue` iff `delivered_late`, and its `minutesPast` is `null`. `DeliveredLate`: deliveryDay = `bizclock.Day(deliveredAt)`; `date < deliveryDay` → true; `date > deliveryDay` → false; equal → delivery minute `>` limit (`dueMin + grace`, or `CutoffMin` with none).

The same predicate exists in SQL as `is_open_late(...)` (ERD extension §1.1) for the Orders `late` filter and the aggregates. **The parity test** (`late_parity_test.go`, needs `TEST_DATABASE_URL`) takes one table of fixtures — SC-1…SC-15 plus the boundaries grace 0, grace 240, due 23:50 with grace 240 (no wrap), cut-off 00:00 — and asserts `Evaluate` and `is_open_late` give the same verdict for each. A change to either that the other does not follow fails CI.

Every handler takes a `Clock` (default `bizclock.Now`) so a unit test pins "now"; black-box tests pin it with `BUSINESS_NOW` / `BUSINESS_CLOCK=frozen` (ignored when `APP_ENV=production`). No handler reads a time, a `Date` header or a flag from the request (SC-11).

### D3 — The board read is one snapshot

`GET /v1/board/today` runs its queries (ERD extension §2.1, Q1–Q5) in one `REPEATABLE READ, READ ONLY` transaction, so the list, the figures, both charts and the rate describe one instant. Not `READ COMMITTED`: a delivery landing between two queries would make the "Delivered" chip and the bar chart disagree on screen.

### D4 — `weekChart` is `lineChart` cut at `weekStart`

One query yields both series (ERD extension §2.1: a week has ≤ 7 dates, the line chart keeps the last 9 dates with orders, so every dated week day with orders is already in it). Pinned so the two series can never contradict each other (SC-22, SC-25).

### D5 — The on-time rate is one function, shared with the report

`orders.OnTimeRate(ctx, q, from, through)`: `100 × (delivered orders dated from..through with delivered_late = false) / (delivered orders dated from..through)`, rounded half up with integer arithmetic `(200*ok + n) / (2*n)`; `nil` when `n = 0`. The board calls it with `(weekStart, today)`; the report's `week=this` calls it with `(from, countedThrough)` — both end today, never Sunday, so an order dated Saturday and delivered early on Thursday is in neither (SC-26 equals the report; the gauge reads 0% for `nil`, a frontend rule). If the reports backend has already written its own rate, it is replaced by this call in that story or the next; the parity test of SC-26 compares the two HTTP answers.

### D6 — Where the SRS contradicts itself: AC-3b ("delivered on time" on a later day)

BOARD-002 AC-3b says an order dated Sunday and "delivered on time" on Monday. BOARD-001.6 and contract §3.19 say an order dated **before** its delivery day is delivered late. Under the rule the Sunday order delivered Monday **is** delivered late. Decision: the rule is kept as written (it is the owner's: "any undelivered order from an earlier date is late", delivered a day later it is a late delivery). AC-3b's assertions — in Monday's list, in the Delivered figure, in neither the bar chart nor the gauge, counted by last week's report — do not depend on the verdict, so SC-22's fixture seeds the row directly (`status='delivered'`, `delivered_at` Monday, `delivered_late=false`) and asserts exactly those four things. The same holds for SC-21: the order dated yesterday and delivered today is listed, delivered +1, open −1, total unchanged and **not counted in `lateNow`**; its own `late` reads `overdue` ("Delivered late") because the rule says so. The test asserts `lateNow` and the figures, not `late` equal to `ok`.

### D7 — The business zone: one source on the server

BOARD-001.1 words the zone as "`site.timeZone` in `content.json`, else the site language's country, else `Asia/Ho_Chi_Minh`". The Go service is a separate container and cannot read the frontend's `content.json`. Decision: the server's one source is `BUSINESS_TIMEZONE` (default `Asia/Ho_Chi_Minh`, `bizclock`). This site sets no `site.timeZone` and its language is `vi-VN`, so the SRS rule and the server default give the same zone today (SC-16: with `BUSINESS_TIMEZONE` unset, a delivery at 17:30 UTC on 30 Dec has delivery day `2026-12-31`). If the owner ever adds `site.timeZone`, deployment must set `BUSINESS_TIMEZONE` to the same value; the browser formats only already-cut dates and times it was sent, so the two zones can differ only in how a time of day is printed, never in what is late. Rejected: reading `content.json` from the backend image (couples two deploy units), or a Settings field (BOARD out of scope and the owner said it is not a field).

### D8 — A refused assign shows the server's message

BOARD-004.3: "the message of the refusal is shown". The contract has real messages for the refusals the board can meet (`409 DELIVERED_LOCKED`: `"A delivered order cannot be reassigned. Undo the delivery first."`; `422 NOT_A_DRIVER`; `404`). The mock only throws `"refused"` and the screen prints a fixed phrase. See §5, row 2.

## 2. `GET /v1/board/today` — contract §3.23

**Auth** — manager (`RequireRole` first: 401 no session, 403 driver, before any query). **Request** — no body; any query parameter → `400 MALFORMED_REQUEST` (`UNKNOWN_PARAMETER`). **Headers out** — `Cache-Control: no-store`.

**Response `200`** — exactly §3.23, including these points the contract left open:

| Point | Decision |
|---|---|
| `orders` order | by `date` ascending, then limit ascending (`dueBy` + grace; `dayCutoff` with no grace for an order with no time; delivered orders use the same key), then `code`. Stable and total |
| `drivers[].orderIds` | that driver's members of `orders`: open ones first, then delivered ones, each group in the order above |
| `drivers[]` order | by the driver's `position`, then `id` (the account order of the Team list) |
| Every `orders[]` / `orderIds` id | resolvable inside the same response (the card reads `byId`); an order with a driver that was deleted cannot exist (`RESTRICT`) |
| Empty day | `200` with `orders: []`, all figures `0`, `lineChart: []`, `weekChart: []`, `onTimeRate: null`, and **one `drivers[]` entry per driver account** with `open: 0, delivered: 0, orderIds: []` (SRS "Empty") |
| No driver accounts | `drivers: []` (the "Give to…" list is then empty; nothing is hard-coded) |
| `figures.lateNow` | open members of `orders` whose `late` is `overdue`; a delivered-late order is **never** counted (SC-21) |
| `lineChart[].late` | open late (by `is_open_late`) **plus** delivered late, for that **order date** (BOARD-002.4) — an order dated earlier and still open counts on its own date, not today's |
| `onTimeRate` | D5; whole number 0–100 or `null` |
| Order object | the full §2.7 **Order** (`items`, `notes`, `updated_at` included; the mock's `BoardOrder` omits them — additive, the UI ignores them) |

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | any query parameter |
| `UNAUTHENTICATED` | 401 | no valid session |
| `PERMISSION_DENIED` | 403 | a driver session |
| `INTERNAL` | 500 | any failed query or a rule row that cannot be read (logged, never returned; not `UNAVAILABLE`) |
| `UNAVAILABLE` | 503 | the database refused the connection, or the process is draining |

Per-request cost: five statements in one read-only snapshot; p95 ≤ 500 ms with 10,000 orders (a test seeds 10,000 rows).

## 3. The rule's endpoints — contract §3.10 and §3.11

### 3.1 `PUT /v1/settings/rules`

**Auth** — manager. **Order of checks** — `RequireRole(manager)` (401, 403, before the body is read) → body is a JSON object with `Content-Type: application/json` (`400`) → path id is `rules` (`404 NOT_FOUND` for any other id) → field checks (`422`, **every** wrong field listed, in the order `graceMinutes`, `dayCutoff`, `orderIntake`) → one `UPDATE` (ERD extension §2.2) → `200` **Rules**.

| Field | JSON type | Rule | `details[].code` |
|---|---|---|---|
| `graceMinutes` | number | whole, 0–240 inclusive (`0` and `240` accepted; `10` and `10.0` are the same whole number) | `NOT_A_WHOLE_NUMBER` (`5.5`), `OUT_OF_RANGE` (`241`, `-1`), `INVALID_TYPE` (a string such as `"10"`, a boolean), `REQUIRED` (`null`) |
| `dayCutoff` | string | `HH:MM`, 24-hour, zero-padded: `^([01][0-9]\|2[0-3]):[0-5][0-9]$`. `"25:00"`, `"9:00"`, `"24:00"`, `"18:00:00"` refused | `INVALID_FORMAT`, `INVALID_TYPE` (non-string), `REQUIRED` (`null` or `""`) |
| `orderIntake` | string | trimmed, at most 80 **characters** (runes, not bytes); `""` is allowed | `TOO_LONG`, `INVALID_TYPE` (including `null`) |
| `id`, `updated_at` | | read-only echoes (§2.5): accepted and ignored. The data layer sends `id: "rules"` back | — |
| any other key | | `422` `{field: <key>, code: UNKNOWN_FIELD}` (the collection-write exception of §2.5) | `UNKNOWN_FIELD` |

An absent field is unchanged; an empty body object `{}` is `200` and changes nothing. **Success** `200` **Rules** (`graceMinutes` as an integer, `dayCutoff` `HH:MM`). The next read of any order, the board, the report and the stops uses the new rule: nothing is cached (BOARD-001.9, SC-9). A delivered-late order stays delivered late (SC-10): the write touches `settings` only.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong `Content-Type`, body not an object |
| `UNAUTHENTICATED` | 401 | no session (SC-44) |
| `PERMISSION_DENIED` | 403 | a driver (SC-44) |
| `NOT_FOUND` | 404 | an id other than `rules` |
| `VALIDATION_FAILED` | 422 | the table above; the body names the field in `details[].field` (SC-43) |
| `INTERNAL` | 500 | a failed query |

Example refusal — `PUT /v1/settings/rules` with `{"graceMinutes": 241, "dayCutoff": "25:00"}` as the manager:

```json
{ "error": { "code": "VALIDATION_FAILED", "message": "Some values are not valid.",
  "details": [
    { "field": "graceMinutes", "code": "OUT_OF_RANGE", "message": "Minutes of grace must be a whole number from 0 to 240." },
    { "field": "dayCutoff", "code": "INVALID_FORMAT", "message": "Cut-off must be a time such as 18:00." } ],
  "request_id": "9f3a1c0b2d4e" } }
```

### 3.2 The 405s and the reads

`POST /v1/settings` and `DELETE /v1/settings/rules` answer `405 METHOD_NOT_ALLOWED` with `Allow: GET, PUT`, decided **before** the session check is irrelevant to the answer for a visitor? No: the role gate is applied first as everywhere else, so a visitor gets `401`, a driver `403`, and only a manager reaches the `405` (SC-44: "cannot be created or deleted"). `GET` is open to visitors (§3.10) and unchanged; it returns the record the last `PUT` wrote.

## 4. Assigning a waiting order from the board

No new endpoint (BOARD-004 and ORD-005 are one rule). The board sends `PUT /v1/orders/{id}` with exactly `{ "driverId": "<uuid>" }` (partial write, §3.17) and reads the returned **Order**. The refusals it can meet, all from §3.17: `422 NOT_A_DRIVER` (the account is not a driver), `409 DELIVERED_LOCKED` (a driver delivered it meanwhile), `404 NOT_FOUND` (deleted meanwhile), `401`/`403`. Conflict policy (SRS): last write wins; the board's next read shows the truth.

## 5. Frontend change when the mock is replaced (departures from the mock)

The mock (`src/lib/mock/today-board-with-late-orders-flag-and-late-rule.ts`) already has the **shape** of §3.23 — field names, nullability, `orderIds`, two chart series, `onTimeRate: number | null` — so `TodayView` and every component built on it **stay unchanged**. What the mock gets wrong is its behaviour, and its fixed values:

| Mock behaviour | Real behaviour | Frontend change |
|---|---|---|
| `fetchToday()` returns a fixed view built in the browser | `GET /api/v1/board/today`, `credentials: "same-origin"`, no body | `src/lib/today.ts`: `fetchToday` becomes that `fetch`; a non-2xx or network error rejects, so the existing `catch` keeps the last data (BOARD "Upstream failure"). A `401` also goes through the existing session handling (`lib/session.ts`), so an expired session sends the person to sign-in instead of leaving a silently stale board. The 60-second and on-focus re-read stay |
| `assignOrder(id, driverId)` rewrites the browser's copy of the whole view and throws a bare `"refused"` | `PUT /api/v1/orders/{id}` with body `{"driverId": id}`, then a re-read of the view. The server's message is the refusal (D8) | `give()` returns `string \| null`: `null` when the server took it, else the refusal text — `ApiError.message` for a server answer (e.g. the exact `DELIVERED_LOCKED` sentence), else the existing `pages.today.refused` wording for a network failure. After **any** outcome it calls `refresh()` so a stale queue corrects itself. `Today.tsx` shows `${order.code} ${text}` as today and `${code} is now with ${name}` on `null`. The order stays queued on refusal because the view is re-read, not edited locally. Sends the integer-free body only; never a whole record |
| The mock holds its state in module memory, so an assign survives a reload | The database holds it | Delete the mock module; nothing else imports it |
| The Delivered chip links to `/orders?status=delivered&date=<today>` | `date` is the **order date** filter (§3.12); the chip must show orders delivered today whatever their date (BOARD-003.2, SC-32) | `Today.tsx`: link `/orders?status=delivered&deliveredOn=<view.today>`. Without this the order dated yesterday and delivered today is missing from the list the chip opens. The Orders page already passes `deliveredOn` to the data hook (PR "Manager orders") |
| `nextCode` for the New order dialog is the highest code in `view.orders` + 1 | `view.orders` is only the day's orders, so the guess can repeat a code held by an older order; the server allocates the real code anyway (§3.16) | `Today.tsx` stops deriving it. The dialog reads `GET /v1/orders/next-code` (§3.15) — `NewOrderDialog` belongs to the orders story; until it does, the prop is a preview only and `POST` ignores it. Not a blocker for this story |
| `OrderKeeper` is still mounted on `/orders`, `/team`, `/settings` (UI review of PR #17) and `lib/board.ts` `useClock` picks a 13:20 sample day while data is "assumed" | The server owns the flag and the clock; a browser save loop that rewrites records to set `late` contradicts BOARD-001.1 | In the backend step: delete `components/OrderKeeper.tsx` and its remaining mount in `App.tsx` (a non-additive `App.tsx` edit the story asks for), remove `SAMPLE_TIME`, `sampleDay` and the `"assumed"` handling from `lib/board.ts`/`lib/orders.ts` so `useBoard().now` is `businessNow()`. `lib/orders.ts` helpers other screens still import (`isLate`, `statusOf`, `figures` for the home preview, Orders and My orders) stay until those stories move to the server flag; grep importers before deleting anything |
| `Settings.tsx` `onSave` is `void saveRecord(...)` and `SettingsPage` sets "Saved." **before** the request returns | A refused write (`422`) must not read as "Saved." (SC-41, SC-43); the number must go as an integer | `SettingsPage`: `onSave` may return a promise (additive, optional); "Saved." shows only after it resolves; on rejection `setSaved(false)` and `ApiError.details[]` fill `errors[field]` (the server message, under the field). `Settings.tsx` returns the promise and sends `graceMinutes` as a **number** (`Number(value)`), `dayCutoff` as `HH:MM`, nothing else but `orderIntake`. The write itself is the data layer's `saveRecord("settings", …)` → `PUT /v1/settings/rules` (data story) |
| "Delivered late" tag at 390px | — | Already fixed in PR #17 (`max-w-full`, `whitespace-nowrap`, wrapping row); only re-checked in the backend step with real data |

`today.ts` still holds `TodayView`/`BoardOrder` types as they are. `BoardOrder` may gain optional `items`, `notes`, `updated_at` (the server sends them); nothing reads them.

## 6. Test map (SC → what the backend tests pin)

Unit tests pin the clock through the injectable `Clock`; HTTP tests through `BUSINESS_NOW` + `BUSINESS_CLOCK=frozen`. Fixture: grace 10, cut-off 18:00, today 31 Dec.

| SC | Layer | Test |
|---|---|---|
| SC-1, SC-2, SC-3, SC-4, SC-5, SC-6, SC-12, SC-13, SC-14, SC-15 | `orders.Evaluate` table test **and** `is_open_late` through the parity test (D2) | due 10:00 at 10:10 / 10:11 (`+11`); no time at 17:59 / 18:01 / 18:05 (`+5`); yesterday late with `minutesPast = null`; tomorrow never; frozen clock 10:10:59 → not late, 10:11:00 → late |
| SC-7, SC-8, SC-10 | `orders.DeliveredLate` + HTTP read | due 10:00 delivered 10:30 → stored `delivered_late = true`, read at 11:00 `late: overdue`, not in `lateNow`; delivered 10:05 → `ok`; raise grace to 20 → still `overdue` |
| SC-9 | HTTP | open due 10:00 at 10:15 `overdue`; `PUT /v1/settings/rules` grace 20; the next `GET /v1/board/today` and `GET /v1/orders/{id}` read `ok` |
| SC-11 | HTTP | the same request with a `Date` header two hours off and an `X-Time` header returns an identical body |
| SC-16 | `bizclock` / `DeliveredLate` | `BUSINESS_TIMEZONE` unset; `deliveredAt` 17:30 UTC 30 Dec → `bizclock.Day` = `2026-12-31` (D7) |
| SC-17 | HTTP | one open order: `GET /v1/orders` item, `GET /v1/orders/{id}`, board `orders[]` and (as its driver) `GET /v1/me/stops` carry equal `late` and `minutesPast` |
| SC-18 | HTTP | 5 orders as stated → `total 5, delivered 2, open 3, assigned 2, noDriver 1, lateNow 1` |
| SC-19, SC-20, SC-23 | HTTP | open yesterday listed and `lateNow` counts it; dated and delivered yesterday absent; open tomorrow in no list, figure or chart |
| SC-21 | HTTP | open yesterday, delivered today → listed delivered, `delivered +1`, `open −1`, `total` unchanged, not in `lateNow` (D6) |
| SC-22 | HTTP | seeded Sunday-dated, delivered-Monday row, clock Monday → in `orders` and `figures.delivered`; absent from `weekChart` and the rate's count; counted in the last-week report (D6) |
| SC-24 | HTTP | 7 drivers, one idle → 7 `drivers[]`, idle `open 0, delivered 0, orderIds []` |
| SC-25 | HTTP | orders on 12 distinct dates → `lineChart` has the latest 9 dates, ascending; `weekChart` = those ≥ `weekStart` (D4) |
| SC-26, SC-27 | HTTP | 8 delivered this week, 2 late → `onTimeRate 75` and equal to `GET /v1/reports/weekly?week=this` `onTimeRate`; none delivered → `null` |
| SC-28 | HTTP | driver cookie → 403 with the error body; no cookie → 401; neither runs a query |
| SC-38 | frontend (existing) | `RequireRole` + `AccessNotice`; the API 403 backs it |
| SC-39, SC-40, SC-31, SC-33…SC-37, SC-29, SC-30, SC-32 | frontend / E2E | UI behaviour of PR #17 against the real endpoints: assign through `PUT`; the note clears at 4 s; a refused save keeps the order queued and shows the server's message (D8); the Delivered chip link carries `deliveredOn` (§5) |
| SC-41, SC-42 | HTTP + frontend | `PUT {graceMinutes: 20}` → `200`, reload reads 20; the screen shows "Saved." only after the response; an emptied field shows "<Label> is needed" and sends nothing |
| SC-43 | HTTP | `{graceMinutes: 241}`, `{dayCutoff: "25:00"}`, `{orderIntake: <81 characters>}` → `422` naming each field (`OUT_OF_RANGE`, `INVALID_FORMAT`, `TOO_LONG`); `0` and `240` → `200`; `5.5` → `NOT_A_WHOLE_NUMBER` |
| SC-44 | HTTP | driver `PUT` → 403, no session → 401, `POST /v1/settings` and `DELETE /v1/settings/rules` as manager → 405 with `Allow: GET, PUT` |
| NFR | HTTP | 10,000 seeded orders → `GET /v1/board/today` under 500 ms (skipped under `-short`) |

## 7. Requirement → endpoint

| Requirement | Endpoint / rule |
|---|---|
| BOARD-001 (SC-1…SC-17) | D2: `orders.Evaluate`, `orders.DeliveredLate`, `is_open_late`; carried on every Order read |
| BOARD-002 (SC-18…SC-28) | §2, `GET /v1/board/today` |
| BOARD-003 (SC-29…SC-38) | §2 for the data; §5 for the screen's changes |
| BOARD-004 (SC-39, SC-40) | §4, `PUT /v1/orders/{id}` |
| BOARD-005 (SC-41…SC-44) | §3, `PUT /v1/settings/rules`; the 405s |

## 8. Contract evolution

No shape of any merged object changes. Added: the route ownership (D1), the location and arithmetic of the late rule (D2, extending order-record D5), the snapshot rule (D3), the shared rate function (D5), the settings error codes per field (§3.1, within the §2.3.1 closed sets — no new code), `Cache-Control: no-store` on the board read, and one SQL function with its migration (ERD extension §3). The resolved conflicts — AC-3b against BOARD-001.6 (D6) and the zone source (D7) — are decisions, not silent overrides. Open for the owner, non-blocking: the wording shown when the board cannot be read (the last data stays on screen, SRS open question).
