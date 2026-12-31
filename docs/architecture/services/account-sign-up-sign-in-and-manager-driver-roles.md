# Service contracts delta — Account sign-up, sign-in and manager/driver roles

Plan item 3 · module `auth` (AUTH-001..005). Paths are written as the backend mounts them (`/v1/...`, never `/api/v1/...`). The error envelope, catalog, detail codes, pagination, `Session` and `Account` shapes, cookie settings and role table are the project's (merged `services.md` §2). The endpoint definitions are merged `services.md` §3.2–3.9 and are **not restated**; this file records what the story adds, where the story text must yield to the merged contract, and the frontend swap.

## 1. What this story builds

| Endpoint | Merged § | Auth | Notes |
|---|---|---|---|
| `POST /v1/auth/sign-up` | 3.2 | none, `limits.SignUp` | 201 + cookie + Session |
| `POST /v1/auth/sign-in` | 3.3 | none, `limits.SignIn` | 200 + cookie + Session |
| `POST /v1/auth/sign-out` | 3.4 | none | 204, always |
| `GET /v1/auth/session` | 3.5 | any session | 200 Session / 401 |
| `GET /v1/accounts` | 3.6 | any session | driver: own account only |
| `GET /v1/accounts/{id}` | 3.7 | any session | driver, other id: 404 |
| `PUT /v1/accounts/{id}` | 3.8 | manager | name, email, role |
| `DELETE /v1/accounts/{id}` | 3.9 | manager | 204 |
| `POST /v1/accounts` | 3.9 end | — | `405 METHOD_NOT_ALLOWED`, `Allow: GET` |
| middleware `auth.RequireRole(roles ...string)` | 2.2 | — | consumed by every later story |

