# SRS — Site data from the database

Module: `data`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers only the plan item "Site data from the database": the three collections `accounts`, `orders` and `settings` stored in the database, the generic paged API over them, the demo data, and the frontend data layer. Business rules over them live in `auth`, `orders`, `board` and `reports`.

## 1. Purpose

The design runs on sample files. This module moves every record the screens read and write into the database, so that the Today board, the Orders table, the driver's phone and the weekly report all show one set of records, the moment it is saved. Without it nothing a manager types survives a reload.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | No session | Read the late rule (`settings`) only |
| Driver | Signed-in account, role `driver` | Read their own account; read only orders assigned to them; read the late rule |
| Manager | Signed-in account, role `manager` (the "owner's session" in the generic contract) | Read, add, change and delete all accounts and orders as `auth` and `orders` allow; change the late rule; clear and reload demo data |

There is no separate admin role in this product: "admin only" in the generic contract means manager.

## 3. Scope

**In scope** — "Site data from the database": storage of the collections `accounts`, `orders`, `settings`; list/get/add/change/delete; demo data and "Clear all data"; the frontend data layer.

**Out of scope**

- Sign-up, sign-in, password hashing — `auth`. Passwords are not a collection field and never leave the server.
- Order status, assignment, delivery and late rules — `orders`, `board`.
- Pictures and the upload endpoint — deliberately not built: none of the three collections has a picture field.
- An anonymous "add" route: no collection of this product is added to by a visitor without a session (accounts are made through sign-up, in `auth`). The generic public-add rule of the contract therefore does not apply.
- A seed migration of real records — none: orders, accounts are made by people; the single late-rule record is created at first start (see DATA-001).
- A screen for demo data — the approved design draws none (see open questions).

## 4. Functional requirements

### 4.1 Site data from the database

**Requirement DATA-001 — Collections stored, one record each as the schema names**

*As a* manager, *I want* my orders, team and late rule kept in a database, *so that* they are there tomorrow and the same on every screen.

Behaviour:

1. Each collection in `schema.json` is stored with one column per schema field and the record's `id` as its key. `updated_at` is set on every write, and the records keep a `position` (their place in the list) so that, with no sort asked, they come back in position then id order.
2. A text field with a `max` can never hold a longer value: `accounts.name` 60, `accounts.email` 100, `accounts.role` 10; `orders.code` 12, `customer` 60, `address` 120, `dueBy` 5, `status` 10, `late` 8, `date` 10, `items` 80, `notes` 200; `settings.dayCutoff` 5, `orderIntake` 80.
3. Fields keep the same names the design's files used: orders have `code, customer, address, driverId, dueBy, status, late, date, items, notes, updated_at`; settings `graceMinutes, dayCutoff, orderIntake, updated_at`; accounts `name, email, role, updated_at`. `driverId` refers to an account.
4. Exactly one settings record, with id `rules`, exists from the first start: graceMinutes 10, dayCutoff "18:00", orderIntake "Typed in by the manager". It is master data: it is never deleted or cleared.
5. `orders.late` is a read-only value computed by the server (see `board`); it is never accepted from a client.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A new installation | The late rule is read | One record `rules` with grace 10, cut-off "18:00" and the intake note |
| AC-2 | An order | A manager saves a customer of 61 characters | 422 naming `customer` |
| AC-3 | An order | A manager saves notes of exactly 200 characters | Accepted |
| AC-4 | A write | It contains a field the schema does not name | 422 naming that field |
| AC-5 | Orders listed with no sort | The list is read | They come back in position order, then id |
| AC-6 | A client sends `late: "overdue"` on create or edit | The write is made | The value is ignored or refused; the stored late flag is the server's |

**Requirement DATA-002 — Paged list, one record, search, filter and sort answered by the database**

*As a* manager, *I want* search, filters and sort to look at every record, *so that* I never miss an order that sits past the first page.

Behaviour:

1. `GET /v1/<collection>?page=1&limit=12` answers `{items, total, page, limit}`; `total` counts every record that matches, not just the page. `limit` is at most 100: asking for 1000 returns 100 items.
2. Any schema field can filter: `field=value`; `field=a&field=b` means either; `field_from=` and `field_to=` bound a range inclusively (dates, times, numbers); an empty value filters nothing.
3. `q=<words>` searches case- and accent-insensitively over the fields named by `search=<field,field>`, or every text field when `search` is absent. For orders the manager's search covers order code, customer and address.
4. `sort=<field>` ascending or `sort=-<field>` descending, on any schema field including `updated_at`, which sorts by `updated_at` then id, so a record just edited is first.
5. `GET /v1/<collection>/<id>` answers the record, or 404.
6. Records come back with the field names of DATA-001, never with a password or hash.
7. The frontend's search and filters (Orders, Team) always ask the server and never filter only the page already loaded.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 30 orders | `?page=1&limit=12` | 12 items, `total` 30, page 1, limit 12 |
| AC-2 | 30 orders | `?page=3&limit=12` | The last 6 items |
| AC-3 | 150 orders | `?limit=1000` | 100 items |
| AC-4 | An order with customer "Café Léon" on page 3 | `?q=cafe leon` | It is found |
| AC-5 | Orders of two drivers | `?driverId=a&driverId=b` | Orders of either driver |
| AC-6 | Orders over 8 days | `?date_from=2026-12-28&date_to=2026-12-30` | Only orders dated 28th to 30th inclusive |
| AC-7 | `?status=` | Empty value | No filtering by status |
| AC-8 | An order edited a moment ago | `?sort=-updated_at` | It is first |
| AC-9 | An id that does not exist | `GET /v1/orders/<id>` | 404 |
| AC-10 | A matching order only on page 4 of the unfiltered list | The Orders page searches for it | It is shown on page 1 of the search result |

