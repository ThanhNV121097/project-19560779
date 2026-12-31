# Test cases — Site data from the database

Module: `data` · Function: Site data from the database · Story: `docs/data/stories/site-data-from-the-database.md` (SC-1 to SC-28) · SRS: `docs/data/SRS.md` (DATA-001 to DATA-006)

## Risk and approach

Risk: high. The module holds every record the owner's team and customers write, and a wrong schema, a missing length check or a demo row without an owner would reach real data. Cases are written per criterion, with negative and permission cases for the admin demo endpoints and the frontend's error paths.

Instruments: `fetch_url` for HTTP responses; `render_url` for what a page shows; `measure_styles` for computed styles; `interact_page` for anything somebody does on a page (typing, clicking, the requests it sends). `manual` is used only where no listed instrument reads the fact (database catalog, row counts, repository tree, source text). Each `manual` case gives its reason on a `Why:` line.

Dependencies on other stories (stated in each Given where they apply):

- The manager and driver sessions come from story 3 (`auth`). Until story 3 merges, the admin endpoints answer 401 to everyone.
- The collection routes (list, get, add, change, delete) belong to stories 3 to 6. This story's cases never call them except where a page reads them, and then the Then states what is observable before those routes exist (a request sent, a 404 answered).
- The clear endpoint's body is the typed word `CLEAR`, as the SRS states. The field name of any JSON body is not defined by this story; cases use the bare word.

## Coverage summary

Cases: 36. Automated (`fetch_url`, `render_url`, `measure_styles`, `interact_page`): 24. Manual: 12, each with a `Why:` line naming the instrument it would need (SQL catalog or row read, repository read, layout-shift record). Cases that depend on a page merged by another story say so in their Given.

## Cases

**Scenario**: Settings record `rules` exists from first start with the design's values
**Given**: A new installation whose database has just been migrated and whose backend has started once
**When**: The `settings` table is read for every row
**Then**: Exactly one row exists, with `id` = `rules`, `graceMinutes` = 10, `dayCutoff` = "18:00", `orderIntake` = "Typed in by the manager"
Traces: SC-1 (DATA-001 AC-1)
Check: manual
Why: needs a direct read of the `settings` table; no HTTP route in this story returns settings (story 5 builds `GET /v1/settings/<id>`).

**Scenario**: Database rejects an order customer of 61 characters and accepts notes of exactly 200
**Given**: The migrated database with `orders` present
**When**: An `INSERT` into `orders` is run with `customer` of 61 characters, then a second `INSERT` with `notes` of exactly 200 characters and all other required fields valid
**Then**: The first insert fails with a check-constraint violation naming `customer`; the second succeeds
Traces: SC-2 (DATA-001 AC-2)
Check: manual
Why: needs a direct SQL session against the migrated database; no HTTP route in this story writes orders.

**Scenario**: Every text column with a maximum carries a length check
**Given**: The migrated database
**When**: The table constraints are read for `accounts`, `orders` and `settings`
**Then**: Each of these columns has a `char_length(...) <= max` check with the value stated: accounts `name` 60, `email` 100, `role` 10; orders `code` 12, `customer` 60, `address` 120, `dueBy` 5, `status` 10, `late` 8, `date` 10, `items` 80, `notes` 200; settings `dayCutoff` 5, `orderIntake` 80; `orders.code` has a unique index
Traces: SC-3 (DATA-001 AC-2)
Check: manual
Why: needs a read of the database catalog (`pg_constraint`, `pg_indexes`); no listed instrument reads it.

**Scenario**: Columns carry the schema's field names and `orders.driverId` rejects a non-account
**Given**: The migrated database and at least one account row
**When**: The column list of each table is read, then an `orders` row is inserted with `driverId` set to an id that is not an account
**Then**: The columns are named `id, source, position, updated_at` plus the `schema.json` field names (`driverId`, `dueBy`, `updated_at` among them); the insert with the unknown `driverId` fails with a foreign-key violation
Traces: SC-4 (DATA-001 AC-3)
Check: manual
Why: needs a SQL read of the catalog and one insert; no HTTP route in this story exposes columns.

