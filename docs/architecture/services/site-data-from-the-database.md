# Service contracts delta — Site data from the database

Plan item 2 · module `data` (DATA-001..006). Paths are written as the backend mounts them (`/v1/...`, never `/api/v1/...`). Error codes, the error envelope, pagination and the `Account` / `Rules` / `Order` shapes are the project's (merged `services.md` §2); nothing here introduces a second one.

## 1. What this story builds, and what it does not

| Built here | Section of merged `services.md` | Notes |
|---|---|---|
| `GET /v1/admin/demo` | §3.26 | counts |
| `POST /v1/admin/demo/clear` | §3.27 | needs `CLEAR` |
| `POST /v1/admin/demo/load` | §3.28 | idempotent |
| Boot: `demo.EnsureRules`, `demo.FirstStart` | §3.28 last paragraph | no HTTP surface |
| Frontend `src/data/index.ts` on the API | §2.4, §2.5, §3.6–3.18 consumed | §3 below |

**Not built here**: `GET/POST/PUT/DELETE /v1/accounts`, `/v1/orders`, `/v1/settings` (§3.6–3.18). They belong to stories 3–7, each with its own rules and tests. Until one merges its route is the catalog's `404 NOT_FOUND` from the mux catch-all, and the data layer shows it as an error (SC-24). `internal/collections` (the generic list/get/write transport) is created by the **first** collection story to merge (story 3, accounts) and reused by the others; this story neither builds nor stubs it.

## 2. Admin demo endpoints — decisions on top of §3.26–3.28

