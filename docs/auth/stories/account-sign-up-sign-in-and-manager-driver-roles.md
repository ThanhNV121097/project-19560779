# Story — Account sign-up, sign-in and manager/driver roles

Module: `auth` · Implements: AUTH-001, AUTH-002, AUTH-003, AUTH-004, AUTH-005 (`docs/auth/SRS.md`)

## User story

As a **visitor**, I want to create an account and sign in with my own email and password, so that I have a login of my own; as the **manager**, I want to keep drivers out of manager pages and data and change a person's role on `/team`, so that each person sees only what is theirs.

## In scope

- `/sign-up` (SignUp.tsx) and `/sign-in` (SignIn.tsx) call the backend instead of the demo account list; sample-account buttons remain in demo mode only.
- Replace the mock `src/lib/session.ts` keeping its exports (`useSession`, `signIn`, `signOut`, `useRole`, `allowed`); session comes from `GET /v1/session`.
- Backend: sign-up, sign-in, sign-out, session lookup, `sessions` table (hashed token, HTTP-only `SameSite=Lax` cookie, 14 days), `RequireRole` middleware, rate limits `SignUp`/`SignIn`.
- Accounts endpoints this story owns: visitor `POST` (sign-up), own record, manager list (search + role filter in SQL), manager edit (name, email, role), manager delete.
- Role gating of `/today`, `/report`, `/orders`, `/orders/:id`, `/team`, `/settings` (manager) and `/my-orders` (driver) via the access notice; same enforcement in the API (401 / 403).
- `/team` (Team.tsx): list, search, Role filter, Edit dialog, Delete confirmation, no "Add" button, eight rows without paging.
- Assumptions: first sign-up with no manager able to sign in becomes manager; the last manager cannot be demoted or deleted; an account owning orders cannot be deleted; a manager cannot delete themselves; the network-failure message is "Something went wrong. Try again." under the first field.

## Out of scope

- Password reset, email verification, remember-me, third-party sign-in, changing own password/profile (not in the brief).
- Manager-created driver logins / admin area (owner declined).
- Which orders each role sees (`orders`, `board` stories use the role and account id provided here).
- Creating the `accounts` table and demo data (`data` story); generic collection endpoints beyond those listed.
- Order-owning check is built against the `orders` table from `data`; order endpoints themselves are not built here.

## UI scope

Screens: Sign in, Create account, Team (list, empty "Nothing here yet" / "Nothing matches those filters" with "Clear filters", edit dialog, delete confirmation), AccessNotice for wrong role or signed out, sign-out in board menu, management layout and driver header. Matches the approved design; sign-in text "That email and password do not match." replaces "No account uses that email.". Works from 320px (auth) and 390px (`/team`).

## Acceptance criteria