Not built here: orders, settings, the demo admin routes (they only receive `RequireRole("manager")` in place of the data story's stand-in).

## 2. Where the story text yields to the merged contract

| # | Story says | Contract says (built) | Frontend effect |
|---|---|---|---|
| 1 | Session comes from `GET /v1/session` | `GET /v1/auth/session` (§3.5) | `session.ts` calls `/v1/auth/session` |
| 2 | SC-6: duplicate sign-up shows the message under Email | The server answers **409** `CONFLICT`, `details[0] = {field:"email", code:"EMAIL_TAKEN"}`. A **422** on the sign-up route is for name/email/password rules only. (Edit on `/team` is the opposite: duplicate email is **422** `ALREADY_USED`, SC-40) | The client maps 409+`EMAIL_TAKEN` to the mock's `{ error: "taken" }`. The page is unchanged |
| 3 | "visitor `POST`, own record" under accounts endpoints | There is no `POST /v1/accounts`; sign-up is `POST /v1/auth/sign-up`; "own record" is `GET /v1/accounts/{own id}` or the one-item list | none |
| 4 | "a guest's own record opened again through a signed cookie" | No signed cookie; opaque random token, only its SHA-256 stored | none |
| 5 | SC-7 "stored password is a salted hash" | bcrypt via `password.Hash` (salt inside the hash); inputs over 72 bytes are pre-hashed with SHA-256 inside `internal/password` so 100 characters never errors | none |

## 3. Decisions on top of §3.2–3.9

### 3.1 Sign-up and sign-in

- **Validation order and messages** (`details`, in field order name, email, password): `name` empty after trim → `REQUIRED`, over 60 characters → `TOO_LONG`; `email` not matching `^[^@\s]+@[^@\s]+\.[^@\s]+$` or shorter than 3 → `INVALID_FORMAT`, over 100 → `TOO_LONG`; `password` under 8 characters → `TOO_SHORT`, over 100 → `TOO_LONG`. Lengths are counted in characters (runes) after trimming `name` and `email`; the password is **not** trimmed. Every wrong field is listed in one 422. The first 422 field-by-field check runs before any database read.
- **Order of work**: rate limit → decode (400) → validate (422) → hash (outside the lock) → transaction (§2.3 of the ERD delta) → cookie. A hash is never computed for an invalid body.
- **Sign-in timing**: when the email is unknown, or the account has no hash, `password.Check` still runs against a dummy hash made once at process start with `password.Hash`, so the 401 takes the same time. The single message is `"That email and password do not match."` in all three cases.
- **Cookie**: `runsheet_session`, value = base64url (no padding) of 32 bytes from `crypto/rand`; `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=1209600`, `Secure` when `APP_ENV=production` (merged §2.2). Sign-out sets the same cookie with `Max-Age=0`. `Cache-Control: no-store` on all four auth endpoints and on every response that carries an `Account`.
- **Sign-in on an already signed-in browser** simply creates another session and replaces the cookie; the earlier session row expires on its own (purged by Q5).
- **Response body** of sign-up and sign-in is exactly `{id, name, email, role}` — a struct with those four fields and no hash field.
- **Rate limits** use the limiter's existing per-address key (`limits.SignUp`, `limits.SignIn`); 429 carries `Retry-After`. The sign-out and session endpoints are not limited.

### 3.2 `RequireRole` and the principal

```go
// internal/auth
func RequireRole(roles ...string) func(http.Handler) http.Handler
func From(ctx context.Context) (Principal, bool)   // Principal{ID, Name, Email, Role}
```

- Reads the cookie, hashes it, runs ERD Q3. No cookie, unknown or expired token → `apikit.Fail` with `UNAUTHENTICATED` (401). A valid session whose role is not in `roles` → `PERMISSION_DENIED` (403), generic message, no data. With no `roles` argument any valid session passes (used by the session lookup and accounts endpoints).
- The principal is placed in the request context; **handlers read the scope from it**, never from a header, query or body. Later stories use `auth.From(ctx).ID` for `WHERE driver_id = $1`.
- Mount: one line per route group in `routes()`, e.g. `mux.Handle("PUT /v1/accounts/{id}", auth.RequireRole("manager")(h))`. In the same commit `main.go` passes `auth.RequireRole("manager")` to `demo.Mount` in place of the data story's `requireManager` stand-in, and nothing else in that call changes.
- A database failure in Q3 is `INTERNAL` (500), not 401: a person is never signed out by an outage.

### 3.3 Accounts transport

`internal/collections` (the generic list/get/write transport) is **created by this story** (merged data delta §1) and holds only what any collection needs: the query parser for `page`, `limit`, `q`, `search`, repeatable filter values, `sort` (whitelist, `id` tiebreaker), `UNKNOWN_PARAMETER` → 400, `422` naming the bad parameter, and the `{items,total,page,limit}` envelope with the limit clamp (merged §2.4). Accounts register through a small interface (`List`, `Get`, `Update`, `Delete` taking the parsed query and the `Principal`); `internal/auth` owns the SQL (it is the only package that writes `accounts`). Orders and settings add their own implementations later; this story does not stub them.

| Rule | Detail |
|---|---|
| Driver on the list | The scope is `id = $principal` whatever `q`, `role`, `search` or `page` say; `total` is 1; a filter that excludes the driver (`role=manager`) answers `items: []`, `total: 0` |
| Driver on `GET /{id}` | own id → 200; any other id, including a non-uuid → 404 (never 403, so existence is not revealed) |
| Driver on `PUT` / `DELETE` | 403 before the body is read; the role is unchanged (SC-35) |
| `PUT` body keys | `name`, `email`, `role` writable; `id`, `updated_at` accepted and ignored; anything else (`password`, `source`, `password_hash`, `position`) → 422 `UNKNOWN_FIELD` naming the key (documented collection-write exception, merged §2.5) |
| `PUT` of an absent id | 404 even when the body is invalid (existence first, so the message is not misleading); a uuid-invalid id is 404 |
| `PUT` with no changes | 200 with the current record; `updated_at` does not move if no value changed (the application skips the `UPDATE` when every field equals the stored one) |
| `email` on `PUT` | trimmed and lower-cased like sign-up; held by another account → 422 `ALREADY_USED`; held by the **same** account (own address, any case) is not a duplicate |
| `role` on `PUT` | `manager` or `driver`, else 422 `INVALID_VALUE` |
| Search | `q` is trimmed; blank means no search; `ben` matches `Bénédicte` and `BEN@…` (SC-38) |

**409 messages** (the SRS fixes the first; the other two are decided here and shown by the page word for word):

| `details[0].code` | `message` |
|---|---|
| `SELF_DELETE` | `You cannot delete your own account.` |
| `LAST_MANAGER` | `At least one manager must be able to sign in.` |
| `HAS_ORDERS` | `This account has orders, so it cannot be deleted. Reassign its orders first.` |

The `/team` dialogs already display `Error.message` from the data layer (data delta §3.5, rule 2), so no frontend change is needed for them.

### 3.4 Errors used by this story

All from the project catalog; no new code and no new detail code. Per endpoint: sign-up `400, 409 (EMAIL_TAKEN), 422, 429`; sign-in `400, 401, 422, 429`; sign-out none; session `401`; accounts list `400, 401, 422`; account get `401, 404`; account put `400, 401, 403, 404, 409 (LAST_MANAGER), 422`; account delete `401, 403, 404, 409 (SELF_DELETE, LAST_MANAGER, HAS_ORDERS)`; `POST /v1/accounts` `405`. A failed query is `INTERNAL` (500); `UNAVAILABLE` (503) only when the connection is refused.

## 4. Frontend swap (what changes where the mock was)

The mock module `src/lib/mock/account-sign-up-sign-in-and-manager-driver-roles.ts` is **read as evidence and is deleted**. Its shapes are sound and are kept, so the pages change by one import line each:

- `requestSignIn(email, password): Promise<{account} | {error: "mismatch"}>` and `requestSignUp(name, email, password): Promise<{account} | {error: "taken"}>` move to `src/lib/account-sign-up-sign-in-and-manager-driver-roles.ts` (the story-slug client of the repository layout) with **the same names, parameters and result types**; `account` is the server's Session (`{id,name,email,role}`, assignable to `Account` in `lib/orders.ts`).
  - `POST /v1/auth/sign-in`: 200 → `{account}`; 401 → `{error:"mismatch"}`; anything else (422, 429, 5xx, no network) **throws**, and the page already turns a throw into "Something went wrong. Try again." (SC-18 text, open question 1 default).
  - `POST /v1/auth/sign-up`: 201 → `{account}`; 409 with `details[0].code = "EMAIL_TAKEN"` → `{error:"taken"}`; everything else throws. A 422 cannot occur from the form (it validates first), so it is shown as the generic failure.
  - Both use `credentials: "include"` and the data layer's base and error type (`ApiError`, merged data delta §3.1/§3.5); if `request` is not exported from `src/data/index.ts`, exporting it is an additive one-line change permitted here. No second `fetch` wrapper and no second base URL.
- **`src/lib/session.ts` keeps its five exports and their meanings.** It changes underneath:
  - `Session` gains `id: string` (additive; every reader of `email`, `name`, `role` is untouched). `role` stays `string`.
  - Outside demo mode (`!demoMode()`), the source of truth is the server. On module load the store calls `GET /v1/auth/session` once, through `track()` from `first-data.ts`, so `<main>` stays hidden up to `FIRST_DATA_MAX_MS` and no page is drawn first. 200 → session; 401 → `null`; any other failure → `null` (a signed-out screen, not an error page).
  - **No flash of the access notice**: a new export `useSessionReady(): boolean` is false until that first lookup has ended. `RequireRole` renders nothing while it is false and decides afterwards; this is the only edit to `RequireRole.tsx`. `useSession()` still returns `Session | null` unchanged.
  - New export `startSession(session: Session): void` stores the session answered by sign-in / sign-up in memory. `SignIn.tsx` and `SignUp.tsx` call it in place of `signIn(email, name, role)` after a server success.
  - `signIn(email, name?, role?)` keeps today's behaviour (local, no network) and is used **only** by demo mode (the two sample buttons), the Studio frame and the existing tests. Demo mode keeps reading the `agentteam:session` localStorage key as before; the running site never reads or writes it.
  - `signOut()` stays synchronous: it clears the in-memory session at once, then sends `POST /v1/auth/sign-out` with `keepalive: true` and ignores the result (the server answers 204 always; if the request is lost the cookie expires in 14 days, which is the accepted cost of a synchronous API). Callers continue to `signOut(); navigate("/")`.
  - The store repeats the lookup when the tab becomes visible again (`visibilitychange`), so a role changed on another device (SC-24) or an expired session (SC-23) is picked up without a reload; a 401 there makes the person signed out and `RequireRole` shows the access notice.
- **`SignIn.tsx` must not call `useAccounts()` when the site is running.** It does today (to find the two sample members), and `GET /v1/accounts` answers 401 to a signed-out visitor, so the page would carry a failing request and an error state. Move the sample block into a child component rendered only when `demo` is true; that child alone calls `useAccounts()`. Behaviour in demo mode is unchanged (SC-18) and on the running site the buttons and their request are absent (SC-17).
- `Team.tsx`, `AccessNotice.tsx`, `BoardShell.tsx`, `DashboardLayout.tsx`, `MyOrders.tsx` are unchanged; `/team` reads and writes through `useCollection("accounts")` / `saveRecord("accounts", …)` / `deleteRecord`, which already target `GET/PUT/DELETE /v1/accounts` (data delta §3.4). `content.json` is unchanged.
- Deleting the mock also removes its only consumers' import; `SAMPLE_PASSWORD` disappears with it (the sample buttons never used it).

## 5. Contract evolution

Additive only: a frontend client file, `Session.id`, `useSessionReady`, `startSession`, and the three 409 message texts. No endpoint, status code, shape or error code of the merged contract changes. Later stories rely on `auth.RequireRole` and `auth.From(ctx)` as specified in §3.2.

## 6. Success criteria → contract

| Criteria | Where |
|---|---|
| SC-1…3, 10, 11 (form text, messages) | Frontend only; field rules mirror §3.1 |
| SC-4, 5, 6, 9 | §3.1; ERD delta §2.3 (role decided under the lock, duplicate via unique index); SC-5 needs a database with no signable manager |
| SC-7, 19 | §3.1 response body; ERD delta §2.2 note on `password_hash` |
| SC-8 | §3.1 validation, 422 naming the field; boundary 60/100/100 accepted |
| SC-12…16 | merged §3.3, §3.1 dummy hash; frontend landing by role |
| SC-17, 18 | §4, `SignIn.tsx` sample child component |
| SC-20…24 | merged §3.5, §3.2 Q3, §4 `visibilitychange` |
| SC-25, 26 | §4 `useSessionReady` + `RequireRole` (page never drawn first) |
| SC-27…30, 34, 35 | §3.2, §3.3 |
| SC-31…33, 38, 39 | merged §3.6; ERD delta Q7 |
| SC-36, 37, 40, 41 | §3.3 409 messages; ERD delta §2.3 |
