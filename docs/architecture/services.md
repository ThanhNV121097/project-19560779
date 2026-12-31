# Service & Interface Design — Runsheet

Last updated: 2026-12-31
Source: `docs/auth/SRS.md`, `docs/board/SRS.md`, `docs/data/SRS.md`, `docs/orders/SRS.md`, `docs/reports/SRS.md`, `docs/site/SRS.md`, `docs/architecture/erd.md`, `docs/architecture/overview.md`

Every path below is written the way the backend mounts it: `/v1/...`, never `/api/v1/...`. Browsers reach it as `/api/v1/...`; the edge strips `/api`.

## 1. Service map

```mermaid
flowchart LR
    Browser[Vite + React frontend<br/>nginx static] -->|"HTTPS /api/v1, JSON + cookie"| Edge[Edge proxy<br/>strips /api]
    Edge --> API[Go API service]
    API -->|SQL, pgx| DB[(PostgreSQL 16)]
```

| Service | Responsibility | Owns (tables) | Depends on | Deploy unit |
|---|---|---|---|---|
| `api` (Go, `code/backend/cmd/api`) | Accounts and sessions, orders and delivery, the late rule and the board view, weekly report, demo data, CSV export | `accounts`, `sessions`, `orders`, `settings`, `app_state` | PostgreSQL | one container |
| `frontend` (nginx) | Serves the built SPA; holds no data and no rule | none | `api` through the edge | one container |

Inside `api`, one package owns each table and is the only code that writes it: `internal/auth` → `accounts`, `sessions`; `internal/orders` → `orders`; `internal/board` → `settings`; `internal/demo` → `app_state` (and the demo rows it flags with `source='demo'`). `internal/collections` is the generic list/get/write transport for `accounts`, `orders` and `settings`; it never touches a table directly, it calls the owning package's hooks, which hold the business rules (who may write, which fields are server-only). `internal/reports` reads `orders` and `accounts` and writes nothing.

**Why these boundaries** — single service: no boundary justified yet. Eight users, a few dozen orders a day, one team, one release cadence; a second service would add a network hop and a partial-failure mode with nothing to gain. The frontend is separate only because it is static files.

## 2. Cross-cutting contract

### 2.1 Base

- Base URL: `{scheme}://{host}/v1` as the backend mounts it; the browser calls `/api/v1/...`. `GET /healthz` sits outside `/v1`.
- Content type: `application/json; charset=utf-8`. Two endpoints answer `text/csv; charset=utf-8` (§3.22, §3.26). A write whose `Content-Type` is not `application/json` is refused with `400 MALFORMED_REQUEST`.
- Versioning: URL path major version. Only breaking changes mint `/v2`.
- Trace header: `X-Request-Id` accepted (short plain token), generated if absent, echoed on every response, present in every log line and in every error body.
- **JSON naming — a deviation from the usual `snake_case` rule, recorded once.** The three record shapes (`Account`, `Order`, `Rules`) use the names in `src/data/schema.json` verbatim: `driverId`, `dueBy`, `graceMinutes`, `dayCutoff`, `orderIntake`, plus `updated_at`. The data layer and every screen already speak those names and the overview fixes "the API adapts the columns, not the frontend". Every other payload (board view, report, stops, errors) also uses `camelCase` so one response never mixes two styles; the only `snake_case` keys anywhere are `updated_at`, `request_id` and the `_from` / `_to` query suffixes. Query parameters are `camelCase` for the same reason (`deliveredOn`, `driverId`).
- Timestamps: RFC 3339 with offset. Calendar dates `YYYY-MM-DD`. Times of day `HH:MM` (24-hour, zero-padded). Every day, week and "now" is cut in the business zone by `bizclock` (`BUSINESS_TIMEZONE`, default `Asia/Ho_Chi_Minh`); the browser's clock decides nothing.
- IDs are strings (uuid) on the wire.
- Absent and `null` in a write: **absent means unchanged, `null` means clear** (only nullable fields: `driverId`, `dueBy`). An empty string for `dueBy` or `driverId` is the same as `null`.
- Unknown fields in responses: consumers ignore them. Adding a response field is additive.

### 2.2 Authentication and authorization

| Aspect | Decision |
|---|---|
| Mechanism | Server-side session. Sign-in or sign-up creates a `sessions` row and answers `Set-Cookie: runsheet_session=<token>`; the cookie value is 32 random bytes, base64url; only its SHA-256 is stored. **No signing key exists** — there is nothing to sign — so no signing secret is configured or required. |
| Cookie | `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=1209600`, `Secure` whenever `APP_ENV=production`. Sign-out clears it (`Max-Age=0`). |
| Token lifetime | 14 days from sign-in, fixed (not extended by use). |
| Refresh | none. An expired session is a `401`; the person signs in again. |
| Transport | The cookie. There is no `Authorization` header and no token in any body. |
| Roles | `manager`, `driver`. Read from `accounts` on every request (joined to the session), so a role change applies on the person's next request (AUTH-003.4). Never taken from the request. |
| Enforcement point | Middleware `RequireRole` answers 401 (no valid session) or 403 (wrong role) **before** the handler runs; the handler then applies the per-resource scope in SQL (`WHERE driver_id = <session account>`), never from a request field. |
| CSRF | `SameSite=Lax` plus the JSON-only content type of every write; there are no state-changing `GET`s. |
| Starting accounts | At start the backend creates or updates one account per role from `MANAGER_EMAIL` / `MANAGER_PASSWORD` (role `manager`) and `DRIVER_EMAIL` / `DRIVER_PASSWORD` (role `driver`), `source='owner'`, password stored with `password.Hash`; a pair with either value empty is skipped. They are the owner's own sign-ins, supplied by the system (declared with `request_secret`); no default password exists in the code or the repository. Because a starting manager exists, the first-sign-up-becomes-manager rule (AUTH-001.4) only fires on an installation that has no starting manager. |

Visibility table (who may call what is per endpoint in §3):

| Resource | Visitor | Driver | Manager |
|---|---|---|---|
| Sign-up, sign-in, session lookup | yes (lookup: 401 without session) | yes | yes |
| `settings` read | yes | yes | yes |
| `settings` write | 401 | 403 | yes |
| `accounts` | 401 | own account only | all |
| `orders` read | 401 | own orders only | all |
| `orders` write, delete | 401 | 403 | yes |
| deliver / undo | 401 | own orders only | any order that has a driver |
| board, report, admin, export | 401 | 403 | yes |
| `/me/stops` | 401 | yes | 403 |

### 2.3 Error contract

