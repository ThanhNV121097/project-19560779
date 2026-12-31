# ERD delta — Site data from the database

Plan item 2 · module `data` · SRS `docs/data/SRS.md` (DATA-001..006) · Engine PostgreSQL 16.

This story creates **every table** of the project (the merged ERD, §8, assigns all migrations to it so that no later story adds schema). It does not redesign any of them: `accounts`, `sessions`, `orders`, `settings` and `app_state` are exactly as the merged ERD defines them (§3.1–3.5), and are not restated here. This file records only what the story adds or decides: where its text disagrees with the merged ERD, one new index, the demo-data model, the boot sequence and the migration plan.

## 1. Where the story text and the merged ERD disagree — decisions

The story and the plan description were written from the generic template (text ids, `seed_runs`, `position integer`, length checks on every text field). The merged ERD already decided each of these against the SRS, and "where a shape is decided, that wins". Every row below names what Dev builds and which test case changes.

| # | Story / template says | Merged ERD says (built) | Why the ERD stands | Effect on this story's criteria |
|---|---|---|---|---|
| 1 | `id` text primary key | `id uuid DEFAULT gen_random_uuid()` | Ids appear in URLs (`/orders/:id`); the API contract (services §2.1, §3 intro) answers 404 for a non-uuid; `uuid` is a type-level guarantee | Demo and real ids are uuid strings. The design's ids (`ord-1121`, `priya-nair`) are mock-only and disappear with the JSON |
| 2 | `position integer`, "a record added later takes the largest position plus one" | `position bigint GENERATED ALWAYS AS IDENTITY` on `accounts` and `orders` only | An identity cannot race two inserts into the same number; `max+1` would need a lock on every insert. Order is what matters: a new row always sorts after existing ones. Gaps after a rolled-back insert are harmless | **SC-6**: assert "a record added later has a larger `position` than every earlier one", not "largest + 1". `settings` (one row) and `app_state` have no `position`: nothing is ever listed from them in an order |
| 3 | `seed_runs` row records first boot | `app_state` row `demo_first_start = 'done'` (§3.5) | Already designed and referenced by services §3.28 | **SC-14** is proven through `app_state`; no `seed_runs` table |
| 4 | `CHECK (char_length(col) <= max)` on `dueBy` 5, `status` 10, `late` 8, `date` 10, `role` 10 | `dueBy` is `time`, `date` is `date`, `status` and `role` have closed-set checks, `late` has **no column** | A typed column cannot hold a 61st character and cannot hold `25:99`; a text column with a length check could. The open-order late flag is computed on read (BOARD-001.9) | **SC-3**: the length checks are asserted for `accounts.name/email`, `orders.code/customer/address/items/notes`, `settings.order_intake`; for the others the test asserts the typed column or the set check rejects a bad value (`status='x'`, a 6-char time). **SC-5**: there is no stored `late`; `delivered_late` is the only stored verdict and is never written by a collection route |
| 5 | Index `(updated_at DESC, id)` on every table | Not in the merged ERD ("table is small") | Right for `accounts` (≈ 16 rows) and `settings` (1 row). Wrong for `orders`: the management list opens sorted `-updated_at` (`defaultSort`) over up to 10,000 rows | **Added for `orders` only**, below (§2). **SC-6** is asserted on `orders` (index present, used by the default list) and on `position` for `accounts`/`orders` |
| 6 | Seed `settings.rules` "at start, not from a data file"; the merged ERD §8 row 6 is a seed **migration** | A migration inserting the row | The pipeline refuses a seed migration for a collection visitors make, and the story says "created at start" (SC-8) | **Migration 6 is dropped.** The row is ensured by Go at every boot (§3). The `settings` table is created by migration 5 with no row |
| 7 | SC-19: "clear removes only `source='demo'` rows; a record made by a person survives" | SRS DATA-005.3 and services §3.27: clear deletes **every order** and every made-up member, keeps the late rule and every account that can sign in | The SRS is the requirement; "Clear all data" is the manager's wipe before real use and needs the typed word `CLEAR` | **SC-19 is wrong as written and must be amended by PM/Test**: after clear, accounts made by people survive; **orders made by people are deleted too**. `source='demo'` is what counts demo rows (`GET /v1/admin/demo`) and what removes accounts |
| 8 | Demo members' addresses: the design's `mira@example.com` … | Same names, `<first>@demo.example.com` | `accounts.email` is unique; a real person signing up as `sam@example.com` would be refused `EMAIL_TAKEN` by a made-up member. The dedicated sub-domain keeps the names and removes the collision | Team table shows the new address; names (the only thing the design draws as content) are unchanged |