**Scenario**: `late` is never written from a client value
**Given**: The data layer source in `code/frontend/src/data/index.ts` and the story's data-layer calls
**When**: The source is read for every request body the data layer builds
**Then**: No body contains a `late` key, and the `orders.late` column is documented in the migration as server-owned
Traces: SC-5 (DATA-001 AC-5)
Check: manual
Why: needs a read of the source text; no listed instrument reads source files.

**Scenario**: Each table has `position` and the `(updated_at DESC, id)` index, and a new record takes the largest position plus one
**Given**: The migrated database holding the demo rows loaded at first start
**When**: The indexes of each table are read, and one new row is inserted into `orders` with no `position` given
**Then**: Each table has an index on `(updated_at DESC, id)`; the new row's `position` equals the largest existing `position` in `orders` plus one
Traces: SC-6 (DATA-001 AC-1)
Check: manual
Why: needs a SQL read of the indexes and one insert; no HTTP route in this story inserts orders.

**Scenario**: Migrations apply on a restart without error and `/healthz` answers 200 only after they ran
**Given**: A database that already holds the migrated tables, and the backend stopped
**When**: The backend is started again and `GET /healthz` is requested once it is up
**Then**: The backend starts with no migration error in its log, and `GET /healthz` answers 200
Traces: SC-7 (DATA-001 AC-1)
Check: fetch_url — the healthz path answers status 200 after the restart.

**Scenario**: No migration or data file inserts accounts or orders
**Given**: The repository at the story's branch head
**When**: The migrations under `code/backend` and every file under `code/frontend/src/data/` are read
**Then**: No `INSERT` into `accounts` or `orders` appears in any migration, and no data file is named after `accounts`, `orders` or `settings`; the `settings` row is created by code at start
Traces: SC-8 (DATA-005 AC-1)
Check: manual
Why: needs a read of repository files; no listed instrument reads them.

**Scenario**: First start loads the demo team and demo orders, and the counts show them
**Given**: A new installation whose first start has finished, and a manager session (story 3)
**When**: `GET /v1/admin/demo` is requested with the manager session
**Then**: The answer is 200 and its body reports 8 demo accounts and at least one demo order
Traces: SC-9 (DATA-005 AC-1)
Check: fetch_url — the response body holds the demo counts with accounts 8 and orders greater than 0.

**Scenario**: The demo team names are the eight the design shows
**Given**: A new installation after first start, a manager session (story 3), and story 3's team page `/team` merged
**When**: `/team` is opened in the browser and the rendered names are read
**Then**: The page lists exactly these eight names: Mira Okafor, Sam Whitfield, Priya Nair, Jonah Reyes, Aisha Bello, Leo Marchetti, Nadia Kowalski, Ben Achterberg; one of them is a manager and seven are drivers; none can sign in
Traces: SC-9 (DATA-005 AC-1)
Check: render_url — visible names on `/team`.

**Scenario**: Demo orders cover late, delivered on time, delivered late, assigned, waiting, with and without a time, and an undelivered earlier order
**Given**: The business's clock reads 2026-12-31T10:00:00+07:00; demo data loaded at first start; stories 4 to 6 merged so that `/today` shows orders
**When**: `/today` is opened as a manager
**Then**: The board shows at least one order in each state: late, delivered on time, delivered late, assigned, waiting with no driver; orders with a time and orders without a time are both present; one undelivered order dated before 2026-12-31 is present
Traces: SC-10 (DATA-005 AC-2)
Check: render_url — visible order rows on `/today`. Stories 4 to 6 must be merged for the board to show orders; until then this case is UNVERIFIED.

**Scenario**: Demo orders span the current and previous week relative to the loading day
**Given**: The business's clock reads 2026-12-31T10:00:00+07:00 when demo data is loaded; `/report` merged (story 7)
**When**: `/report` is opened as a manager and the weekly totals are read
**Then**: Orders dated in the current week and in the previous week are both counted; every order date lies on or before 2026-12-31
Traces: SC-11 (DATA-005 AC-2)
Check: render_url — the weekly totals on `/report` show non-zero figures in both weeks.

**Scenario**: Clear with the typed word `CLEAR` removes demo orders and made-up members
**Given**: Demo data loaded (counts non-zero) and a manager session (story 3)
**When**: `POST /v1/admin/demo/clear` is sent with the body `CLEAR`, then `GET /v1/admin/demo` is requested with the manager session
**Then**: The clear answers 200; the counts answer 0 demo orders and 0 demo accounts
Traces: SC-12 (DATA-005 AC-3)
Check: fetch_url — the clear response is 200 and the counts response shows zero.