Every non-2xx response from `/v1` has this shape (written only through `apikit.Fail` / `apikit.Write`):

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Some values are not valid.",
    "details": [
      { "field": "customer", "code": "TOO_LONG", "message": "Customer is at most 60 characters." }
    ],
    "request_id": "9f3a1c0b2d4e"
  }
}
```

Consumers branch on `error.code`, then on `details[].code` where the endpoint says so. `message` is display text. **Exception, stated once:** the three messages the SRS shows to the person word for word are part of the contract — `"A delivered order cannot be reassigned. Undo the delivery first."`, `"A delivered order stays in the records."` and `"You cannot delete your own account."` — as is `"That email and password do not match."` for a failed sign-in.

**Error catalog** — the closed set for the project.

| Code | HTTP | Meaning | Retryable |
|---|---|---|---|
| `MALFORMED_REQUEST` | 400 | Body is not valid JSON, is empty where a body is required, has the wrong content type, a field has the wrong JSON type, the body carries a field this contract does not define (`details[].code = UNKNOWN_FIELD`), or the query carries a parameter the endpoint does not define (`UNKNOWN_PARAMETER`) | no |
| `VALIDATION_FAILED` | 422 | Well-formed request whose values break a rule; `details` names every wrong field | no |
| `UNAUTHENTICATED` | 401 | No valid session, or a failed sign-in | no |
| `PERMISSION_DENIED` | 403 | Signed in, wrong role or not their order | no |
| `NOT_FOUND` | 404 | Does not exist, or is not visible to this caller | no |
| `METHOD_NOT_ALLOWED` | 405 | The record kind exists but is not added to or deleted this way (`POST /v1/accounts`, `POST`/`DELETE` on `settings`); carries `Allow` | no |
| `CONFLICT` | 409 | Violates a state invariant; `details[0].code` says which (§2.3.1) | no |
| `RATE_LIMITED` | 429 | Sign-in or sign-up allowance used; honour `Retry-After` | yes |
| `INTERNAL` | 500 | Unexpected failure, including a failed query; details logged, never returned | yes |
| `UNAVAILABLE` | 503 | The database refused the connection, or the process is shutting down | yes |

Any endpoint can return `INTERNAL` and `UNAVAILABLE`; per-endpoint lists below name the others.

#### 2.3.1 Closed sets of detail codes

| Used with | Codes |
|---|---|
| `VALIDATION_FAILED` | `REQUIRED`, `TOO_LONG`, `TOO_SHORT`, `INVALID_FORMAT`, `OUT_OF_RANGE`, `NOT_A_WHOLE_NUMBER`, `INVALID_TYPE`, `INVALID_VALUE` (not one of the allowed values), `ALREADY_USED` (a unique value held by another record), `NOT_A_DRIVER`, `UNKNOWN_FIELD` (collection writes only, §2.5) |
| `MALFORMED_REQUEST` | `UNKNOWN_FIELD`, `UNKNOWN_PARAMETER`, `INVALID_TYPE` |
| `CONFLICT` | `EMAIL_TAKEN` (sign-up), `LAST_MANAGER`, `SELF_DELETE`, `HAS_ORDERS`, `DELIVERED_LOCKED`, `NO_DRIVER` |

### 2.4 Pagination

One scheme for every list that grows (accounts, orders): **offset pages**, mandated by DATA-002 and the unchanged data-layer exports (`useCollection` "load more", the table pager). It is acceptable here because the lists are small (≤ ~20,000 orders a year), written by few people, and every list has a unique total order.

```
GET /v1/orders?page=1&limit=20&sort=-date
```

```json
{ "items": [ ... ], "total": 45, "page": 1, "limit": 20 }
```

| Aspect | Decision |
|---|---|
| Style | offset: `page` (1-based) and `limit` |
| Default | `page=1`, `limit=20` |
| Max limit | 100 |
| Over the max limit | **clamped to 100** and the response says `limit: 100` — DATA-002 AC-3 requires it; this deviates from the project's reject-don't-clamp rule on purpose. A `limit` below 1 or not an integer, and a `page` below 1 or not an integer, are `422 VALIDATION_FAILED` naming `limit` / `page`. |
| `total` | Count of **every** matching record at the time of the request, not of the page |
| Default sort | `position`, then `id` — stable and unique. Any `sort` gets `id` appended as the tiebreaker. |
| Collection envelope | `{items,total,page,limit}` for `accounts`, `orders`, `settings`. Non-paged lists elsewhere are `{ "items": [...] }` — an object, never a bare array. (The envelope key is `items`, not `data`, because the data layer already reads `items`.) |

### 2.5 Validation boundary

Input is validated **at the edge, in the handler layer, before any package logic**: `apikit.Decode` for typed bodies, the collection reader's schema check for collection writes, and a query-parameter parser for every `GET`. Downstream code (stores, SQL builders) trusts what reaches it. The database constraints in the ERD are the backstop, not the message: a `23514` / `23505` that escapes is mapped by `apikit.Classify`, but the handler is expected to have answered with a field-naming `422` first.

- **A body field the contract does not define is rejected, never ignored: `400 MALFORMED_REQUEST` with `details[].code = UNKNOWN_FIELD`** (done by `apikit.Decode` for every typed body: auth, deliver, demo, settings-free endpoints).
- **Documented exception — the three collection writes (`POST`/`PUT` on `orders`, `PUT` on `accounts` and `settings`).** DATA-001 AC-4 and DATA-003.3 require a field "not in the schema" to be `422` naming that field, so these bodies are read as an object and checked key by key: a key that is neither a writable field nor a read-only echo (below) answers `422 VALIDATION_FAILED` with `details[] = {field, code: UNKNOWN_FIELD}`. Invalid JSON, a wrong content type and a non-object body are still `400`.
- **Read-only echoes.** The data layer sends back a record it read. So these keys are **accepted and ignored** on collection writes, because the contract defines them as server-owned: `id`, `updated_at`, `status`, `late`, `minutesPast`, `driverName`. A client therefore can never set status or the late flag (ORD-005.1, DATA-001.5) — and the delivered state is reachable only through `POST /v1/orders/{id}/deliver`.
- **Query parameters** not defined by the endpoint → `400 MALFORMED_REQUEST` (`UNKNOWN_PARAMETER`). A filter field name or `sort` field that is not in the whitelist built from the schema → `422` naming `sort`/the field; identifiers never come from the request into SQL, values are always `$n`.
- Strings are trimmed (`name`, `email`, `customer`, `address`, `code`); lengths are counted in characters. Limits: account `name` 60, `email` 100, `password` 8–100; order `code` 12, `customer` 60, `address` 120, `items` 80, `notes` 200; `settings.orderIntake` 80. Body cap 1 MiB.
- `password` is accepted up to 100 characters although bcrypt reads only 72 bytes; `internal/password` must make a longer password hash without error (pre-hash with SHA-256, or the contract is broken).

### 2.6 Idempotency

No `Idempotency-Key` header is used. The writes that a driver's retry can repeat are idempotent by their state: `POST /v1/orders/{id}/deliver` on a delivered order answers 200 and keeps the **first** delivery time (ORD-009.3); `undo-delivery` on an open order answers 200 and changes nothing; `POST /v1/auth/sign-out` always answers 204; `POST /v1/admin/demo/load` twice adds nothing. `POST /v1/orders` and `POST /v1/auth/sign-up` are not idempotent: a repeated order creates a second order with the next code, a repeated sign-up answers `409 EMAIL_TAKEN`. The UI disables the button while a request is in flight (ORD-011.1); the caller never auto-retries a non-idempotent write.

### 2.7 Shared shapes

**Session** — `{ "id": "…", "name": "Priya Nair", "email": "priya@example.com", "role": "driver" }`. No password, no hash, ever.

**Account** — `{ "id", "name", "email", "role", "updated_at" }`. `email` is returned to a manager and to that person only; a driver reading their own account gets their own email.

**Rules** (the one `settings` record) — `{ "id": "rules", "graceMinutes": 10, "dayCutoff": "18:00", "orderIntake": "Typed in by the manager", "updated_at": "…" }`.

**Order**

```json
{
  "id": "6f1c…",
  "code": "#1211",
  "customer": "Harbour Cafe",
  "address": "3 Quay Street",
  "driverId": "a1b2…",
  "driverName": "Priya Nair",
  "dueBy": "10:00",
  "date": "2026-12-31",
  "status": "assigned",
  "late": "overdue",
  "minutesPast": 11,
  "items": "2 boxes",
  "notes": "Ring twice",
  "updated_at": "2026-12-31T03:04:05+00:00"
}
```

| Field | Type | Nullable | Description |
|---|---|---|---|
| `id` | string | no | uuid |
| `code` | string | no | `#1001`…, unique, ≤ 12 characters |
| `customer`, `address` | string | no | ≤ 60 / ≤ 120 |
| `driverId` | string | yes | account id of a `driver`; `null` = no driver |
| `driverName` | string | yes | read-only; the driver's name, `null` when no driver |
| `dueBy` | string `HH:MM` | yes | `null` = any time that day |
| `date` | string `YYYY-MM-DD` | no | the **order date** (charts, gauge, weekly report) |
| `status` | enum `waiting` \| `assigned` \| `delivered` | no | read-only, server-decided |
| `late` | enum `overdue` \| `ok` | no | read-only, computed per request by the one late rule (BOARD-001): open → `overdue` when past its limit; delivered → `overdue` only if delivered late |
| `minutesPast` | integer | yes | read-only; set only for an open late order dated today (now − `dueBy`, or now − `dayCutoff` with no time; grace not subtracted), else `null` |
| `items`, `notes` | string | no | ≤ 80 / ≤ 200, `""` when empty |
| `updated_at` | string | no | RFC 3339 |