## 2. Schema additions to the merged ERD

Only one: an index on `orders`.

| Name | Table | Columns | Type | Query it serves |
|---|---|---|---|---|
| `idx_orders_updated_at` | `orders` | `updated_at DESC, id` | btree | The Orders management list with no filter and the default sort `-updated_at` (DATA-002.4, `defaultSort`): `ORDER BY updated_at DESC, id LIMIT $n OFFSET $m` reads the first rows from the index instead of sorting 10,000. `id` as the second key is the tiebreaker the contract appends to every sort |

No new table, column, constraint or foreign key. `ON DELETE` behaviour is unchanged (`orders.driver_id` RESTRICT, `sessions.account_id` CASCADE).

## 3. Demo data model (nothing in the schema; everything in `internal/demo`)

Demo data is Go code, never a migration and never a data file, so it can be dated from the day of loading and removed by `source='demo'` / `CLEAR`. The package owns `app_state` and the rows it flags.

**Made-up team** — 8 `accounts`, `source='demo'`, `password_hash NULL` (constraint `ck_accounts_demo_no_password` forbids a password): manager Mira Okafor, drivers Sam Whitfield, Priya Nair, Jonah Reyes, Aisha Bello, Leo Marchetti, Nadia Kowalski, Ben Achterberg. Email `<first name lower-case>@demo.example.com`.