Mount: one line in `routes()` — `demo.Mount(mux, pool, requireManager)`. `requireManager` is a `func(http.Handler) http.Handler`. Story 3 provides `auth.RequireRole("manager")`; until it merges, `main.go` passes a stand-in that answers `apikit.Unauthenticated()` to every caller, so SC-17 holds and SC-12–SC-16 are verifiable only after story 3 (as the story's dependency says). Story 3 replaces that single argument and nothing else. The handlers never read the role themselves.

| Endpoint | Auth | Request | Success | Errors |
|---|---|---|---|---|
| `GET /v1/admin/demo` | manager | no query parameter | `200 {"accounts": n, "orders": n}` — `COUNT(*)` of `source='demo'` rows per table, so it always equals the rows (SC-18) | `400 MALFORMED_REQUEST` (`UNKNOWN_PARAMETER`), `401`, `403` |
| `POST /v1/admin/demo/clear` | manager | `{"confirm":"CLEAR"}` | `200 {"accounts": a, "orders": o}` — rows deleted | `400` invalid JSON / unknown field / wrong content type; `422 VALIDATION_FAILED` `details=[{field:"confirm", code:"INVALID_VALUE"}]` when `confirm` is absent, empty, `clear`, `Clear` or anything but `CLEAR`; `401`, `403` |
| `POST /v1/admin/demo/load` | manager | no body | `200 {"accounts": n, "orders": n}` — demo rows existing after the call | `400` when a body or a query parameter is present; `401`, `403` |

Clarifications:

- **Empty body on `clear`** is read as `{}` before `apikit.Decode` runs (a request with `Content-Length: 0` and no `Content-Type` included), so the answer is `422 confirm`, never `400`; nothing is deleted (SC-13). A non-empty body with a content type other than JSON is `400`. `confirm` is compared byte-for-byte, no trimming or case folding.
- **Order of checks**: authentication and role (middleware) → parameters/body (`400`) → value (`422`) → work. A driver sending a wrong body gets `403`, not `422`.
- **Atomic**: `clear` and `load` are single transactions. A failure leaves the previous state and answers `500 INTERNAL` (details logged with the request id, never returned). A refused connection is `503 UNAVAILABLE`.
- **Concurrency**: `load` takes `pg_advisory_xact_lock(hashtext('orders.code'))` (codes) then re-checks "does any demo row exist" under it, so two simultaneous loads add the data once (SC-15). `clear` takes the same lock first so it cannot interleave with a load or with an order being added.
- **Idempotency**: `load` twice → both `200`, second adds nothing. `clear` twice → second returns `{"accounts":0,"orders":0}`.
- **Log line**: account id of the caller, counts, request id. No customer names or addresses.
- **Rate limiting**: none — behind a manager session, as the project rule says.
- **Cache/side effects**: none; no job, no event. The board refreshes itself every 60 s; the frontend also refetches after a write (§3.4), but these endpoints have no screen yet (SRS open question), so no data-layer hook calls them.

## 3. Frontend data layer — the wire contract of `src/data/index.ts`

The module is rewritten; **its exports are not a free choice**. The mock exports more than the five the story names, and other files import them: `components/admin/fields.tsx` (`collections`), `components/admin/store.ts` (`newId`), `editable.tsx` (`collections`, `setCollection`), and four tests (`stretched`, `LONG_WORD`, `setCollection`, `collections`). Departing from the story text ("keep every export") would break them, so the rewrite **keeps all of**: `Source`, `Row`, `Field`, `Collection`, `schema`, `Filter`, `Query`, `useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `uploadPicture`, `newId`, `collections`, `setCollection`, `stretched`, `LONG_WORD`, `SLOW_DATA_MS`. Their meaning changes only as follows; no screen changes.

- `collections()` / `setCollection(name, rows)` — a client-side **read-through cache** of the last rows fetched per collection (every successful list or record read stores its rows in it). `fields.tsx` uses it to infer choices and `nameIn`; `editable.tsx` writes it from the Studio canvas. It is not a source of truth and no hook reads rows from it.
- `uploadPicture` — **kept but not wired**: no collection has a picture field, there is no upload endpoint. It rejects with `Error("Pictures are not supported.")` instead of returning a data URL, so nothing silently stores a picture the server would refuse.
- `newId` — kept; used only for the client-side key of an unsaved row. The server makes every real id (`uuid`).
- `stretched`, `LONG_WORD`, `SLOW_DATA_MS` and the `agentteam:long-data` / `agentteam:slow-data` switches stay: long-data is applied to rows as they arrive from the API; slow-data holds the first response for `SLOW_DATA_MS` through `track()`.
- Types: `Row._source` stays optional (the API never returns it). `Source` is unchanged. `Row.id` is a uuid string.

### 3.1 Base and the one request function

Base = `import.meta.env.VITE_API_URL ?? "/api"`; a trailing slash is trimmed. Every request — list, record, write — goes through **one** function `request(method, path, init)` that (a) calls `fetch` with `credentials: "include"` (reads need the session cookie as much as writes: orders and accounts answer 401 without it), (b) is wrapped in `track()` from `src/lib/first-data.ts`, (c) parses the body, (d) throws on non-2xx (§3.5). Nothing else calls `fetch`.

### 3.2 `Query` → query string (the parameters of §3.6, §3.12)

| `Query` | Sent as | Rule |
|---|---|---|
| `where.f = "x"` / number / boolean | `f=x` | a value that is empty (`""`, `undefined`, empty list, range with neither end) sends **nothing** |
| `where.f = ["a","b"]` | `f=a&f=b` | repeated, never comma-joined (services §3.12; the mock's `a,b` comment is obsolete) |
| `where.f = {from, to}` | `f_from=…` and/or `f_to=…` | an end that is empty is omitted. `where.date = {from,to}` therefore is `date_from` / `date_to`, which §3.12 defines; `where.late`, `where.deliveredOn`, `where.driverId`, `where.status` pass through under their own names |
| `q` | `q=<trimmed words>` | omitted when blank |
| `search` | `search=name,email` | comma list; sent **only** with a non-blank `q` |
| `sort` | `sort=<field>` or `sort=-<field>` | omitted when blank, so the server's default (`position`, `id`) applies |
| `page` (given) | `page=<n>&limit=<pageSize>` | `items` is that page alone |
| `page` (absent) | `page=1&limit=<pageSize>`, then `page=2…` on each `loadMore()` | `items` grows |
| `pageSize` | `limit`, default 12, clamped to 1–100 before sending | the server clamps too (§2.4) |

The backend answers `400 UNKNOWN_PARAMETER` for a parameter it does not define, so the layer never invents one (no `_source`, no `t=` cache-buster). The layer never filters, sorts or searches the loaded rows (SC-23).

### 3.3 `useCollection(name, query)` — behaviour

- Fetches **page 1 on mount** and again whenever `name` or the serialised query changes; `items` is reset first so a stale list is never shown for a new filter. Returns the unchanged shape `{ items, total, pages, page, hasMore, loading, error, loadMore }`: `total` is the response's `total`; `pages = max(1, ceil(total / limit))`; `hasMore = query.page === undefined && items.length < total`.
- `loadMore()` fetches the next page and appends it, dropping a row whose `id` is already held (offset paging drifts when a record is added between two pages). A second call while one is in flight does nothing.
- A response for a request that has been superseded (new query, unmount) is discarded: an `AbortController` per fetch, and a sequence number checked before `setState`.
- `page` beyond the end — a person narrowed a filter while on page 7: the server answers `200` with `items: []` and the true `total` (never 404); the hook then fetches the last page once, so the screen shows that page, as the mock did.
- **Error state (SC-24)**: any failure — network, `5xx`, `401`, `404` — sets `error` (an `Error` whose message is §3.5's), sets `loading` to `false`, and keeps the rows of the previous successful response only for a `loadMore` failure (page 1 failure → `items: []`). Never an endless `loading`.
- `loading` is `true` while any fetch of this hook is in flight, **and** while the first response has not arrived. The first request is registered with `track()` before the first paint of the page that needs it, so `<main>` stays hidden for at most `FIRST_DATA_MAX_MS` (1.5 s) and does not shift (SC-27).

### 3.4 `useRecord(name, id)`, `saveRecord`, `deleteRecord` and refetch

- `useRecord` → `GET /v1/<name>/<id>` (`settings` → `/v1/settings/rules`). Returns `{ item, loading, error }`. A `404` is **not** an error: `item` is `undefined`, `error` is `null`, `loading` is `false` — the "not found" the screens already draw (SC-28). Any other failure sets `error`. An `id` of `undefined` sends nothing.
- `saveRecord(name, row)` → `POST /v1/<name>` when `row.id` is absent, else `PUT /v1/<name>/<row.id>`. Body: the row without any key that starts with `_` and without `created_at`; the read-only echoes the server accepts and ignores (`id`, `updated_at`, `status`, `late`, `minutesPast`, `driverName`; services §2.5) may stay, which is what lets a screen send back a record it read. Resolves to the saved record from the response (`201`/`200`) and stores it in the cache. **`late` is never added by the layer** (SC-5).
- `deleteRecord(name, id)` → `DELETE /v1/<name>/<id>`, resolves on `204`.
- After a **successful** write every mounted `useCollection` and `useRecord` on that collection refetches: a module-level counter per collection, bumped after the response, observed through `useSyncExternalStore`, included in each hook's fetch effect. A hook in "grow" mode refetches pages `1…n` together and replaces its rows. A write that fails changes nothing and bumps nothing. A write to `orders` also bumps `accounts`? **No** — nothing in `accounts` depends on an order's content; `driverName` is part of the order.
- Cross-story note: `accounts` has no `POST` (`405`, services §3.8 end): accounts are made only by `POST /v1/auth/sign-up`. `src/pages/SignUp.tsx` calls `saveRecord` today; story 3 moves it to the auth endpoint with its own client. This story does not touch the page.

### 3.5 Error → `Error` message (SC-25)

Read the body as the envelope `{error:{code,message,details,request_id}}`. `Error.message` is:

1. for `422 VALIDATION_FAILED` with `details`: the `details[].message` texts joined with a space (the server's text, e.g. "Customer is at most 60 characters.");
2. otherwise `error.message` (this carries the three word-for-word `409` messages and `"That email and password do not match."`);
3. when the body is not the envelope (a proxy page, empty): `"The server answered <status>."`;
4. when `fetch` itself fails (offline, DNS, refused): `"The server could not be reached. Check the connection and try again."`

The thrown object is an `ApiError extends Error` carrying `status`, `code`, `details` and `requestId`, so a screen can branch on `error.code` without parsing text. It is an **additive** export; no existing screen needs it. A write is never retried by the layer (services §2.6).

## 4. Errors used by this story

All from the project catalog: `MALFORMED_REQUEST` 400, `VALIDATION_FAILED` 422 (`INVALID_VALUE`), `UNAUTHENTICATED` 401, `PERMISSION_DENIED` 403, `NOT_FOUND` 404 (unbuilt collection routes, via the mux catch-all), `INTERNAL` 500 (a failed query or transaction), `UNAVAILABLE` 503 (refused connection only). No new code, no new detail code.

## 5. Contract evolution

Additive only: three admin endpoints and one frontend export (`ApiError`). The mock's `a,b` multi-value comment in `src/data/index.ts` is replaced by repeated parameters, which no merged code depended on. `/healthz` is unchanged but now answers `200` only after migrations **and** the boot sequence (`EnsureRules`, `FirstStart`) have run.

## 6. Requirement → contract traceability

| Requirement | Where |
|---|---|
| DATA-001 AC-1 (rule exists from first start) | ERD delta §3 boot step 1 |
| DATA-005 AC-1…AC-9 | §2 above; ERD delta §3 (demo model, load, clear, boot) |
| DATA-006 AC-1…AC-6 | §3 above |
| DATA-002 AC-10, DATA-003 AC-2/3 | §3.2 (parameters), §3.4 (writes); the routes themselves are stories 3–7 |