The delivery moment and the delivered-late mark are never in the response; they surface only through `status`, `late` and the delivered-today filters/figures.

**Order summary** (inside board and stops views) — the same object; no second shape.

## 3. Endpoints

Conventions used below: **Auth** is the role required; "any session" means manager or driver. Every protected endpoint can also return `401 UNAUTHENTICATED` (no valid session) and, where it says a role, `403 PERMISSION_DENIED`; `INTERNAL` and `UNAVAILABLE` are possible everywhere and not repeated. Path parameter `{id}` is a uuid string; a value that is not a uuid answers `404 NOT_FOUND` (never 400: an id that cannot exist does not exist).

### 3.1 `GET /healthz`

**Purpose** — liveness and database reachability for compose and the deploy. **Traces to** — none (operations). **Auth** — none. Outside `/v1`.
**Success** — `200 {"status":"ok"}`, only after migrations ran. **Errors** — `503 UNAVAILABLE` when the database does not answer within 2 s.

### Accounts and sessions

### 3.2 `POST /v1/auth/sign-up`

**Purpose** — create an account, role decided by the server, and sign it in. **Traces to** — AUTH-001. **Auth** — none. **Rate limit** — 10 per hour per address (`limits.SignUp`).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `name` | string | yes | trimmed, 1–60 |
| `email` | string | yes | trimmed and lower-cased by the server; 3–100; form `x@y.z` |
| `password` | string | yes | 8–100 characters; stored only as a bcrypt hash |

**Success** — `201`, `Set-Cookie: runsheet_session`, body **Session**. Role is `driver`, except `manager` when no account that can sign in has role `manager` (decided under `pg_advisory_xact_lock(hashtext('accounts.roles'))`, so two simultaneous first sign-ups cannot both become manager). A client can never send `role`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong content type, any field other than the three (`role` included → `UNKNOWN_FIELD`) |
| `VALIDATION_FAILED` | 422 | `name` empty/over 60; `email` not `x@y.z` or over 100; `password` under 8 or over 100. `details` lists every wrong field in the order name, email, password |
| `CONFLICT` | 409 | email already has an account, compared case-insensitively (`details[0] = {field:"email", code:"EMAIL_TAKEN"}`); two simultaneous sign-ups: the loser gets this via the unique index |
| `RATE_LIMITED` | 429 | allowance used |

### 3.3 `POST /v1/auth/sign-in`

**Purpose** — start a session. **Traces to** — AUTH-002. **Auth** — none. **Rate limit** — 20 per hour per address (`limits.SignIn`).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `email` | string | yes | non-empty; matched case-insensitively |
| `password` | string | yes | non-empty |

**Success** — `200`, `Set-Cookie: runsheet_session` (new session, 14 days), body **Session**. Expired sessions are purged at this moment.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, unknown field |
| `VALIDATION_FAILED` | 422 | `email` or `password` empty (`REQUIRED`) |
| `UNAUTHENTICATED` | 401 | wrong email, wrong password, or an account with no password (a demo member): **one identical message** `"That email and password do not match."`, and the same work is done (a hash check runs even when the email is unknown) so timing does not tell which was wrong |
| `RATE_LIMITED` | 429 | allowance used |

### 3.4 `POST /v1/auth/sign-out`

**Purpose** — end the session. **Traces to** — AUTH-003.3. **Auth** — none required. **Body** — none.
**Success** — `204`, `Set-Cookie` clearing the cookie; the session row is deleted so the old cookie answers 401. Always 204, with or without a session (idempotent). **Errors** — none beyond the universal two.

