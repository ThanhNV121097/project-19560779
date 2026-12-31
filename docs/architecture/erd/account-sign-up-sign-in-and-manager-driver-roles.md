# ERD delta — Account sign-up, sign-in and manager/driver roles

Plan item 3 · module `auth` · SRS `docs/auth/SRS.md` (AUTH-001..005) · Engine PostgreSQL 16.

## 1. Schema changes

**None.** `accounts` and `sessions` are defined by the merged ERD (§3.1, §3.2) and created by the data story's migrations 3 and 4. This story adds no table, column, constraint, index or trigger, and therefore **no migration file**. Everything below is how the code uses the existing schema, so Dev does not invent a column.

Where this story's text and the merged ERD differ, the merged ERD stands:

| # | Story / mock says | Merged ERD says (built) | Consequence |
|---|---|---|---|
| 1 | "a manager able to sign in" | `role = 'manager' AND password_hash IS NOT NULL` (ERD §3.1) | One definition, used by sign-up, the last-manager rule and delete. Demo manager Mira Okafor (`source='demo'`, no hash) does **not** count |
| 2 | Mock ids are slugs (`priya-nair`) | `id uuid` | Pages must not compare ids with literals outside demo mode. `SignIn.tsx` picks its demo sample driver by `id === "priya-nair"`; that stays valid only in demo mode, where the mock rows still exist |
| 3 | Mock account has no `updated_at` | `Account` shape carries `updated_at` | Additive for the frontend |
| 4 | "own record opened through a signed cookie" (template wording) | No signing key exists; the cookie is an opaque token whose SHA-256 is in `sessions` | Nothing to sign; tests check the cookie against the table instead |

## 2. How the code uses the schema

### 2.1 Definitions

- **Can sign in** = `password_hash IS NOT NULL`.
- **Signable manager** = `role = 'manager' AND password_hash IS NOT NULL`.
- Email is stored trimmed and lower-cased by the application; every comparison is `email = $1` against the lower-cased value, so `uq_accounts_email` is the single duplicate rule (a different-case duplicate is rejected before insert and by the unique index under a race).

### 2.2 Queries (all parameterised)

| # | Purpose | Statement shape | Index / cost |
|---|---|---|---|
| Q1 | Sign-in lookup | `SELECT id, name, email, role, password_hash FROM accounts WHERE email = $1` | `uq_accounts_email` |
| Q2 | Create session | `INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '14 days')` | `uq_sessions_token_hash` |
| Q3 | Session lookup, every protected request | `SELECT a.id, a.name, a.email, a.role FROM sessions s JOIN accounts a ON a.id = s.account_id WHERE s.token_hash = $1 AND s.expires_at > now()` | `uq_sessions_token_hash`, then the account primary key. The role is read from `accounts` each time (AUTH-003.4) |
| Q4 | Sign-out | `DELETE FROM sessions WHERE token_hash = $1` | `uq_sessions_token_hash`. Zero rows deleted is not an error |
| Q5 | Purge, at sign-in only, best effort (a failure is logged and does not fail the sign-in) | `DELETE FROM sessions WHERE expires_at < now()` | `idx_sessions_expires_at` |
| Q6 | "Is there a manager who can sign in" | `SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'manager' AND password_hash IS NOT NULL)` | seq scan, about 8 rows |
| Q7 | Team list | `SELECT … FROM accounts WHERE ($q = '' OR unaccent(name) ILIKE unaccent($q_like) ESCAPE '\' OR unaccent(email) ILIKE unaccent($q_like) ESCAPE '\') AND (cardinality($roles) = 0 OR role = ANY($roles)) ORDER BY <whitelisted sort>, id LIMIT $n OFFSET $m` plus `SELECT count(*)` with the same `WHERE` | seq scan; the table is tiny. `$q_like` is `'%' || q || '%'` built in Go after escaping `\`, `%` and `_`. Search is on the `search` fields of the request (`name`, `email`), never on `password_hash` |
| Q8 | Team record | `… FROM accounts WHERE id = $1` (a driver additionally `AND id = $session`) | primary key |
| Q9 | Edit | `UPDATE accounts SET name = $2, email = $3, role = $4 WHERE id = $1 RETURNING …` (only fields present in the request change; `updated_at` moves by trigger) | primary key |
| Q10 | Delete guards | `SELECT EXISTS (SELECT 1 FROM orders WHERE driver_id = $1)` then `DELETE FROM accounts WHERE id = $1` | `idx_orders_driver_id_date` |

`password_hash` appears only in Q1 and the sign-up `INSERT`. No `SELECT` that feeds a response names it, and no struct that is encoded to JSON has a field for it (SC-7).

### 2.3 Transactions and locks

Both rule-bearing flows run in one transaction holding `pg_advisory_xact_lock(hashtext('accounts.roles'))` (merged ERD §3.1). The lock key is the same string everywhere so the three flows serialise against each other:

| Flow | Inside the lock |
|---|---|
| Sign-up | Q6 → choose role → `INSERT INTO accounts` → Q2 for the first session → commit. A `23505` on `uq_accounts_email` rolls back and answers 409 `EMAIL_TAKEN`. The bcrypt hash is computed **before** the transaction opens so the lock is not held for the slow part |
| Edit (`PUT`) | read the target `FOR UPDATE` → if the request changes role away from `manager` and the target is a signable manager and there is no other signable manager → 409 `LAST_MANAGER` → duplicate-email check (a `23505` is also mapped to 422 `ALREADY_USED`) → Q9 |
| Delete | read the target `FOR UPDATE` (none → 404) → `SELF_DELETE` → `LAST_MANAGER` (target is a signable manager and no other exists) → `HAS_ORDERS` (Q10; a `23503` from `fk driver_id RESTRICT` is mapped to the same 409 as a backstop) → `DELETE` |

"No other signable manager" is `SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'manager' AND password_hash IS NOT NULL AND id <> $target)`.

Edge cases decided here:

- Demoting or deleting a **non-signable** manager (the demo manager) is allowed: it cannot sign in, so it is not the last manager.
- Promoting a demo member to manager is allowed and changes nothing for sign-in (no hash).
- A manager demoting themself while another signable manager exists is allowed; their very next request is a driver's (role is read per request).
- The merged ERD §9 open question (promoting a driver who still owns orders) stays open and unchanged: nothing is refused.

## 3. Migration plan

| Step | Forward | Backward | Safe on a populated table |
|---|---|---|---|
| none | — | — | The story needs the data story's migrations 3 and 4 applied; it adds no file. A deploy of this story over a populated database changes no schema |

Data effects on deploy: none to existing rows. Existing sessions (none before this story) and the demo members (`password_hash NULL`) are unaffected; `source='demo'` members still cannot sign in.

## 4. Open questions

None blocking. Test authors need to know SC-5 ("no manager able to sign in") only holds on a database with no signable manager: that means `MANAGER_EMAIL` / `MANAGER_PASSWORD` unset (services §2.2, "Starting accounts") and the test database cleared of owner managers; with a starting manager every sign-up is a driver.
