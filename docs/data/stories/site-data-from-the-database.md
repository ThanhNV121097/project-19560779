# Story — Site data from the database

Module: `data` · SRS: `docs/data/SRS.md` (DATA-001 to DATA-006) · Plan item 2

## User story

As the **manager**, I want my orders, team and late rule stored in the database, with a full example team and board to try and a way to wipe them, so that what I type survives a reload and every screen shows the same records.

## Boundary decided for this slice

The plan item says the endpoints of `accounts`, `orders` and `settings` belong to other stories. This story therefore builds the **storage, the demo data, the demo admin endpoints and the frontend data layer**, and no collection route.

| Collection routes (list, get, POST, PUT, DELETE) | Built by |
|---|---|
| accounts | story 3 "Account sign-up, sign-in and manager/driver roles" |
| orders | stories 4, 5, 6 |
| settings | story 5 "Today board with late orders flag and late rule" |

Until those merge, the data layer's calls to them answer 404. That is not a defect of this story, and no test case is written for those routes here. The paging, filter, search, sort, 422 and 401 rules of DATA-002 to DATA-004 are contracts those stories prove; this story only guarantees the tables and the client send and read them as specified.

## In scope

- Migration creating `accounts`, `orders`, `settings`: `id` text primary key, one column per `schema.json` field, `source` (`owner`/`demo`), `position` integer, `updated_at timestamptz NOT NULL DEFAULT now()`, index on `(updated_at DESC, id)`, `CHECK (char_length(col) <= max)` for every text field with a `max`, `orders.driverId` a foreign key to `accounts`, `orders.code` unique. No password column in the `schema.json` fields; `auth` adds its own.
- The single `settings` record `rules` (graceMinutes 10, dayCutoff "18:00", orderIntake "Typed in by the manager") exists from first start. It is master data: never cleared.
- `internal/demo` Go package: at first boot (recorded in a `seed_runs` row) writes the demo team (1 manager, 7 drivers, no password, cannot sign in) and demo orders, every row `source='demo'`, every order's driver an existing account or empty. Never a seed migration, never a data file named after these collections.
- Demo orders dated relative to the day of loading: delivered on time, delivered late, assigned on time, assigned past limit, with and without a time, waiting with no driver, an undelivered order from an earlier day, spread over the current and previous week. Codes unique.
- `GET /v1/admin/demo` (counts), `POST /v1/admin/demo/load` (idempotent), `POST /v1/admin/demo/clear` (body must hold `CLEAR`); manager only.
- Frontend `src/data/index.ts` rewritten on the API (same exports), `track()` on every request, every file in `src/data/` except `schema.json` deleted.

## Out of scope

- Sign-up, sign-in, sessions, password hashing — story 3. The admin endpoints answer 401/403 through the session and role middleware that story provides; until it merges they answer 401 to everyone.
- All collection endpoints (see table above), order status/assignment/delivery/late rules — stories 4–6.
- Pictures and the upload endpoint: no collection has a picture field; `uploadPicture` is not wired.
- A screen for demo data: the design draws none; endpoints only (SRS open question, default accepted).
- Any component or page change: screens keep their approved look.
- A demo manager or driver with a known password.

## UI scope

No new screen. Existing lists (`/orders`, `/team`, `/today`, `/my-orders`, `/report`) keep their look and show the data layer's loading and error states (`DataTable` loading line, management `Notice`). Content stays hidden for at most 1.5 s on first load.

## Acceptance criteria

Storage and schema
- SC-1 [DATA-001 AC-1]: On a new installation the `settings` table holds exactly one record `rules` with grace 10, cut-off "18:00" and intake "Typed in by the manager".
- SC-2 [DATA-001 AC-2]: The database rejects an `orders.customer` of 61 characters, and accepts `orders.notes` of exactly 200 characters.
- SC-3 [DATA-001 AC-2]: Every text column with a `max` (accounts name 60, email 100, role 10; orders code 12, customer 60, address 120, dueBy 5, status 10, late 8, date 10, items 80, notes 200; settings dayCutoff 5, orderIntake 80) carries a length check.
- SC-4 [DATA-001 AC-3]: Columns map back to the field names of `schema.json` (`driverId`, `dueBy`, `updated_at`, …); `orders.driverId` rejects an id that is not an account.
- SC-5 [DATA-001 AC-5]: `late` is never written from a client value: no data-layer call in this story sends it, and the stored column is documented as server-owned for story 5.
- SC-6 [DATA-001 AC-1]: Each table has `position` and an `(updated_at DESC, id)` index; a record added later takes the largest position plus one.
- SC-7 [DATA-001 AC-1]: Migrations apply on an empty database and on a restart without error; `/healthz` answers 200 only after they ran.
- SC-8 [DATA-005 AC-1]: No migration or data file inserts accounts, orders; settings `rules` is created at start, not seeded from JSON.