### 3.5 `GET /v1/auth/session`

**Purpose** — who is signed in; called on every page load. **Traces to** — AUTH-003.1, AUTH-003.2, AUTH-003.4, AUTH-004. **Auth** — any session.
**Success** — `200` **Session** (role is the current one in `accounts`). **Errors** — `401 UNAUTHENTICATED` (no cookie, unknown token, or older than 14 days).

### 3.6 `GET /v1/accounts`

**Purpose** — the team list and the driver pickers. **Traces to** — AUTH-004.3, AUTH-005.1, AUTH-005.6, DATA-002, DATA-004.2, SITE-002.2. **Auth** — any session; a driver gets only their own account.

| Name | In | Type | Constraints |
|---|---|---|---|
| `page`, `limit` | query | integer | §2.4 |
| `q` | query | string | case- and accent-insensitive contains over the fields in `search` |
| `search` | query | comma list | any of `name`, `email`; default both |
| `role` | query | `manager` \| `driver`, repeatable | either value; empty value filters nothing |
| `sort` | query | `name` \| `email` \| `role` \| `updated_at`, prefixed `-` for descending | default `position`, `id` |

**Success** — `200 {items:[Account], total, page, limit}`. Search, filter and total are answered by the database over all accounts. For a driver the scope is the session account regardless of any parameter.

**Errors** — `401`; `400 MALFORMED_REQUEST` (unknown parameter); `422 VALIDATION_FAILED` (`page`, `limit`, `role`, `sort`, `search` value).

### 3.7 `GET /v1/accounts/{id}`