**Scenario**: Clear keeps the late rule and every account that can sign in
**Given**: Demo data loaded, a manager account created by sign-up (story 3) and the settings row `rules`
**When**: `POST /v1/admin/demo/clear` is sent with `CLEAR`
**Then**: The `settings` row `rules` still exists with the same values; the manager account row (`source` = `owner`) still exists
Traces: SC-12 (DATA-005 AC-3)
Check: manual
Why: needs a database read of the `settings` and `accounts` rows; the HTTP answers do not return them.

**Scenario**: A clear body other than `CLEAR` answers 422 and deletes nothing
**Given**: Demo data loaded; the counts recorded before the request
**When**: `POST /v1/admin/demo/clear` is sent with the body `clear`, then again with an empty body, and the counts are requested after each
**Then**: Each request answers 422; the counts after both requests equal the counts before them
Traces: SC-13 (DATA-005 AC-4)
Check: fetch_url — 422 on both requests and unchanged counts.

**Scenario**: After a clear and a backend restart there is still no demo data
**Given**: Demo data cleared with `CLEAR` as in the clear case above
**When**: The backend is stopped and started again, and `GET /v1/admin/demo` is requested with the manager session
**Then**: The counts answer 0 demo orders and 0 demo accounts
Traces: SC-14 (DATA-005 AC-5)
Check: fetch_url — the counts response after the restart shows zero.

**Scenario**: After a clear, loading twice leaves the demo data present once
**Given**: Demo data cleared with `CLEAR`; counts answer 0
**When**: `POST /v1/admin/demo/load` is sent, the counts are read, `POST /v1/admin/demo/load` is sent again, and the counts are read
**Then**: Both loads answer 200; the counts after the first load are non-zero; the counts after the second load equal those after the first
Traces: SC-15 (DATA-005 AC-6)
Check: fetch_url — the two count responses are equal and non-zero.

**Scenario**: A driver session is refused on clear, load and counts
**Given**: A driver session (story 3) and demo data present
**When**: `POST /v1/admin/demo/clear` with `CLEAR`, `POST /v1/admin/demo/load` and `GET /v1/admin/demo` are each sent with the driver session
**Then**: Each answers 403; the counts afterwards are unchanged
Traces: SC-16 (DATA-005 AC-7)
Check: fetch_url — 403 on all three requests.

**Scenario**: No session is refused on clear, load and counts
**Given**: No session cookie and demo data present
**When**: `POST /v1/admin/demo/clear` with `CLEAR`, `POST /v1/admin/demo/load` and `GET /v1/admin/demo` are each sent without a session
**Then**: Each answers 401; the counts afterwards are unchanged
Traces: SC-17 (DATA-005 AC-8)
Check: fetch_url — 401 on all three requests.

**Scenario**: Counts equal the number of `source = 'demo'` rows per collection
**Given**: Demo data loaded and a manager session
**When**: `GET /v1/admin/demo` is requested, then the rows with `source = 'demo'` are counted per table in the database
**Then**: Each count in the response equals the database count for its table
Traces: SC-18 (DATA-005 AC-9)
Check: manual
Why: the comparison needs a SQL count of each table; no listed instrument counts rows.

**Scenario**: Clear removes only demo rows; a record a person made survives
**Given**: Demo data loaded and an owner-made account (`source` = `owner`, from sign-up in story 3)
**When**: `POST /v1/admin/demo/clear` with `CLEAR` is sent, then `GET /v1/admin/demo` is requested with the same manager session
**Then**: The clear answers 200; the counts answer 0 demo rows; the manager session still answers 200, which shows the owner's account survived
Traces: SC-19 (DATA-005 AC-1)
Check: fetch_url — 200 on the clear, zero counts, and 200 with the same session afterwards.

**Scenario**: Load with a body field the contract does not define is refused
**Given**: A manager session
**When**: `POST /v1/admin/demo/load` is sent with the JSON body `{"force": true}`
**Then**: The answer is 400 with the contract's malformed-request code; no demo row is added
Traces: contract (POST /v1/admin/demo/load)
Check: fetch_url — status 400 and the error code in the body.