SC-1 [AUTH-001 AC-1]: `/sign-up` shows heading "Create your account", the driver line, fields Your name / Email / Password, "Create account", the sign-in link and the three-step card.
SC-2 [AUTH-001 AC-2]: Submitting empty shows "Type your name.", "Type a full email address.", "Use at least 8 characters." and focus is on the name field.
SC-3 [AUTH-001 AC-3]: A 7-character password shows "Use at least 8 characters." and creates no account; exactly 8 is accepted.
SC-4 [AUTH-001 AC-4]: With a manager able to sign in present, a new sign-up gets role `driver` and lands on `/my-orders`.
SC-5 [AUTH-001 AC-5]: With no manager able to sign in, a sign-up gets role `manager` and lands on `/today`.
SC-6 [AUTH-001 AC-6]: Signing up with an existing email in different case shows "That email already has an account." under Email; accounts count unchanged. Two simultaneous sign-ups with the same email: one succeeds, the other gets that message.
SC-7 [AUTH-001 AC-7]: No response (sign-up, sign-in, session, accounts list) contains a password or hash; the stored password is a salted hash.
SC-8 [AUTH-001 AC-8]: A 61-character name sent directly returns 422 naming `name`; likewise email over 100 and password over 100; 60/100/100 accepted.
SC-9 [AUTH-001 AC-6]: Name is stored trimmed and email trimmed and lower-cased.
SC-10 [AUTH-002 AC-1]: `/sign-in` shows heading, line, Email and Password fields, "Sign in", create-account link and the "One board for the whole team" card.
SC-11 [AUTH-002 AC-2]: Empty submit shows "Type your email." and "Type your password."; focus goes to the first wrong field.
SC-12 [AUTH-002 AC-3]: A manager signing in lands on `/today`, and reloading keeps them signed in.
SC-13 [AUTH-002 AC-4]: A driver signing in lands on `/my-orders`.
SC-14 [AUTH-002 AC-5]: Existing email with wrong password shows "That email and password do not match.".
SC-15 [AUTH-002 AC-6]: An unknown email shows the identical message word for word.
SC-16 [AUTH-002 AC-7]: A demo member (no password) can never sign in; any password gives the generic message.
SC-17 [AUTH-002 AC-8]: On the running site the sample-account buttons are not shown.
SC-18 [AUTH-002 AC-9]: In demo mode the label "Sample accounts, shown while you preview" and the Manager and Driver buttons are shown and sign in without typing.
SC-19 [AUTH-002 AC-10]: Sign-in response holds `id`, `name`, `email`, `role` and no password; the session cookie is HTTP-only; email match is case-insensitive.
SC-20 [AUTH-003 AC-1]: Reloading a signed-in page keeps the same name and role.
SC-21 [AUTH-003 AC-2]: Session lookup with no cookie returns 401 and the app treats the person as signed out.
SC-22 [AUTH-003 AC-3]: After sign-out the person is shown `/`, Back on a protected page shows the access notice, and the old cookie gets 401.
SC-23 [AUTH-003 AC-4]: A session older than 14 days gets 401 on any protected call.
SC-24 [AUTH-003 AC-5]: After a manager changes a signed-in driver's role, that person's next session lookup returns the new role without signing in again.
SC-25 [AUTH-004 AC-1]: A driver opening `/today` (or any manager page) sees the manager access notice; no page content is drawn first.
SC-26 [AUTH-004 AC-2]: A manager opening `/my-orders` sees the driver access notice; a signed-out person sees the notice with a sign-in link.
SC-27 [AUTH-004 AC-3]: Accounts list with no session returns 401.
SC-28 [AUTH-004 AC-4]: A driver reading accounts gets only their own account; email visible only to managers and that person.
SC-29 [AUTH-004 AC-5]: A driver requesting another account by id gets 404.
SC-30 [AUTH-004 AC-6]: A driver calling any manager-only endpoint gets 403 and no data.
SC-31 [AUTH-005 AC-1]: A manager opening `/team` sees heading "Team", search, Role filter and a table of Name, Email, Role with no "Add" button.
SC-32 [AUTH-005 AC-2]: With 8 accounts all eight rows are visible without paging.
SC-33 [AUTH-005 AC-3]: Setting a driver to Manager in Edit shows at once and still shows after sign-out and sign-in.
SC-34 [AUTH-005 AC-4]: A role change with no session returns 401.
SC-35 [AUTH-005 AC-5]: A role change by a driver returns 403 and the role is unchanged.
SC-36 [AUTH-005 AC-6]: The only manager able to sign in cannot be demoted or deleted; the dialog shows the server's message and nothing changes.
SC-37 [AUTH-005 AC-7]: Deleting an account that owns orders returns 409, the row stays and a message is shown; deleting after the "Delete <name>?" confirmation otherwise removes the row.
SC-38 [AUTH-005 AC-8]: Typing "ben" in search lists only accounts whose name or email contains it, ignoring case and accents, answered by the database.
SC-39 [AUTH-005 AC-9]: Role filter Driver lists only drivers; empty results show "Nothing matches those filters" with "Clear filters".
SC-40 [AUTH-005 AC-10]: Saving an email used by another account returns 422 naming `email`, shown in the dialog; role change or edit of a missing account returns 404.
SC-41 [AUTH-005 AC-11]: A manager deleting their own row gets 409 "You cannot delete your own account." (checked before the last-manager rule), stays signed in and the row stays.

## Dependencies

- Depends on "Site data from the database" (plan item 2): `accounts` table, migrations, demo members flagged `source='demo'` without password hash.
- Uses `internal/password`, `internal/limits`, `apikit`, scaffold middleware conventions in `docs/architecture/overview.md`.
- Access notice and menus from the existing design (`site`).
- No external account, key or setup step needed.
- Later stories (orders, board, driver view, reports) depend on `RequireRole` and the session lookup built here.