**Requirement DATA-003 — Writes: add, change, delete, with the right to write**

*As a* manager, *I want* my changes saved and refused when I may not make them, *so that* the data stays right.

Behaviour:

1. `POST /v1/<collection>` adds (the server makes the id, and the timestamps), `PUT /v1/<collection>/<id>` changes, `DELETE /v1/<collection>/<id>` removes. Each answers 401 with no session.
2. Which role may write which collection is decided by the module that owns the rule: accounts by `auth`, orders by `orders` and `board`/driver delivery, settings by `board`. No other role may write; the answer is 403.
3. A field longer than its maximum, or not in the schema, is refused with 422 naming the field. Every accepted write stamps `updated_at`.
4. The settings record can be changed but not added to or deleted (405 on both).
5. A write to a record that does not exist answers 404.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No session | A change is sent to an existing order | 401 and the order is unchanged |
| AC-2 | A driver session | An order is added | 403 |
| AC-3 | A manager session | An order is added | 201 with an id, and the order is in the next list |
| AC-4 | A manager session | The settings record is deleted | 405 and it remains |
| AC-5 | A manager session | A change to an unknown id | 404 |
| AC-6 | A successful change | The record is read | `updated_at` is later than before |

**Requirement DATA-004 — Each person reads only what is theirs**

*As a* driver, *I want to* be shown only my own records, *so that* other people's data stays private.

Behaviour:

1. Orders: the list and the by-id read answer 401 with no session; a driver gets only orders whose `driverId` is their account, matched on the session and never on a parameter of the request (a `driverId=` of another account is ignored or answers an empty list); another driver's order by id answers 404. A manager sees all.
2. Accounts: 401 with no session; a driver gets only their own account; a manager gets all (no passwords).
3. Settings: the one record is readable by anyone, including a visitor, because the sign-in page quotes the grace minutes.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No session | The orders list is read | 401 |
| AC-2 | Driver A with 3 orders and driver B with 4 | A reads the list | Exactly A's 3 |
| AC-3 | Driver A | Reads `?driverId=<B>` | None of B's orders |
| AC-4 | Driver A | Reads one of B's orders by id | 404 |
| AC-5 | No session | The late rule is read | The record is returned |
| AC-6 | A manager | Reads orders | All orders |

**Requirement DATA-005 — Demo data and "Clear all data"**

*As the* manager, *I want* a full example team and board to look at, and a way to wipe it before real use, *so that* I can try the product and then start clean.

Behaviour:

1. On first start the backend loads demo data once. Every demo row is marked as demo and points at accounts that exist: a made-up team (one manager, seven drivers; names as in the design: Mira Okafor, Sam Whitfield, Priya Nair, Jonah Reyes, Aisha Bello, Leo Marchetti, Nadia Kowalski, Ben Achterberg) with no password, who cannot sign in, and orders owned by them.
2. The demo orders are dated relative to the day of loading so that the board is full on that day: delivered on time, delivered late, assigned and on time, assigned and past its limit, with a time and with no time, waiting with no driver, an undelivered order from an earlier day, and a spread over the current and the previous week, enough for every chart and the weekly report to show data. Order codes are unique.
3. `POST /v1/admin/demo/clear` (manager only, body holding the typed word `CLEAR`) deletes every order and every made-up member, and keeps the late rule and every account that can sign in. A body without `CLEAR` answers 422 and deletes nothing. A restart after a clear does not load demo data again.
4. `GET /v1/admin/demo` answers the counts of demo rows; `POST /v1/admin/demo/load` puts the demo data back, and loading twice adds nothing.
5. 401 with no session, 403 for a driver, on all three.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A new installation | The first start finishes | The demo team of 8 and the demo orders exist, each order's driver is an existing account or empty |
| AC-2 | Demo data loaded | A manager opens `/today` | Late, delivered, assigned and waiting orders are all present |
| AC-3 | A manager | Calls clear with `CLEAR` | Orders and made-up members are gone; the late rule and sign-in accounts remain |
| AC-4 | A manager | Calls clear with `clear` or an empty body | 422 and nothing deleted |
| AC-5 | After a clear | The backend restarts | Still no demo data |
| AC-6 | After a clear | Load is called twice | The demo data exists once, not twice |
| AC-7 | A driver | Calls clear | 403 |
| AC-8 | No session | Calls the counts | 401 |
| AC-9 | Demo data | The counts are read | They match the number of demo rows |