**Purpose** — one account. **Traces to** — AUTH-004.3, DATA-002.5. **Auth** — any session.
**Success** — `200` **Account**. **Errors** — `401`; `404 NOT_FOUND` (no such id, or a driver asking for another person's account).

### 3.8 `PUT /v1/accounts/{id}`

**Purpose** — the manager changes a person's name, email or role (the Team edit dialog). **Traces to** — AUTH-005.2–5.4, AUTH-005.7, DATA-003. **Auth** — manager. Partial: absent field = unchanged.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `name` | string | no | trimmed, 1–60 |
| `email` | string | no | trimmed, lower-cased, 3–100, `x@y.z`, not another account's |
| `role` | `manager` \| `driver` | no | closed set |

Read-only echoes `id`, `updated_at` are accepted and ignored (§2.5); `password` is not accepted (→ `422 UNKNOWN_FIELD`): the brief has no password change.

**Success** — `200` **Account**, `updated_at` moved. The role check and write run in one transaction under `pg_advisory_xact_lock(hashtext('accounts.roles'))`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON or content type, body not an object |
| `VALIDATION_FAILED` | 422 | a field breaks its rule; `email` held by another account (`details = {field:"email", code:"ALREADY_USED"}`); a key outside the schema (`UNKNOWN_FIELD`) |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver (role unchanged) |
| `NOT_FOUND` | 404 | unknown id |
| `CONFLICT` | 409 | `LAST_MANAGER`: the account is the last manager that can sign in (has a password) and the request sets another role |

### 3.9 `DELETE /v1/accounts/{id}`

**Purpose** — remove an account. **Traces to** — AUTH-005.5. **Auth** — manager. **Success** — `204`; the account's sessions go with it.

| Code | HTTP | Trigger |
|---|---|---|
| `CONFLICT` | 409 | checked in this order: `SELF_DELETE` — the id is the caller's own (`"You cannot delete your own account."`); `LAST_MANAGER`; `HAS_ORDERS` — any order references the account as driver |
| `NOT_FOUND` | 404 | unknown id |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | |

`POST /v1/accounts` answers `405 METHOD_NOT_ALLOWED` with `Allow: GET` on the collection: accounts are made only by sign-up (§3.2).

### Late rule

### 3.10 `GET /v1/settings` and `GET /v1/settings/rules`

**Purpose** — read the one late rule; the sign-in page quotes `graceMinutes`. **Traces to** — BOARD-001.1, BOARD-005, DATA-001.4, DATA-004.3. **Auth** — **none** (visitors too).
**Success** — `GET /v1/settings`: `200 {items:[Rules], total:1, page:1, limit:20}` (the list answers the data layer's `useCollection("settings")`; it accepts and ignores `page`/`limit`). `GET /v1/settings/rules`: `200` **Rules**.
**Errors** — `400 MALFORMED_REQUEST` (unknown parameter); `404 NOT_FOUND` for any id other than `rules`.

### 3.11 `PUT /v1/settings/rules`

**Purpose** — the manager changes the late rule. **Traces to** — BOARD-001.9, BOARD-005, DATA-003.4. **Auth** — manager. Partial: absent = unchanged.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `graceMinutes` | integer | no | whole number 0–240 (`5.5` or `"10"` → `NOT_A_WHOLE_NUMBER` / `INVALID_TYPE`, 422) |
| `dayCutoff` | string | no | `HH:MM`, a real time (`25:00` → 422) |
| `orderIntake` | string | no | ≤ 80, may be empty |

**Success** — `200` **Rules**. The next read of any order, the board, the report or the stops uses the new rule: nothing is cached, no job runs.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON or content type, body not an object |
| `VALIDATION_FAILED` | 422 | field out of range/format, `graceMinutes` or `dayCutoff` sent as `null`/empty, a key outside the schema |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver |
| `NOT_FOUND` | 404 | an id other than `rules` |

`POST /v1/settings` and `DELETE /v1/settings/rules` answer `405 METHOD_NOT_ALLOWED` (`Allow: GET, PUT`); the record is never added to or deleted.

### Orders

### 3.12 `GET /v1/orders`

**Purpose** — paged, searched, filtered, sorted orders; the Orders table, the board's links, the home picture. **Traces to** — ORD-001, DATA-002, DATA-004.1, BOARD-003.2. **Auth** — any session: a manager sees all; a driver sees only orders whose `driverId` is their own account, applied in SQL from the session.

| Name | In | Type | Constraints / meaning |
|---|---|---|---|
| `page`, `limit` | query | integer | §2.4 |
| `q` | query | string | accent- and case-insensitive contains over `search` |
| `search` | query | comma list | any of `code`, `customer`, `address`, `items`, `notes`; default all five. The Orders page sends `code,customer,address` |
| `status` | query | `waiting` \| `assigned` \| `delivered`, repeatable | either of the values given |
| `driverId` | query | uuid, repeatable | either driver. **Ignored for a driver session** (scope comes from the session) |
| `late` | query | `overdue` \| `ok` | the Timing filter, answered with the one late test (`overdue` includes delivered-late) |
| `date` | query | `YYYY-MM-DD` | exactly that order date |
| `date_from`, `date_to` | query | `YYYY-MM-DD` | inclusive bounds on the order date |
| `deliveredOn` | query | `YYYY-MM-DD` | orders whose recorded delivery day (business zone) is that day, whatever their `date` (BOARD-002.7a); open orders never match |
| `code`, `customer`, `address`, `items`, `notes`, `dueBy` | query | string | exact match, repeatable (generic schema filter) |
| `sort` | query | `code`, `customer`, `address`, `driverId`, `dueBy`, `status`, `date`, `updated_at`, prefix `-` for descending | `driverId` sorts by the driver's name (no driver last); `status` by workflow rank waiting → assigned → delivered; `dueBy` no time last. Default `position`, `id`; `id` is always the final tiebreaker |

An empty value (`status=`) filters nothing. Filters combine with AND; repeated values of one filter combine with OR. Search, filter, sort and `total` are done by the database over every order, never over a page.

**Success** — `200 {items:[Order], total, page, limit}`.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | unknown parameter |
| `VALIDATION_FAILED` | 422 | `page`/`limit` not a positive integer; a date not a real `YYYY-MM-DD`; `status`/`late` not in its set; `sort` or `search` names a field outside the lists above; `driverId` not a uuid |
| `UNAUTHENTICATED` | 401 | no session |

### 3.13 `GET /v1/orders/{id}`

**Purpose** — one order (the order page, the edit dialog). **Traces to** — ORD-004.2, ORD-007.1, DATA-002.5, DATA-004.1. **Auth** — any session.
**Success** — `200` **Order**. **Errors** — `401`; `404 NOT_FOUND` — no such order, or a driver asking for another driver's or an unassigned order.

### 3.14 `GET /v1/orders/dates`

**Purpose** — the options of the Orders "Day" filter. **Traces to** — ORD-001.1. **Auth** — manager.
**Success** — `200 { "items": ["2026-12-31", "2026-12-30", …] }` — distinct order dates, newest first, at most 31. **Errors** — `401`, `403`, `400` (any query parameter).

### 3.15 `GET /v1/orders/next-code`

**Purpose** — the code preview in the "New order" dialog. **Traces to** — ORD-003.1, ORD-003.3. **Auth** — manager.
**Success** — `200 { "code": "#1211" }` — one above the highest `#<number>` code in use, `#1001` when none. A preview only, **never reserved**: `POST /v1/orders` allocates its own. **Errors** — `401`, `403`, `400` (any query parameter).

### 3.16 `POST /v1/orders`

**Purpose** — add an order. **Traces to** — ORD-003, ORD-005.1–3, BOARD-004.2, DATA-003.1. **Auth** — manager.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `customer` | string | yes | trimmed, 1–60 |
| `address` | string | yes | trimmed, 1–120 |
| `date` | string | yes | real `YYYY-MM-DD` |
| `dueBy` | string \| null | no | `HH:MM`; absent/null/`""` = any time |
| `driverId` | string \| null | no | an existing account whose role is `driver`; absent/null/`""` = no driver |
| `items` | string | no | ≤ 80 |
| `notes` | string | no | ≤ 200 |
| `code` | string | no | **ignored on create**: the server always allocates the code, so a preview sent back cannot collide |

The §2.5 read-only echoes are also ignored. Any other key → `422 UNKNOWN_FIELD`.

**Success** — `201`, `Location: /v1/orders/{id}`, body **Order**. Status is `assigned` when a driver was given, else `waiting`. The code is allocated inside the insert transaction under `pg_advisory_xact_lock(hashtext('orders.code'))`: `#` + (highest number in use + 1), starting `#1001`; two simultaneous adds never share a code, and the response carries the code actually saved.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong content type, body not an object |
| `VALIDATION_FAILED` | 422 | `customer`/`address`/`date` missing or empty (`REQUIRED`); over a maximum (`TOO_LONG`); `dueBy` not `HH:MM` (`25:99`); `date` not a date; `driverId` unknown or a manager's account (`NOT_A_DRIVER`); a key outside the schema |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver |

### 3.17 `PUT /v1/orders/{id}`

**Purpose** — edit an order, give it a driver, change the driver or take it back (also what "Give to…" on the board calls). **Traces to** — ORD-004, ORD-005, BOARD-004, DATA-003. **Auth** — manager. Partial: absent = unchanged, `null` clears `driverId` / `dueBy`.

Fields: those of §3.16 plus `code` (string, trimmed, 1–12, unique among orders; **writable here**). Status is derived: setting `driverId` makes an open order `assigned`; clearing it makes it `waiting`. A delivered order stays `delivered`; sending its **current** `driverId` unchanged is accepted (the data layer round-trips whole records), sending a different one or `null` is refused. Editing a delivered order's address, time, items, notes, code or customer is allowed and never rewrites its stored delivered-late verdict. `status` and `late` in the body are read-only echoes and cannot change state.

**Success** — `200` **Order** with `updated_at` moved and `late` / `minutesPast` recomputed.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | bad JSON, wrong content type, body not an object |
| `VALIDATION_FAILED` | 422 | a field breaks its rule (`REQUIRED` when emptied, `TOO_LONG`, `INVALID_FORMAT`); `code` held by another order (`{field:"code", code:"ALREADY_USED"}`); `driverId` unknown or not a driver (`NOT_A_DRIVER`); a key outside the schema |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / any driver, even for their own order |
| `NOT_FOUND` | 404 | unknown id |
| `CONFLICT` | 409 | `DELIVERED_LOCKED` — the order is delivered and `driverId` would change: `"A delivered order cannot be reassigned. Undo the delivery first."`; nothing changes |

**Notes** — concurrent saves: last write wins (`updated_at` shows the later one). The driver check (`FOR SHARE` on the account) and the write run in one transaction.

### 3.18 `DELETE /v1/orders/{id}`

**Purpose** — remove an order made by mistake. **Traces to** — ORD-006. **Auth** — manager. **Success** — `204`.

| Code | HTTP | Trigger |
|---|---|---|
| `CONFLICT` | 409 | `DELIVERED_LOCKED` — `"A delivered order stays in the records."`; the order remains |
| `NOT_FOUND` | 404 | unknown id |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver |

### 3.19 `POST /v1/orders/{id}/deliver`

**Purpose** — mark an order delivered (the driver's "Mark delivered", and the manager's button on the order page). **Traces to** — ORD-007.3, ORD-009, ORD-011, BOARD-001.6, BOARD-002.2. **Auth** — a driver, for their own order; a manager, for any order that has a driver. **Body** — none (an empty body is expected; a non-empty body is `400`).

The server alone sets the state: status `delivered`, the delivery moment = `bizclock.Now()` (the device clock is never read), and `delivered_late` = the delivery minute is later than the order's limit on its date, **or** the order is dated before the delivery day (BOARD-001.2, .3, .6; ORD-009 AC-12). The delivering driver is the order's assigned driver, also when a manager presses the button; the manager is not recorded.

**Success** — `200` **Order** with `status: "delivered"`. **Idempotent:** an already delivered order answers `200` with the same order and its **first** delivery time kept.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | a request body is present |
| `UNAUTHENTICATED` | 401 | no session |
| `PERMISSION_DENIED` | 403 | a driver, and the order is not theirs or has no driver; nothing changes |
| `NOT_FOUND` | 404 | unknown id (a manager or a driver alike; a driver asking for another driver's existing order gets 403 above, as ORD-009.4 requires) |
| `CONFLICT` | 409 | a manager, and the order has no driver (`NO_DRIVER`) |

### 3.20 `POST /v1/orders/{id}/undo-delivery`

**Purpose** — return a delivered order to `assigned`; clears the delivery moment and the delivered-late mark. **Traces to** — ORD-007.3, ORD-010. **Auth** — a driver for their own order; a manager for any. **Body** — none.
**Success** — `200` **Order** (`status: "assigned"`). **Idempotent:** an order that is not delivered answers `200` unchanged.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | a request body is present |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / a driver and not their order |
| `NOT_FOUND` | 404 | unknown id |

### 3.21 `GET /v1/orders/export`

**Purpose** — CSV of the orders the manager is looking at: "Export all" (every match) and "Export these N" (the page on screen). **Traces to** — ORD-002. **Auth** — manager.

Parameters: exactly those of §3.12 (filters, `q`, `search`, `sort`). **Without** `page` and `limit` the file holds every matching order, streamed; **with** both, the file holds that page of the same query (so "Export these N" is the same code and the same columns). `page` without `limit`, or the reverse, is `422`.

**Success** — `200 text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="orders-<today>.csv"`, header `X-Row-Count: <N>` (the data rows written). Body starts with a UTF-8 byte-order mark. Columns, in order: `Order, Date, Deliver by, Customer, Address, What is in it, Driver, Status, Late, Note`. `Driver` is the driver's name (empty with none); `Status` is the label `No driver` / `Assigned` / `Delivered`; `Late` is `Yes` / `No` from the server's flag; `Date` is `YYYY-MM-DD`; `Deliver by` is `HH:MM` or empty. Commas, quotes and line breaks inside a value are quoted; a value beginning with `=`, `+`, `-` or `@` is prefixed with `'`.

**Errors** — as §3.12 (`400`, `401`, `422`) plus `403 PERMISSION_DENIED` for a driver.

### Driver's phone

### 3.22 `GET /v1/me/stops`

**Purpose** — the driver's own list for today. **Traces to** — ORD-008, DATA-004.1, BOARD-001.7. **Auth** — driver. A manager gets `403` (the page shows the access notice).

The driver is the session account; nothing in the request selects it. **Stops** are the orders assigned to that driver that are **open and dated today or earlier**, or **delivered and dated today or delivered today** (delivery day, BOARD-002.7a). No parameters (`400` for any).

**Success** — `200`:

```json
{
  "today": "2026-12-31",
  "figures": { "total": 3, "left": 2, "delivered": 1, "late": 1 },
  "open": [ /* Order, ... */ ],
  "delivered": [ /* Order, ... */ ]
}
```

| Field | Type | Description |
|---|---|---|
| `today` | string | the business date, from the server's clock |
| `figures.total` | integer | stops in `open` + `delivered` (the ring's total) |
| `figures.left` | integer | `open.length` ("N stops left") |
| `figures.delivered` | integer | `delivered.length` ("Delivered — N so far today") |
| `figures.late` | integer | open stops whose `late` is `overdue` ("Late — N past their time") |
| `open` | Order[] | earliest `date` first, then earliest limit (`dueBy` + grace, or `dayCutoff` with no grace for an order with no time), then `code`; the first is the large card |
| `delivered` | Order[] | most recently delivered first |

Both arrays are bounded by one driver's day, so they are not paged.

**Errors** — `401`, `403`, `400`.

### Board

### 3.23 `GET /v1/board/today`

**Purpose** — the whole Today screen in one read, so every figure agrees; also the live figures of the manager's home picture. **Traces to** — BOARD-001, BOARD-002, BOARD-003.7, SITE-002.3. **Auth** — manager. No parameters (`400` for any). The screen re-reads it every 60 s and on window focus; no push channel exists.

**Success** — `200`:

```json
{
  "today": "2026-12-31",
  "weekStart": "2026-12-28",
  "orders": [ /* Order, ... */ ],
  "figures": { "total": 5, "delivered": 2, "open": 3, "assigned": 2, "noDriver": 1, "lateNow": 1 },
  "drivers": [
    { "id": "a1b2…", "name": "Priya Nair", "open": 1, "delivered": 1, "orderIds": ["6f1c…", "…"] }
  ],
  "lineChart": [ { "date": "2026-12-30", "delivered": 4, "late": 1 } ],
  "weekChart": [ { "date": "2026-12-28", "delivered": 6, "late": 2 } ],
  "onTimeRate": 75
}
```

| Field | Type | Nullable | Description |
|---|---|---|---|
| `today`, `weekStart` | string | no | business date and the Monday of this week |
| `orders` | Order[] | no | the **open** orders dated today or earlier, plus the **delivered** orders dated today or delivered today (BOARD-002.1); an order dated tomorrow or later is never in it. Order: late-flag orders first not required — the screen orders them; the server orders by `date`, limit, `code` |
| `figures.total` | integer | no | `orders.length` |
| `figures.delivered` / `open` | integer | no | delivered members / open members of `orders` |
| `figures.assigned` / `noDriver` | integer | no | open with / without a driver |
| `figures.lateNow` | integer | no | open and late (`late = overdue` and not delivered) |
| `drivers[]` | object | no | **one entry for every account with role `driver`**, idle ones included (0 and 0); `open` / `delivered` count that driver's members of `orders`; `orderIds` lists them, open ones first by limit, then delivered ones. The names a "Give to…" selector shows come from here as "Name · N open" |
| `lineChart[]` | object | no | the last nine distinct order dates up to today that have orders, oldest first: per date, that date's orders that are delivered, and that date's orders that are late (open late + delivered late). **Order date** key |
| `weekChart[]` | object | no | the same per date from `weekStart` to today that has orders (at most seven). Orders dated after today are in neither chart |
| `onTimeRate` | integer | yes | of the delivered orders dated `weekStart`..today, the percentage not delivered late, rounded to a whole number; `null` when none delivered (the gauge reads 0%). **The same function as the report's `onTimeRate` for `week=this`**, so the numbers cannot differ |

Two keys, never mixed (BOARD-002.7): `figures.delivered`, `drivers[].delivered` and the delivered members of `orders` use the **delivery day**; `lineChart`, `weekChart` and `onTimeRate` use the **order date**.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | any query parameter |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver |

**Notes** — assigning a waiting order from the board is `PUT /v1/orders/{id}` (§3.17) with `{ "driverId": "…" }`; no separate endpoint exists, which keeps BOARD-004 and ORD-005 one rule.

### Reports

### 3.24 `GET /v1/reports/weekly`

**Purpose** — the weekly figures, counted by the database. **Traces to** — REP-001, REP-002, BOARD-002.5. **Auth** — manager.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `week` | query | `this` \| `last` | no | default `this`; any other value → `422` naming `week` |

**Success** — `200`:

```json
{
  "week": "this",
  "from": "2026-12-28",
  "to": "2027-01-03",
  "countedThrough": "2026-12-31",
  "totals": { "orders": 10, "delivered": 8, "late": 2 },
  "onTimeRate": 75,
  "days": [ { "date": "2026-12-28", "delivered": 3, "late": 1 } ],
  "drivers": [ { "driverId": "a1b2…", "name": "Priya Nair", "orders": 4, "delivered": 3, "late": 1, "onTimeRate": 67 } ],
  "noDriver": { "orders": 3, "delivered": 0, "late": 1 }
}
```

| Field | Type | Nullable | Description |
|---|---|---|---|
| `from`, `to` | string | no | Monday and Sunday of the week (the screen prints "28 Dec 2026 to 3 Jan 2027") |
| `countedThrough` | string | no | the last day counted: `to` for `last`, today for `this` — an order dated after it is not counted |
| `totals` | object | no | orders of the week, delivered, late. **Late** = open orders late now + orders delivered late — the one late rule, never recomputed |
| `onTimeRate` | integer | yes | of the week's delivered orders, the percentage not delivered late, rounded; `null` when none delivered |
| `days[]` | object | no | each order date with orders in the week, ascending: delivered and late counts; empty array for an empty week |
| `drivers[]` | object | no | one row for every account with role `driver`, plus any other account that owns an order dated in the week; zeros when nothing that week; `onTimeRate` `null` when nothing delivered |
| `noDriver` | object | yes | the orders of the week with no driver (`delivered` is always 0); `null` when there are none |

**Key** — the **order date**: an order belongs to the week and day of its `date`, not of its delivery. Counts are `GROUP BY` in SQL; a week of 150 orders reports 150. A week with no orders is a normal `200` with zeros.

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | unknown parameter |
| `VALIDATION_FAILED` | 422 | `week` not `this` or `last` |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | no session / driver |

### 3.25 `GET /v1/reports/weekly/export`

**Purpose** — the weekly report as a spreadsheet file. **Traces to** — REP-003. **Auth** — manager. Parameter `week` as §3.24.
**Success** — `200 text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="weekly-report-<Monday date>.csv"`, UTF-8 byte-order mark. Header row `Driver, Orders, Delivered, Late, On time`; then one row per entry of `drivers[]` (all of them, in name order — search and screen sort never apply); then `No driver` when `noDriver` is not null; then `All drivers` with the `totals` and `onTimeRate`. `On time` is the whole-number percentage without a sign, empty when `null`. Quoting and `=`/`+`/`-`/`@` neutralising as §3.21. The numbers are computed by the same function as §3.24.
**Errors** — as §3.24.

### Demo data

### 3.26 `GET /v1/admin/demo`

**Purpose** — counts of demo rows. **Traces to** — DATA-005.4. **Auth** — manager.
**Success** — `200 { "accounts": 8, "orders": 41 }` (rows with `source='demo'`). **Errors** — `401`, `403`, `400` (any parameter).

### 3.27 `POST /v1/admin/demo/clear`

**Purpose** — wipe the sample team and every order before real use. **Traces to** — DATA-005.3. **Auth** — manager.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `confirm` | string | yes | exactly `CLEAR` |

**Success** — `200 { "accounts": <demo accounts deleted>, "orders": <orders deleted> }`. One transaction: **every order** is deleted first, then the accounts with `source='demo'`; the late rule, `app_state` and every account that can sign in remain. A restart does not load demo data again (`app_state.demo_first_start` stays `done`).

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | invalid JSON, unknown field |
| `VALIDATION_FAILED` | 422 | `confirm` absent, empty, `"clear"` or anything but `CLEAR` — **an empty body is read as `{}` on this endpoint, so it is 422 and not 400**; nothing is deleted |
| `UNAUTHENTICATED` / `PERMISSION_DENIED` | 401 / 403 | |

### 3.28 `POST /v1/admin/demo/load`

**Purpose** — put the demo team and orders back. **Traces to** — DATA-005.4. **Auth** — manager. **Body** — none.
**Success** — `200 { "accounts": n, "orders": n }` (demo rows existing after the call). **Idempotent:** if demo rows already exist nothing is added. Does not consult `app_state`. Dates are relative to the day of loading; codes continue after the highest in use. **Errors** — `400` (a body is present), `401`, `403`.

At first start, when `app_state` has no `demo_first_start` row, the backend inserts it and loads the demo data in the same transaction (`INSERT … ON CONFLICT DO NOTHING RETURNING`, load only if a row came back). Demo accounts have `password_hash NULL` and can never sign in.

### Collections not in the endpoint list

`GET/POST/PUT/DELETE /v1/<collection>` of DATA-003 exists for exactly the three collections and exactly the methods above: `accounts` (GET list, GET id, PUT, DELETE; POST → 405), `orders` (all five), `settings` (GET list, GET `rules`, PUT `rules`; POST, DELETE → 405). Any other collection name is `404 NOT_FOUND`. There is no upload endpoint: no collection has a picture field.

## 4. Asynchronous work

None. No job, queue or schedule exists. The late flag is computed on read, the delivered-late verdict is written at the moment of delivery, expired sessions are purged opportunistically inside sign-in, and the first-start demo load runs once during boot before the listener opens. Nothing is scheduled, so there is nothing to retry or dead-letter.

## 5. External integrations

None. The backend calls PostgreSQL only; no payment, email, SMS, map or sign-in-with-Google service is used (every such feature is AFTER LAUNCH and not built).

| System | Purpose | Protocol | Timeout | Retry | On failure | Secrets |
|---|---|---|---|---|---|---|
| PostgreSQL 16 | all data | pgx pool | 5 s per statement (context deadline); 2 s for the health ping; the pool waits ≤ 5 s for a connection | none inside a request: a read failing with `UNAVAILABLE` is retried by the caller (the board re-reads in 60 s; the driver's phone offers "try again"); writes are never auto-retried | `503 UNAVAILABLE` when the connection is refused or the process is draining, else `500 INTERNAL`. The screen keeps its last data and shows the server's message; a driver's press leaves the stop undelivered (ORD-011) | `DATABASE_URL` from compose / runtime — not a `request_secret`, never assembled from parts |

The starting-account pairs (`MANAGER_EMAIL`, `MANAGER_PASSWORD`, `DRIVER_EMAIL`, `DRIVER_PASSWORD`) are the owner's own sign-ins to this site, filled in by the system; listed in `code/backend/.env.example` as key names only.

## 6. Non-functional targets

| Aspect | Target |
|---|---|
| p95 latency (read) | ≤ 500 ms with 10,000 orders: orders list, board today, weekly report (DATA, BOARD, REP NFR) |
| p95 latency (write) | ≤ 1 s for deliver on a 1 Mbps connection; sign-in ≤ 1 s with 8 accounts (bcrypt cost 12 included) |
| Availability | one instance; the page keeps its last data while the API is unreachable |
| Rate limit | sign-up 10/hour and sign-in 20/hour per client address, each its own allowance (`internal/limits`); nothing behind a session is limited |
| Payload cap | 1 MiB request body; CSV streamed |
| Timeout (inbound) | 10 s per request except the two CSV exports (30 s); a longer request is cancelled and answers `503 UNAVAILABLE` |

## 7. Observability

- Every request line: `request_id`, method, path (route pattern, not the query string), status, duration in ms, account id and role when a session exists.
- Metrics per route: request rate, error rate by `error.code`, duration histogram.
- Never logged: passwords, session tokens or their hashes, the cookie header, request bodies, customer names and addresses, query strings (they can carry a search for a person).
- A `500` is logged with the underlying error and `request_id`; the response carries only the id.

## 8. Contract evolution

| Change | Additive or breaking | Migration path |
|---|---|---|
| First publication of every endpoint above | additive (nothing consumes an older shape) | — |
| New optional field on a record or a view (e.g. a delivery time) | additive | consumers ignore unknown response fields |
| New optional filter or query parameter | additive | — |
| A new order `status`, role or `late` value | breaking — these are closed sets and the UI branches on them | announce with `Deprecation`, ship the UI first, then the backend |
| `limit` over 100 rejected instead of clamped | breaking | would need `/v2`; do not |
| Renaming a JSON key (`driverId`, `dueBy`) | breaking | not planned; `src/data/schema.json` is the shared source |

## 9. Requirement → endpoint traceability

Every SRS requirement that reads or writes data maps to at least one endpoint, and every endpoint above appears here.

| Requirement | Endpoint(s) |
|---|---|
| AUTH-001 sign-up | §3.2 |
| AUTH-002 sign-in (4: cookie; 6: demo members can't sign in; 7 demo-mode sample buttons is front-end only, they sign in through §3.3 with sample accounts of the Studio preview) | §3.3, §3.10 (grace line on the page) |
| AUTH-003 session and sign-out | §3.4, §3.5 |
| AUTH-004 roles in pages and API | §2.2 middleware; §3.5; §3.6, §3.7 |
| AUTH-005 Team page | §3.6, §3.8, §3.9 |
| BOARD-001 late rule | computed in §3.12, §3.13, §3.17, §3.19, §3.22, §3.23, §3.24; stored rule §3.10, §3.11 |
| BOARD-002 today view | §3.23 |
| BOARD-003 Today screen | §3.23, §3.12 (chip links, search), §3.16 |
| BOARD-004 assign from the board | §3.17 |
| BOARD-005 Settings | §3.10, §3.11 |
| DATA-001 collections | §3.6–3.9, §3.10–3.11, §3.12–3.18, schema in `erd.md` |
| DATA-002 list / get / search / filter / sort | §3.6, §3.7, §3.12, §3.13 |
| DATA-003 writes | §3.8, §3.9, §3.11, §3.16, §3.17, §3.18 (+ the 405 rules) |
| DATA-004 each person reads only theirs | §3.6, §3.7, §3.12, §3.13, §3.22 |
| DATA-005 demo data | §3.26, §3.27, §3.28 |
| DATA-006 frontend data layer | consumes §2.4 and §3.6–3.18; no endpoint of its own |
| ORD-001 orders table | §3.12, §3.14 |
| ORD-002 export | §3.21 |
| ORD-003 add order | §3.15, §3.16 |
| ORD-004 edit order | §3.13, §3.17 |
| ORD-005 assign | §3.16, §3.17 |
| ORD-006 delete | §3.18 |
| ORD-007 deliver / undo from the order page | §3.19, §3.20 (minutes past from `minutesPast` in §3.13) |
| ORD-008 my stops | §3.22 |
| ORD-009 mark delivered | §3.19 |
| ORD-010 undo | §3.20 |
| ORD-011 pending / failure on the phone | client behaviour over §3.19; the contract's part is 403/404/503 and idempotency |
| REP-001 weekly figures | §3.24 |
| REP-002 report screen | §3.24 |
| REP-003 weekly CSV | §3.25 |
| SITE-001 home page (visitor) | **presentation only — maps to no endpoint** (words and example picture come from `content.json`) |
| SITE-002 home page (signed in) | §3.5 (role → button), §3.6 (team card), §3.23 (live picture) |
| SITE-003 frames, access notice, not-found | **presentation only**: the guard reads §3.5; no endpoint of its own |
| — (operations) | §3.1 |

Endpoints with no requirement of their own: §3.1 (operations); §3.14 and §3.15 trace to ORD-001.1 and ORD-003.1 above.

## 10. Open questions

| Question | Owner | Blocking |
|---|---|---|
| Collection writes answer an unknown key with `422` (DATA-001 AC-4) while every other body answers `400` (the project rule, `apikit.Decode`). Both are written down in §2.5; TestLead derives test cases from this split. Confirm PM is content with the split. | PM | no |
| `limit` above 100 is clamped to 100 (DATA-002 AC-3) against the project's reject rule — kept as the SRS says. | PM | no |
| Promoting a driver who still owns orders leaves orders pointing at a manager's account (ERD open question). This contract refuses nothing; the report lists such an account. | PM / stakeholder | no |
| Wording of the driver's pending and "not saved" states and of the network-error line on sign-in: UI-only, no contract effect. | PM | no |
