# Runsheet — Architecture overview

Shape: **fullstack** (frontend + Go backend + PostgreSQL). Seven plan items; the ERD and service design run as their own phases, so this file fixes only the foundation. Tables and endpoint contracts live in `erd.md` and `services.md`, written per story.

## 1. Stack

| Part | Choice | Notes |
|---|---|---|
| Frontend | Vite + React 19 + TypeScript + Tailwind 4, ESLint | The approved design in `code/frontend/`, built to nginx on :3000. Never Next.js. |
| Backend | Go (module `github.com/ThanhNV121097/project-19560779/backend`), `net/http` 1.22 `ServeMux` | One `main` package: `cmd/api`. Image builds `./cmd/api`. |
| Database | PostgreSQL 16 via `jackc/pgx/v5` + `pgxpool` | Hand-written parameterised SQL. |
| Run | `docker compose --profile local up --wait` | Compose, Dockerfiles and `.github/` are committed and read-only to stories. |

## 2. Layout

```
docs/{module}/SRS.md, stories/, test-cases/    modules: auth, board, data, orders, reports, site
docs/architecture/{overview,erd,services}.md
design/                                         moodboard, design-system, pages.json
code/backend/
  cmd/api/main.go            boot: DATABASE_URL -> pool -> migrate -> listen $PORT|$APP_PORT|8080
  internal/apikit            scaffold: envelope, Fail, Decode, Health, RequestID, PathGuard
  internal/bizclock          scaffold: business-zone Now/Today/Day/At
  internal/password          scaffold: bcrypt Hash/Check (cost 12)
  internal/ratelimit         scaffold: per-route limiter for unauthenticated writes
  internal/upload            scaffold, unused: no collection has a picture (data SRS)
  internal/dbx               pool, wait-for-database, Migrate (this PR)
  migrations/                <timestamp>_<name>.up.sql / .down.sql, embedded by migrations/embed.go
code/frontend/src/          pages/, components/, lib/, data/ (see section 6)
```

Stories add packages beside these, one per concern: `internal/auth` (sessions, middleware), `internal/collections` (generic list/get/write), `internal/orders`, `internal/board`, `internal/reports`, `internal/demo`. A handler lives in its package and is mounted by **one line** in `routes()` in `cmd/api/main.go`.

## 3. Key decisions

| Decision | Chosen | Rejected, and why |
|---|---|---|
| Sessions | Server-side `sessions` table, random token stored hashed, HTTP-only `SameSite=Lax` cookie, 14 days, role read from `accounts` on every request | JWT: AUTH-003.4 needs a role change to apply on the next request and sign-out to kill the cookie; both mean a lookup anyway. |
| SQL | pgx + handwritten SQL | GORM/sqlc: the generic list endpoint builds filters dynamically (field names from `schema.json`, whitelisted, values always `$n`); an ORM adds a layer over exactly that. |
| Migrations | Own ~120-line runner in `internal/dbx`: embedded files, `schema_migrations`, advisory lock, one transaction per file | golang-migrate: a dependency for something already written and tested here. |
| Router | Stdlib `ServeMux` with method patterns | chi: nothing needed that 1.22 patterns lack. |
| Late flag | Computed on read from the one `settings` row and `bizclock.Now()` at minute precision; `delivered_late` is **stored at delivery** | Storing `late` for open orders: the rule changes on the next read (BOARD-001.9) and no job runs. Recomputing delivered-late: old deliveries must not be rewritten (BOARD-001.6). |
| Day and week keys | Order `date` for charts, gauge, weekly report; recorded delivery moment (`timestamptz`) cut in the business zone for "delivered today" | One key for everything: BOARD-002.7 defines two on purpose. |
| Counts | Always `GROUP BY` in SQL (board, report) | Counting in Go over a page: REP-001.4 requires 150 orders to count as 150. |
| Roles | `manager` / `driver` enforced in the API by middleware, then again in the SQL (`WHERE driver_id = session account`) | Filtering in the browser: AUTH-004 says a driver never receives another's order. |
| Order code | Allocated inside the insert transaction under a transaction-scoped advisory lock: `#` + (highest number + 1), starting `#1001` | Preview code reserved at dialog open: ORD-003.3 says never reserved. |
| Accent-insensitive search | `unaccent` extension (baseline migration `20260101000000_extensions`) with `ILIKE` | Normalising text in Go: cannot page or count in the database. |
| CSV | Quoted, UTF-8 BOM, `=`/`+`/`-`/`@` prefixed with `'` | Plain `encoding/csv` output: ORD-002.4. |

No decision above was left as a default: each had a named alternative the SRS rules out.

## 4. Conventions

