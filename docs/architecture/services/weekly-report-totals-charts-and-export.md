# Service contract extension — Weekly report: totals, charts and export

Story: `docs/reports/stories/weekly-report-totals-charts-and-export.md` · Requirements: REP-001, REP-002, REP-003 · Extends contract §3.24 (`GET /v1/reports/weekly`); resolves §3.25 (the export). Uses the error catalog (§2.3), the business clock (§2.1) and the manager gate (§2.2). Nothing is restated that those sections already say.

## 1. Decisions

### D1 — One endpoint: `GET /v1/reports/weekly`. §3.25 is **not built**; the file is made in the browser from the same answer

Contract §3.25 (`GET /v1/reports/weekly/export`, a server-built CSV) was drafted before the UI existed. The approved UI (PR #18) already builds the file from the report it shows, through the shared `toCsv` (BOM, quoting, `=`/`+`/`-`/`@` neutralising, already used by the Orders export), and every SC for the file (SC-27…SC-34) is about the screen's own numbers.

| Option | Cost | Verdict |
|---|---|---|
| **A. Browser builds the CSV from the loaded report** (chosen) | Zero new routes. The file equals the screen **by construction**: one answer, one set of numbers (SC-31). Search and sort never reach it because it reads the report, not the table rows (SC-30). The CSV escaping stays in the one shared function, tested once | none beyond the file being only as fresh as the screen |
| B. Build §3.25 and have the browser fetch it | A second route, a second CSV writer in Go duplicating `toCsv`'s neutralising and quoting, a blob download in the UI, and a second read that can land after midnight or after a delivery and disagree with the chips the manager is looking at | rejected: nothing in the brief needs the server to produce the file |

Consequence for the contract: **§3.25 is not mounted** and nobody consumes it; the §2.1 note "two endpoints answer `text/csv`" counts only §3.22 for this story. No merged story was built against §3.25. SC-35 ("a driver gets 403 and no file data") is the weekly read's 403 (SC-7): the only route with report data is §3.24, and it is manager-only. If the owner later wants an emailed or scheduled file, the server must build it then, and §3.25 is the shape to revive.

### D2 — §3.24 is adopted exactly; the mock already has its shape

The mock (`src/lib/mock/weekly-report-totals-charts-and-export.ts`) was read and judged field by field against §3.24. It matches in names (`week`, `from`, `to`, `countedThrough`, `totals{orders,delivered,late}`, `onTimeRate`, `days[]{date,delivered,late}`, `drivers[]{driverId,name,orders,delivered,late,onTimeRate}`, `noDriver{orders,delivered,late}|null`), types and nullability, so `WeeklyReport` and `Report.tsx`'s row building stay as they are. The one fact the mock fakes: it computes `noDriver.delivered = 0` in the browser; the server sends the counted value, which the schema (`ck_orders_status_consistent`) keeps at 0. No departure from the mock's shape.

### D3 — What the server pins that §3.24 left open

| Point | Decision |
|---|---|
| Week boundaries | Monday to Sunday on the business calendar (`bizclock.Today()`); `from` is Monday, `to` is Sunday, `countedThrough` is today for `this` and Sunday for `last`. `last` is exactly the seven days before `this`'s Monday |
| `week` omitted | `this`. `week=` (empty), `week=next`, `week=THIS` (case matters) and a repeated `week` → `422` |
| `drivers[]` order | by lower-cased `name`, then `id` (the CSV of §3.25's layout uses the same order); non-driver accounts that own a week order are included and sorted among them |
| `days[]` | only dates that have at least one order, ascending, within `from`..`countedThrough`; `[]` for an empty week |
| Empty week | `200`: totals `0/0/0`, `onTimeRate: null`, `days: []`, `drivers` = every driver account with zeros and `onTimeRate: null`, `noDriver: null` |
| `noDriver` | present when at least one order of the week has no driver, `null` otherwise; `delivered` is always `0` |
| Rounding | whole number, half up, integer arithmetic `(200*ok + n) / (2*n)`; per driver and for the week. `null` when `n = 0` |
| Snapshot | the three queries run in one `REPEATABLE READ, READ ONLY` transaction (ERD extension §2) |
| Late | `is_open_late` + `delivered_late`, exactly the board's expression; the Go side never recomputes it |
| Rate | `orders.OnTimeRate(ctx, tx, from, countedThrough)` — **the function the board uses** (board design D5), so `onTimeRate` equals the Today gauge for the same orders (SC-13). If it does not exist yet when this backend is built, Dev creates it per board D5's signature and the board backend reuses it |
| Headers | `Cache-Control: no-store` |

### D4 — The driver link: `/orders?driverId=<id>`, not `driver=`

The story text says `driver=`. The Orders list reads `driverId` (§3.12), and §2.1 fixes query parameters as camelCase. `driverId` is the contract; the story wording is wrong and nothing changes in the UI (PR #18 already links this way, SC-22). The "No driver" row is not a link.

### D5 — The read failure line is built (resolves the story's open assumption)

The design draws no error state, but a silent stale screen is worse. The backend step builds a plain inline line "Could not load the report." under the heading (`role="status"`, `text-ink-soft`, no new component, no new token). It adds one key, `pages.report.loadFailed`, to `src/content.json` (every word on the site lives there). Behaviour: figures already on screen for the chosen week **stay**; a week never loaded shows the line and no figures and no zeros; the next switch or reload retries. See §4.

## 2. `GET /v1/reports/weekly` — contract §3.24

**Auth** — manager. **Order of checks** — `RequireRole(manager)` (401 no session, 403 driver, before anything is read) → unknown query parameter `400 MALFORMED_REQUEST` (`UNKNOWN_PARAMETER`, details field = the parameter) → `week` `422 VALIDATION_FAILED` → queries. **Request** — no body.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `week` | query | `this` \| `last` | no | default `this`; any other value (including empty or repeated) → `422` |

**Response `200`** — `application/json; charset=utf-8`, exactly the §3.24 body. Example for Wednesday 30 Dec 2026, `week=this`:

```json
{
  "week": "this",
  "from": "2026-12-28",
  "to": "2027-01-03",
  "countedThrough": "2026-12-30",
  "totals": { "orders": 10, "delivered": 8, "late": 2 },
  "onTimeRate": 75,
  "days": [
    { "date": "2026-12-28", "delivered": 3, "late": 1 },
    { "date": "2026-12-29", "delivered": 3, "late": 1 },
    { "date": "2026-12-30", "delivered": 2, "late": 0 }
  ],
  "drivers": [
    { "driverId": "a1b2…", "name": "Priya Nair", "orders": 4, "delivered": 3, "late": 1, "onTimeRate": 67 },
    { "driverId": "c3d4…", "name": "Tom Okafor", "orders": 0, "delivered": 0, "late": 0, "onTimeRate": null }
  ],
  "noDriver": { "orders": 3, "delivered": 0, "late": 1 }
}
```

(The example is illustrative of shape; its sums are not one fixture.)

Invariants the tests assert on every fixture: `totals.orders` = sum of `drivers[].orders` + `noDriver.orders`; the same for `delivered` and `late`; `totals.delivered` = sum of `days[].delivered` and `totals.late` = sum of `days[].late`; no `days[].date` is after `countedThrough` or before `from`.

**Error example** — `GET /v1/reports/weekly?week=next` as the manager:

```json
{ "error": { "code": "VALIDATION_FAILED", "message": "Some values are not valid.",
  "details": [ { "field": "week", "code": "INVALID_VALUE", "message": "Week must be this or last." } ],
  "request_id": "9f3a1c0b2d4e" } }
```

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | any query parameter other than `week` (`UNKNOWN_PARAMETER`) |
| `UNAUTHENTICATED` | 401 | no valid session |
| `PERMISSION_DENIED` | 403 | a driver session; the body carries no report data |
| `VALIDATION_FAILED` | 422 | `week` is not exactly `this` or `last` — `details[0] = {field:"week", code:"INVALID_VALUE"}` |
| `INTERNAL` | 500 | any failed query, a missing `settings` row (logged, never returned) |
| `UNAVAILABLE` | 503 | the database refused the connection, or the process is draining |

An empty week is **never** an error (REP-001.5).

**Performance** — p95 ≤ 500 ms with 10,000 orders in the table (SC-36): three statements, the week's rows found through `idx_orders_date`. A test seeds 10,000 orders across 100 days plus 150 in last week and asserts both the 500 ms bound and `orders = 150` for `last`.

## 3. Package and mounting (for Dev)

- `internal/reports` owns the read (`handler.go`, `store.go`); it imports `internal/orders` for `LoadRules`, `OnTimeRate` and the rounding helper, and `internal/bizclock` for the calendar. It writes nothing.
- Mounted with **one line** in `routes()` of `cmd/api/main.go`: `GET /v1/reports/weekly` behind `RequireRole(manager)`. Grep `routes()` first; never mount a pattern twice. **No** `/v1/reports/weekly/export` route (D1).
- A `Clock` is injectable as in the board's D2; black-box tests pin "now" with `BUSINESS_NOW` / `BUSINESS_CLOCK=frozen` (ignored in production). The handler never reads a time or a flag from the request.

## 4. Frontend change when the mock is replaced

The mock's shape is §3.24, so `WeeklyReport`, `Report.tsx`'s `rowsOf`, the chips, chart and gauge are unchanged. Changes, all inside `Report.tsx` and the new data-access file:

| Item | Change |
|---|---|
| Data access | New `src/lib/reports.ts` exporting `Week`, `WeeklyReport`, `useWeeklyReport(week)` and `exportWeekly(report, labels)`. Delete `src/lib/mock/weekly-report-totals-charts-and-export.ts`; `Report.tsx` swaps its one import line |
| `useWeeklyReport` | `GET /api/v1/reports/weekly?week=<this\|last>`, `credentials: "same-origin"`, through the shared request helper in `src/lib/site-data-from-the-database.ts` (`ApiError`, `request`). Reads on mount and on every change of `week`; an `AbortController` cancels the previous read so a slow answer for the other week can never overwrite the chosen one; no polling and no on-focus read (the report is a look-back, not a live board). The hook keeps the last answer **per week** and returns `{ report, failed }`, where `report` is the answer for the requested week or `undefined` while it loads |
| Failure | A non-2xx or network error sets `failed` and keeps every figure already loaded; nothing is zeroed. `Report.tsx` shows the line "Could not load the report." (D5) when `failed` is true, and no "Loading…" row. A `401` goes through the existing session handling (`lib/session.ts`) so an expired session reaches sign-in instead of a stale page. A `403` cannot occur from this screen (the route is behind `RequireRole`), and renders the same line if it ever does |
| Loading | While the requested week has no answer yet, no zeros are drawn: the table's own "Loading…" row stays, the chips show nothing |
| `exportWeekly` | Moves **unchanged** into `reports.ts` (file `weekly-report-<from>.csv`, every driver in the server's order, "No driver" when `noDriver` is not null, "All drivers" last, `onTimeRate ?? ""`). It reads the report object, never the filtered rows (SC-30) |
| `initial` prop of `Report` | Removed (the UI review's nit): there is no first-paint use for it once the data is the server's |
| Driver link | Unchanged: `/orders?driverId=<id>` (D4) |
| `src/lib/board.ts` weekly figures | `useBoard` is still used by Home, Orders and My orders; the report no longer imports `useBoard`, `figures`, `series`, `workedDays` or `inWeek`. Dev greps importers before deleting any helper in `lib/orders.ts` — other stories still use them |
| `content.json` | adds `pages.report.loadFailed` ("Could not load the report."); no other key |

## 5. Test map (SC → test)

| SC | Level | Test |
|---|---|---|
| SC-1, SC-10, SC-11 | HTTP + SQL | seed fixture rows, read `this` with a pinned clock: totals 10/8/2, rate 75; an open late order counts in `late`; driver row 4/3/1 and 67 |
| SC-2, SC-4 | HTTP | order dated 31 Dec not counted; Sunday 27 Dec in `last` only |
| SC-3, SC-36 | HTTP + load | 150 orders in last week → `totals.orders = 150`; 10,000-row seed reads under 500 ms |
| SC-5 | HTTP | empty week: 200, zeros, `onTimeRate null`, `days []`, one zero row per driver, `noDriver null` |
| SC-6 | HTTP | 3 driverless orders → `noDriver {orders:3, delivered:0}` |
| SC-7, SC-8, SC-35 | HTTP | driver 403 with no report fields in the body; no cookie 401 |
| SC-9 | HTTP | `week=next`, `week=`, `week=THIS`, two `week` values → 422 `field: "week"`; unknown parameter → 400 |
| SC-12 | HTTP (direct seed) | Sunday-dated order delivered Monday (seeded `delivered_late=false`) is in `last` (delivered 1, Sunday point) and absent from `this` |
| SC-13 | HTTP parity | the same orders: `onTimeRate` equals `GET /v1/board/today` `onTimeRate`; `days` equal `weekChart` for the dates both cover |
| Invariants of §2 | HTTP | sums of drivers + noDriver equal totals; sums of `days` equal totals |
| SC-14…SC-26 | frontend | component tests with `src/test/fake-api.ts` serving §3.24 answers: switch and address (`week=last`), chips, gauge "0%" and "—" for an empty week, sort and search, "No driver" last, access notice, 390px columns, link target `driverId`; failure keeps figures and shows the line |
| SC-27…SC-34 | frontend | `exportWeekly` with a fake report: file name, rows and order, "No driver" before "All drivers", search and sort ignored, last week's Monday, `=cmd` → `'=cmd`, BOM, empty On time cell |

## 6. Conflicts with merged decisions

| Item | Statement |
|---|---|
| §3.25 not mounted | D1; chosen over building it, with the rejected alternative recorded there. No other contract line changes |
| Board D6 (the verdict of an order delivered a day after its date) | Carried: the report counts what is stored in `delivered_late`; SC-12's fixture seeds the row directly |
| Story text `driver=` | Wrong; `driverId` is the contract (D4) |