**Scenario**: With the database refusing connections, the admin endpoints answer 503
**Given**: A manager session; the backend running while the database refuses connections (set_db_available off)
**When**: `GET /v1/admin/demo` is requested, then `POST /v1/admin/demo/clear` with `CLEAR`
**Then**: Each answers 503 with the contract's UNAVAILABLE code; nothing is deleted after the database returns
Traces: contract (GET /v1/admin/demo, POST /v1/admin/demo/clear)
Check: fetch_url — status 503 and the UNAVAILABLE code on both requests.

**Scenario**: The data layer contains only `schema.json` and `index.ts`
**Given**: The repository at the story's branch head
**When**: The contents of `code/frontend/src/data/` are listed
**Then**: Exactly two files are present: `schema.json` and `index.ts`; no screen imports a JSON file from that folder
Traces: SC-20 (DATA-006 AC-1)
Check: manual
Why: needs a directory listing and an import search of the source; no listed instrument reads the repository tree.

**Scenario**: The data layer keeps its exports and the lint and build pass
**Given**: The repository at the story's branch head
**When**: The exports of `src/data/index.ts` are read, and the frontend's lint and build steps are run by CI
**Then**: `useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `schema` and the types are exported with unchanged return shapes; lint and build pass with no screen change
Traces: SC-21 (DATA-006 AC-1)
Check: manual
Why: the export shapes need a read of the source, and the lint and build result is the CI job's output, not a page's.

**Scenario**: The data layer sends its requests to `/api/v1/` by default
**Given**: `VITE_API_URL` is not set in the build; `/team` merged (story 3) so that a list screen issues a request
**When**: `/team` is opened in the browser and the requests it sent are read
**Then**: Every data request starts with `/api/v1/`
Traces: SC-21 (DATA-006 AC-1)
Check: interact_page — the request list read after the page loads.

**Scenario**: `useCollection` fetches page 1 on mount and `loadMore` appends page 2 to page 1
**Given**: A collection with more than 12 records (demo data loaded), and the list screen `/orders` mounted (story 4)
**When**: `/orders` is opened, then the load-more control is pressed
**Then**: On open the first request carries `page=1&limit=12`; after the press a request carries `page=2&limit=12`, and the rows on the screen grow from the first page's 12 to 24 with the first 12 unchanged
Traces: SC-22 (DATA-006 AC-6)
Check: interact_page — the requests sent and the count of rows before and after the press.

**Scenario**: Before the orders list route exists, opening `/orders` sends its first page request and filters nothing in the browser
**Given**: The backend's orders list route not yet merged (story 4), so the request answers 404
**When**: `/orders` is opened and the requests it sent are read
**Then**: The first request carries `page=1&limit=12`; the screen shows the error state and no record is filtered in the browser
Traces: SC-22 (DATA-006 AC-6)
Check: interact_page — the request list and the screen state after the page loads.

**Scenario**: Search and filters are sent to the server as parameters and never filter the loaded page in the browser
**Given**: `/orders` open with its first page loaded (story 4 merged) and demo data present
**When**: The search field is given the words `cafe leon`, and a status filter is set to `delivered`
**Then**: The requests sent carry `q=cafe leon` and `status=delivered` in their query string, each new request starts at `page=1`, and the rows shown are the server's answer for that query, not a subset of the rows already on the screen
Traces: SC-23 (DATA-002 AC-10)
Check: interact_page — the request query strings read after typing and selecting.

**Scenario**: With the API unreachable, a list reports an error and does not show an endless loading state
**Given**: The backend stopped so that the gateway answers 502; `/orders` opened once before the stop
**When**: `/orders` is opened (or reloaded) while the backend is down
**Then**: The list shows the error state; the loading line is not visible after 5 seconds
Traces: SC-24 (DATA-006 AC-4)
Check: render_url — visible text and the absence of the loading line after 5 seconds. The backend is restarted after the case.

**Scenario**: A save the server refuses with 422 shows the server's message and keeps the typed values
**Given**: The order form on `/orders` mounted (story 4) and a manager session; a customer name of 61 characters entered
**When**: The form is submitted
**Then**: The save request carries the session cookie; the server's 422 message naming `customer` is shown in the form's notice; the typed values remain in the form
Traces: SC-25 (DATA-006 AC-3)
Check: interact_page — the save request's cookie handling, the notice text and the field values after the submit.

**Scenario**: A save the server refuses with 401 shows the server's message and keeps the typed values
**Given**: The order form on `/orders` open with no session (session cleared in the browser); a valid order entered
**When**: The form is submitted
**Then**: The save answers 401; the notice shows the server's message; the typed values remain in the form
Traces: SC-25 (DATA-006 AC-3)
Check: interact_page — the notice text and the field values after the submit.

**Scenario**: After a successful save the list and `/today` show the record without a reload
**Given**: `/orders` and `/today` both merged (stories 4 and 5); a manager session
**When**: A new order with customer "Café Léon" is saved on `/orders`, then `/today` is opened in the same browser tab without a full reload
**Then**: The `/orders` list refetches and shows the order; the `/today` list shows the order on its first load
Traces: SC-26 (DATA-006 AC-2)
Check: interact_page — the refetch requests after the save and the rows that appear.

**Scenario**: Content stays hidden at most 1.5 seconds on first load while requests are pending
**Given**: The backend up with demo data; `/orders` opened for the first time in a fresh browser session
**When**: The page is loaded and the computed style of `main` is read at the moment the page opens and again 1.6 seconds later
**Then**: The `main` element is `visibility: hidden` while its requests are pending, and `visibility: visible` no later than 1.5 seconds after the page's last request ends
Traces: SC-27 (DATA-006 AC-5)
Check: measure_styles — computed `visibility` of `main` at the two moments.

**Scenario**: Content does not shift when records land on first load
**Given**: The same first-load setup as the previous case
**When**: The page loads while its records arrive
**Then**: The position of the first row does not change between the moment the content is shown and the moment all records have landed
Traces: SC-27 (DATA-006 AC-5)
Check: manual
Why: measuring movement over time needs a layout-shift record across the load; no listed instrument records it.

**Scenario**: `useRecord` reports not-found for an id that does not exist
**Given**: A record screen whose route takes a record id (for example `/orders/<id>`, mounted by story 4), and an id that matches no row
**When**: The screen is opened with that unknown id
**Then**: The screen shows the not-found state and no record fields
Traces: SC-28 (DATA-006 AC-1)
Check: render_url — visible text of the record screen for the unknown id.

## Criteria coverage (read back)

| Criterion | Cases |
|---|---|
| SC-1 | Settings record `rules` exists from first start |
| SC-2 | Database rejects an order customer of 61 characters |
| SC-3 | Every text column with a maximum carries a length check |
| SC-4 | Columns carry the schema's field names |
| SC-5 | `late` is never written from a client value |
| SC-6 | Position and index; new record takes largest position plus one |
| SC-7 | Migrations apply on restart; `/healthz` 200 after |
| SC-8 | No migration or data file inserts accounts or orders |
| SC-9 | First start counts; demo team names |
| SC-10 | Demo orders cover every state |
| SC-11 | Demo orders span two weeks |
| SC-12 | Clear with `CLEAR`; clear keeps rules and sign-in accounts |
| SC-13 | Clear body other than `CLEAR` answers 422 |
| SC-14 | Restart after clear |
| SC-15 | Load twice |
| SC-16 | Driver session refused |
| SC-17 | No session refused |
| SC-18 | Counts equal demo rows |
| SC-19 | Clear removes only demo rows |
| SC-20 | Data layer holds only `schema.json` and `index.ts` |
| SC-21 | Exports, lint and build; `/api` base |
| SC-22 | Page 1 on mount; load-more appends |
| SC-23 | Search and filters sent to the server |
| SC-24 | API unreachable shows error |
| SC-25 | Save refused shows server message (422 and 401) |
| SC-26 | Refetch after save |
| SC-27 | Hidden at most 1.5 s; no shift |
| SC-28 | `useRecord` not-found |

## Not checked here

- The collection routes (list, get, add, change, delete) and their 401/403/404/422 rules: built and tested by stories 3 to 6.
- A 500 INTERNAL for a failed query (for example a renamed table): not arranged here, because it destroys the database for the other cases; it is the backend reviewer's rule.
- The clear body's field name, if the contract defines one: not in the loaded documents, so cases use the bare word `CLEAR` as the SRS states.