- **API**: routes start at `/v1/...` — the edge strips `/api` (`deploy.yml`, Caddy `handle_path /api/*`), so the contract and handlers never carry `/api`. The frontend base is `VITE_API_URL`, else `/api`.
- **Errors**: every failure goes through `apikit.Fail(w, r, err)`; every JSON body is read with `apikit.Decode` (unknown field = 400 `UNKNOWN_FIELD`). A field over its maximum or not in the schema is 422 `VALIDATION_FAILED` naming the field (DATA-001/003). Never hand-write a status or envelope.
- **Handler** = `RequestID(PathGuard(mux))`. `GET /healthz` is `apikit.Health(pool.Ping)`: 200 `{"status":"ok"}` only after migrations ran.
- **Time**: the server is UTC, the business is `BUSINESS_TIMEZONE` (default `Asia/Ho_Chi_Minh`). Use `bizclock.Now/Today/Day/At`; never `time.Now()` or SQL `now()`/`current_date` for a business day. Moments leave the API as RFC 3339 with offset. Tests pin the clock with `BUSINESS_NOW`.
- **Passwords**: `password.Hash` / `password.Check` only; never in a response or a log.
- **Rate limits**: `internal/limits` holds `SignUp` (10/hour) and `SignIn` (20/hour, its own allowance); wrap the two public writes with them. No route behind a session is limited — orders are manager-only, so there is no public order write.
- **Migrations**: new file per change, `YYYYMMDDHHMMSS_<snake_name>.up.sql` + `.down.sql`; never edit an applied file. A file with `CREATE INDEX CONCURRENTLY` holds that one statement alone (runs outside a transaction).
- **Naming**: Go packages lower-case singular; SQL `snake_case` plural tables; JSON keys as `src/data/schema.json` names them (`driverId`, `dueBy`, `updated_at`) — the API adapts the columns, not the frontend.
- **SQL**: parameters only (`$1`); identifiers from a whitelist built from the schema, never from the request. golangci (`.golangci.yml`) rejects `Sprintf` SQL.
- **Tests**: Go tests that need Postgres read `TEST_DATABASE_URL` and skip without it (CI supplies one); migrate the empty database themselves.

## 5. Environment variables

| Key | Service | Purpose |
|---|---|---|
| `DATABASE_URL` | backend | Postgres DSN; required, injected by compose / the runtime. Never assembled from parts. |
| `PORT`, `APP_PORT` | backend | Listen port; `PORT`, else `APP_PORT`, else 8080. |
| `BUSINESS_TIMEZONE` | backend | Zone of the business; default `Asia/Ho_Chi_Minh`. |
| `APP_ENV`, `BUSINESS_NOW`, `BUSINESS_CLOCK`, `RATELIMIT_TEST_WINDOW` | backend | Test controls; `APP_ENV=production` disables the clock ones. |
| `UPLOAD_DIR`, `STORAGE_URL` | backend | Set by compose for `internal/upload`; unused until a story takes pictures. |
| `VITE_API_URL` | frontend | API base the browser uses; default `/api`. |
| `POSTGRES_USER/PASSWORD/DB`, `BACKEND_PORT`, `FRONTEND_PORT` | compose | Local only; see root `.env.example`. |

Each service has a tracked `.env.example`. No secret is needed by this product: sign-in is its own email and password, and every third-party feature is AFTER LAUNCH.

## 6. Frontend contract for stories

- Mount a screen as `src/pages/{Page}.tsx` plus one additive `<Route>` line in `src/App.tsx`; components in `src/components/`. Do not edit `theme.css`, `index.css`, `package.json`, `eslint.config.js`, `package-lock.json`.
- The design already contains screens and mock logic (`src/lib/board.ts`, `orders.ts`, `session.ts`, `demo.ts`, `src/data/*.json`). The **data story** replaces the JSON with the API behind the unchanged exports of `src/data/index.ts` and deletes every file there except `schema.json`; later stories replace the client-side rules in `lib/*` with server answers. The browser never decides late, status or role.
- Styling is Tailwind utilities naming theme tokens (`bg-surface`, `text-ink`, `font-display`, …). No raw colours, no arbitrary-value classes. ESLint (`max-lines` 300, `complexity` 20, no `any`) fails CI.
- `theme.css` was read, not written. The design system names no token the file lacks that this scaffold could find; a story blocked on one asks TL to add it.

## 7. Story order and cross-story contracts

Order: **data → auth → orders → board → driver view → reports** (plan items 2–7).

| Contract | Owner | Used by |
|---|---|---|
| `GET/POST/PUT/DELETE /v1/{accounts,orders,settings}`, paged `{items,total,page,limit}`, `limit` ≤ 100 | data | every screen |
| Session lookup returns `id, name, email, role`; middleware `RequireRole(manager\|driver)` | auth | all protected routes |
| Order write rules: server-only `status`, `late`, delivery fields; `driverId` must be a driver account; delivered order cannot be reassigned or deleted | orders | board, driver view |
| Late rule and `deliveredOn` filter (BOARD-001, BOARD-002.7) | board | orders list, driver view, reports |
| Demo data flagged `source='demo'`, loaded once at first start, never re-loaded after a clear | data | board, report |

The first sign-up with no manager able to sign in becomes manager (AUTH-001.4); made-up demo members have no password hash and can never sign in.

## 8. How to run

```
cp .env.example .env                          # optional; every key has a default
docker compose --profile local up --build --wait
# backend  http://localhost:8080/healthz      frontend  http://localhost:3000
```

Without Docker: `cd code/backend && DATABASE_URL=… go run ./cmd/api` and `cd code/frontend && npm ci && npm run dev`. Checks CI runs: backend `go build`, `go vet`, `golangci-lint`, `go test -race ./...` (with Postgres); frontend `npm ci`, `npm run lint`, `npm run build`, `npm test`; a token job over any `.css` a story adds.

## 9. Risks and unknowns

- **Compose frontend has no `/api` proxy.** `frontend` nginx only serves static files and compose still carries stale `NEXT_PUBLIC_*` variables, so at `localhost:3000` the browser's `/api` calls do not reach the backend; the deployed edge (`deploy.yml`) does the stripping and routing. Local checks of the whole app go through `run_project`. Fixing it means editing committed files (`nginx.conf`, compose) — raised, not done here.
- Open owner questions (SRS): demo-data panel location, the sign-in network-error wording. Neither blocks the scaffold.
- The Go builder image tracks `golang:1.26-alpine`; `go.mod` says `go 1.26.0`.
- Orders per day are a few dozen, eight people: no caching, queue or second service is justified; adding one later is a story, not a refactor.