Demo data and clear
- SC-9 [DATA-005 AC-1]: After first start there are 8 demo accounts (1 manager, 7 drivers named as in the design) with no password and not able to sign in, and demo orders; each order's driver is an existing account or empty.
- SC-10 [DATA-005 AC-2]: Demo orders cover late, delivered on time, delivered late, assigned, waiting with no driver, with and without a time, and an undelivered order from an earlier day.
- SC-11 [DATA-005 AC-2]: Demo orders span the current and previous week relative to the loading day; order codes are unique.
- SC-12 [DATA-005 AC-3]: A manager `POST /v1/admin/demo/clear` with `CLEAR` removes all orders and made-up members and keeps `rules` and every account that can sign in.
- SC-13 [DATA-005 AC-4]: A body of `clear` or empty answers 422 and deletes nothing.
- SC-14 [DATA-005 AC-5]: After a clear and a backend restart there is still no demo data.
- SC-15 [DATA-005 AC-6]: After a clear, `load` called twice leaves the demo data present once.
- SC-16 [DATA-005 AC-7]: A driver session calling clear, load or counts gets 403.
- SC-17 [DATA-005 AC-8]: No session on any of the three gets 401.
- SC-18 [DATA-005 AC-9]: `GET /v1/admin/demo` counts equal the number of `source='demo'` rows per collection.
- SC-19 [DATA-005 AC-1]: A demo row marked `source='demo'` is the only kind clear removes; a record made by a person (`source='owner'`) survives.

Frontend data layer
- SC-20 [DATA-006 AC-1]: `src/data/` holds only `schema.json` and `index.ts`; no screen imports sample JSON.
- SC-21 [DATA-006 AC-1]: `src/data/index.ts` keeps every export (`useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `schema`, types) with the same return shapes; base is `VITE_API_URL`, else `/api`; the lint and build pass with no screen change.
- SC-22 [DATA-006 AC-6]: `useCollection` fetches page 1 on mount; `loadMore` appends the next page to the first.
- SC-23 [DATA-002 AC-10]: `useCollection` sends filters (repeat, `_from`, `_to`), `q`, `search` and `sort` as parameters, and never filters the loaded page in the browser.
- SC-24 [DATA-006 AC-4]: When the API is unreachable a list reports an error, not an endless loading state.
- SC-25 [DATA-006 AC-3]: `saveRecord` and `deleteRecord` send the session cookie (`credentials: "include"`) and throw an Error whose message is the server's text (for example "customer too long") on any non-2xx answer.
- SC-26 [DATA-006 AC-2]: After a successful write every `useCollection` and `useRecord` on that collection refetches, so a record saved on `/orders` shows on `/today` without reload (proven end to end once story 4 lands).
- SC-27 [DATA-006 AC-5]: Every hook request goes through `track()`; on first load the content stays hidden at most 1.5 s and does not shift when records land.
- SC-28 [DATA-006 AC-1]: `useRecord` fetches one record by id and reports not-found for a 404.

## Dependencies

- Scaffold: `internal/dbx` migrations, `apikit`, `bizclock`, merged.
- Story 3 (`auth`) provides the session and `RequireRole` that SC-16/SC-17 and writes rely on; the demo admin routes are mounted with one line in `routes()` and guard through that middleware. Depends on "Account sign-up, sign-in and manager/driver roles" for SC-12 to SC-17 to be verifiable end to end.
- Stories 3 to 6 build the collection routes this layer calls.
- No external account or key.