**Requirement DATA-006 — The site reads and writes through the API**

*As a* person using any screen, *I want* what I see to be what is stored, *so that* a change shows everywhere at once.

Behaviour:

1. The data layer in `src/data/index.ts` keeps the same exports (`useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `schema`, the types) and what each returns; the address base is `VITE_API_URL`, else `/api`.
2. `useCollection` fetches the first page when the screen opens, and each "load more" appends the next page. It sends the whole query — filters, search words, sort — to the server. It reports loading while fetching and an error when a request fails.
3. `saveRecord` and `deleteRecord` send the session cookie, throw an error carrying the server's message on any non-2xx answer, and after success make every list and record reading that collection fetch again.
4. Every request goes through `track()` of `src/lib/first-data.ts`, so on first load the page's content waits (hidden, at most 1.5 s) until the requests end.
5. Every file in `src/data/` except `schema.json` is deleted; no screen reads sample JSON.
6. The screens that use the data layer keep their approved look and need no change.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The Orders page | It opens | The data comes from the API and no JSON file under `src/data/` other than the schema exists |
| AC-2 | A manager adds an order on `/orders` | The save succeeds | The list, `/today` and the database show it without a reload |
| AC-3 | The server answers 422 "customer too long" | `saveRecord` is called | It throws an error whose message holds that text |
| AC-4 | The API is down | A list is opened | The list reports an error and not an endless loading state |
| AC-5 | A first page load | The records are being fetched | The content stays hidden for at most 1.5 s and nothing shifts when records land |
| AC-6 | The load-more control | Pressed | The next page is appended to the first |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Field over maximum, unknown field | 422 naming the field; nothing saved |
| Not permitted | No session / wrong role | 401 / 403 (404 for another person's record on read) |
| Not found | Unknown id | 404 |
| Conflict | Two managers change the same order | Last write wins; `updated_at` shows the later one |
| Upstream failure | API unreachable | The list shows the error state the data layer reports; a write throws and the screen shows the message where the design shows save errors (the "Notice" on management lists) |
| Boundary | `limit` over 100 | 100 |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| accounts.name / email / role | text | yes | See `auth`; max 60 / 100 / 10 |
| orders.code | text | yes | max 12; unique |
| orders.customer / address | text | yes | max 60 / 120 |
| orders.driverId | reference to an account | no | existing driver |
| orders.dueBy | time | no | `HH:MM` |
| orders.status | text | server | waiting, assigned, delivered |
| orders.late | text | server | overdue, ok (read-only) |
| orders.date | date | yes | `YYYY-MM-DD` |
| orders.items / notes | text | no | max 80 / 200 |
| settings.graceMinutes | number | yes | whole minutes 0–240 |
| settings.dayCutoff | time | yes | `HH:MM` |
| settings.orderIntake | text | no | max 80 |
| every record | — | — | `id`, `updated_at`, `position`, `source` (owner or demo) |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Every list and record screen | All pages that read accounts, orders or settings | DATA-001 to DATA-006 | As each owning module lists them; the lists show the data layer's loading state and error state (as `DataTable`'s `loading` and the management `Notice` already draw them) |

This module draws no screen of its own.

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | A list request answers within 500 ms at the 95th percentile over 10,000 orders on the deployment's own database |
| Correctness | A list's `total` equals the count of all matching records at the time of the request |
| Capacity | The team is eight people; orders grow by a few dozen a day; no limit lower than 10,000 orders is acceptable |
| Privacy | A driver's request never returns another person's order or account; no response holds a password or hash |

## 7. Dependencies and assumptions

- **Depends on:** `auth` for the session and the role of the caller.
- **Assumption (accepted for the owner):** only a signed-in manager adds orders; the generic "visitor adds a record" route is not used. If the owner later wants customers to place orders themselves, it becomes a new story.
- **Assumption (accepted for the owner):** "admin" in the demo-data contract means manager; demo team members have no password.

| Open question | Proposed default | Who decides |
|---|---|---|
| Should demo data include a manager and a driver who can sign in with a known password? | No: a known password on a live site is a risk. A real driver signs up and the manager assigns them an order to see the driver screen | Stakeholder |
| Where does the "Clear all data" / "Load demo data" panel go? The approved design has no overview page for it | Endpoints only for now; a panel at the foot of `/settings` is added when the owner approves it | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Site data from the database | DATA-001, DATA-002, DATA-003, DATA-004, DATA-005, DATA-006 | `test-cases/site-data-from-the-database.md` |