**Orders** — every row `source='demo'`, `driver_id` an account inserted by the same load (or NULL), codes `#N` allocated under `pg_advisory_xact_lock(hashtext('orders.code'))` from the highest code in use + 1 (`#1001` when none), `customer`/`address`/`items` from a fixed pool of 24 places (the design's own: Marlow Dental, The Corner Bakery, Greenfield Pharmacy …). No random numbers: the same day always produces the same rows, so tests can assert them.

Let `D` = `bizclock.Today()`, `N` = the business minute of the day now, `grace` / `cutoff` = the stored late rule read in the same transaction, `P` = the Monday of the previous week.

| Group | Dates | Rows | Shape |
|---|---|---|---|
| History | every day `P … D−1` | `3 + (i mod 4)` per day (i = days since `P`), about 32–58 in all | `delivered`, drivers round-robin (every driver appears), `due_by` stepping 09:00 → 16:30 in 75-minute steps, `delivered_at` within 5 minutes after `due_by`, except every 7th order (index mod 7 = 3) delivered 20–55 minutes after `due_by` with `delivered_late = true`. Feeds both charts and the weekly report |
| History, open | `D−1` | 1 | `assigned` to Jonah Reyes, `due_by 15:00`: an undelivered order from an earlier day, late by the rule (BOARD-001.2) |
| Carry-over | `D−1` | 1 | `delivered` today at `N−20`, `delivered_late = true`; counts for "delivered today" by delivery day, for D−1 by order date (BOARD-002.7) |
| Today, delivered on time | `D` | 3 | with a time, `due_by = N−150 / N−120 / N−90`, delivered at `due_by + 0–5 min`, never after `N−1` |
| Today, delivered late | `D` | 1 | `due_by = N−180`, delivered `due_by + 35 min`, `delivered_late = true` |
| Today, delivered, no time | `D` | 1 | `due_by NULL`, delivered at `N−60`, on time |
| Today, assigned on time | `D` | 3 | `due_by = N+45 / N+120 / N+210` |
| Today, assigned, no time | `D` | 1 | `due_by NULL` — late only once `N` passes the cut-off |
| Today, assigned past limit | `D` | 2 | `due_by = N−45 / N−95`: late now, with a "minutes past" figure |
| Today, waiting | `D` | 2 | `driver_id NULL`, one with `due_by = N+90`, one with none |

Times are whole minutes clamped into the same day: a past time into `[00:00, N−1]`, a future time into `[N+30, 23:59]`. Loading in the first ten minutes of the day can therefore leave no "past limit today" row; the `D−1` open order is always late, so the board is never without a late order. `delivered_late` for demo rows is computed with the same integer-minute rule as BOARD-001 (delivered minute `> due_by + grace`, no time → `> cutoff`, delivered on a later day than `date` → true), from the grace read in the load transaction. `updated_at` and `created_at` of a delivered order are its `delivered_at`; of an open order, 08:00 on its date, so the Orders list does not open as one block of identical timestamps.

Every role's screen is full: the manager's board (all groups), Orders (50+ rows, several pages), Team (8), report (two weeks); each demo driver has at least one order today, but a **real** signed-in driver account (made through sign-up) has none until the manager assigns one — accepted in the SRS open question.

**Load** — `POST /v1/admin/demo/load` and the first-start load run the same function in one transaction. If **any** `source='demo'` account or order exists it does nothing and returns the counts (this is what makes two calls add nothing). Otherwise it inserts the 8 accounts, then the orders.

**Clear** — in one transaction: `DELETE FROM orders` (all, see §1 row 7), then `DELETE FROM accounts WHERE source='demo'`. Orders go first so `RESTRICT` on `driver_id` never trips. `settings`, `app_state`, `sessions` of live accounts and every account with a password are untouched. A manager who is themselves a demo member cannot exist (demo members cannot sign in), so a clear cannot cut the caller's own session.

**Boot sequence** (`cmd/api/main.go`, after `dbx.Migrate`, before the listener opens, so `/healthz` is 200 only when it ran):

1. `demo.EnsureRules`: `INSERT INTO settings (id) VALUES ('rules') ON CONFLICT (id) DO NOTHING` — column defaults give grace 10, cut-off `18:00`, intake "Typed in by the manager" (the ERD's defaults, identical to the story's SC-1). Idempotent, runs every boot, never overwrites a manager's change.
2. `demo.FirstStart`: one transaction — `INSERT INTO app_state (key, value) VALUES ('demo_first_start','done') ON CONFLICT (key) DO NOTHING`; **only if a row was inserted** run Load. Two instances booting together: the second insert waits for the first commit and inserts nothing. A failed load rolls the flag back with it; the error is logged and the server still starts (a broken demo loader must not take the site down), and the next boot retries.
3. After a clear the flag row stays, so a restart loads nothing (SC-14). "Load demo data" does not consult the flag (SC-15).

The settings row is the one place the data story writes a table another package (`internal/board`) owns: insert-if-absent only. `internal/board` owns every later read and write of it.

## 4. Migration plan

Applied by the embedded runner in `internal/dbx` (own transaction per file, advisory lock, recorded in `schema_migrations`), at every boot, before `/healthz` answers. A second boot applies nothing (SC-7). Files in `code/backend/migrations/`; the merged ERD §8 defines their content, with the two changes in §1 and §2 above.

| # | File (`.up.sql` / `.down.sql`) | Forward | Backward | Safe on a populated table |
|---|---|---|---|---|
| 1 | `20260101000000_extensions` | exists | exists | yes |
| 2 | `20260102000000_updated_at_fn` | `CREATE FUNCTION set_updated_at()` | `DROP FUNCTION` | yes |
| 3 | `20260102000100_accounts` | table, `uq_accounts_email`, six checks, `trg_accounts_updated_at` | drop trigger, drop table | forward: runs on an empty database. Backward loses every account — irreversible data loss, schema reversible; used only on a database being rebuilt |
| 4 | `20260102000200_sessions` | table, three indexes | drop table | backward signs everyone out only |
| 5 | `20260102000300_settings` | table, `ck_settings_*`, `trg_settings_updated_at`; **no row** | drop table | backward loses the late rule (recreated with defaults at next boot) |
| 6 | *(dropped)* | the seed migration is replaced by `demo.EnsureRules` (§3) | — | — |
| 7 | `20260102000500_orders` | table, constraints, `uq_orders_code`, `idx_orders_date`, `idx_orders_driver_id_date`, `idx_orders_open_date`, `idx_orders_delivered_at`, **`idx_orders_updated_at`**, trigger | drop table | backward loses all orders — irreversible data loss; documented, not guarded |
| 8 | `20260102000600_app_state` | table | drop table | backward makes the next boot load the demo data again over the existing rows: Load's "any demo row exists" test keeps it from duplicating, but a database cleared before the rollback would be refilled |

The numeric gap at `…000400` is intentional and must not be filled: a version already applied on any database is never renamed. Migrations 3–8 run once on a database that has only the baseline, so none needs a backfill; the usual rules apply to every later change (nullable column → batched backfill → `NOT NULL`; `CREATE INDEX CONCURRENTLY` alone in its file; never edit an applied file).

## 5. Open questions

None blocking. SC-19 (§1 row 7) needs PM/Test to align the story with the SRS; the build follows the SRS.
