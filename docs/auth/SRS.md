# SRS — Accounts, sign-in and roles

Module: `auth`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers only the plan item "Account sign-up, sign-in and manager/driver roles".

## 1. Purpose

Every person on the delivery team has their own account. The account decides what they see: a manager sees the whole board, a driver sees only their own stops. Without real accounts the "own orders only" promise is a picture; this module makes it true on the server, not just in the browser.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in | Create an account, sign in |
| Driver | Account with role `driver` (the default) | Sign out; read only their own account |
| Manager | Account with role `manager` | Everything a driver may do, plus list all accounts, change any account's role, name and email, and delete an account on `/team` |

## 3. Scope

**In scope** — "Account sign-up, sign-in and manager/driver roles": sign-up, sign-in, sign-out, the current-session lookup, role gating of pages and API, the Team page.

**Out of scope**

- Password reset, email verification, "remember me" choices, sign-in with Google or any other service — not in the brief; deliberately not built.
- Changing one's own password or profile — not in the brief; deliberately not built.
- Which orders a role sees — the `orders` and `board` modules enforce it, using the role and account id this module provides.
- Creating driver logins by the manager ("admin area") — the owner declined it; drivers create their own account on `/sign-up` and the manager sets the role.
- Generic reading and writing of the `accounts` collection beyond what is stated here — `data` module.

## 4. Functional requirements

### 4.1 Account sign-up, sign-in and manager/driver roles

**Requirement AUTH-001 — Sign up with my own email and password**

*As a* visitor, *I want to* create an account with my name, email and password, *so that* I have a login of my own.

Behaviour:

1. `/sign-up` shows the heading "Create your account", the line "New accounts start as drivers. The manager can change that.", fields "Your name" (max 60), "Email" (max 100) and "Password, 8 characters or more" (max 100), a button "Create account", and "Already have one? Sign in" leading to `/sign-in`. Beside the form a card "A driver's day, in three taps" lists three numbered steps: "Open your stops on your phone", "Start with the one due first", "Press Mark delivered".
2. On submit the form checks, in this order of fields, and shows an error under each wrong field (focus goes to the first): name empty → "Type your name."; email not of the form `x@y.z` → "Type a full email address."; password shorter than 8 characters → "Use at least 8 characters.".
3. The server creates the account with the name trimmed, the email lower-cased and trimmed, and the password stored only as a salted hash. It never returns the password or its hash in any response.
4. The new account has role `driver`, except that it has role `manager` when no manager account that can sign in exists yet (so the first real sign-up on a new installation is the manager).
5. An email that already has an account (compared case-insensitively) is refused and the field shows "That email already has an account."; no second account is created.
6. On success the person is signed in at once and taken to `/today` (manager) or `/my-orders` (driver).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/sign-up` is open | The page loads | The heading, line, three fields, button, sign-in link and the three-step card are shown |
| AC-2 | All fields empty | The person presses "Create account" | "Type your name.", "Type a full email address." and "Use at least 8 characters." are shown and the name field has focus |
| AC-3 | Password of 7 characters | Submitted with a valid name and email | "Use at least 8 characters." is shown and no account is created |
| AC-4 | A manager that can sign in already exists | A new person signs up with valid entries | The account has role `driver` and the person lands on `/my-orders` |
| AC-5 | No manager that can sign in exists | A person signs up with valid entries | The account has role `manager` and the person lands on `/today` |
| AC-6 | An account with `kit@example.com` exists | Someone signs up with `KIT@example.com` | "That email already has an account." is shown under Email and the accounts count is unchanged |
| AC-7 | A successful sign-up | The accounts list is read afterwards by a manager | No password, hash or any form of them appears in the response |
| AC-8 | A name of 61 characters is sent straight to the server | The request is made | The server answers 422 naming the field `name` |

**Requirement AUTH-002 — Sign in**

*As a* signed-up person, *I want to* sign in with my email and password, *so that* I see my own screens.

Behaviour:

1. `/sign-in` shows the heading "Sign in", the line "Managers see the whole board. Drivers see their own stops.", fields "Email" and "Password", a button "Sign in", and "New here? Create an account" leading to `/sign-up`. Beside the form a card "One board for the whole team" / "The manager hands out stops. Each driver ticks them off." is shown.
2. An empty email shows "Type your email."; an empty password shows "Type your password." and focus goes to the first wrong field.
3. A wrong email or a wrong password gives the same single message for both ("That email and password do not match."), so the page never says which was wrong; it replaces the design's "No account uses that email.".
4. A correct pair starts a session held in an HTTP-only cookie and the server answers the person's `id`, `name`, `email` and `role`. The email is matched case-insensitively.
5. After sign-in a manager lands on `/today` and a driver on `/my-orders`.
6. The made-up members created as demo data have no password and can never sign in.
7. Only in demo mode (preview in the Studio, never on the running site) two sample-account buttons under the line "Sample accounts, shown while you preview" — labelled Manager and Driver — sign in as a sample manager and a sample driver without typing.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/sign-in` is open | The page loads | Heading, line, two fields, button, create-account link and the card are shown |
| AC-2 | Both fields empty | "Sign in" is pressed | "Type your email." and "Type your password." are shown |
| AC-3 | A manager account | Correct email and password are submitted | The person lands on `/today` and the page reload keeps them signed in |
| AC-4 | A driver account | Correct email and password are submitted | The person lands on `/my-orders` |
| AC-5 | An existing email, wrong password | Submitted | The one generic message is shown |
| AC-6 | An email with no account | Submitted | The same generic message, word for word, is shown |
| AC-7 | A made-up demo member | Any password is submitted for their email | The generic message is shown |
| AC-8 | The running site (not demo mode) | `/sign-in` is opened | The sample-account buttons are not shown |
| AC-9 | Demo mode | `/sign-in` is opened | The sample label and two buttons are shown |
| AC-10 | A successful sign-in | The response is read | It holds `id`, `name`, `email`, `role` and no password; the session cookie is HTTP-only |

**Requirement AUTH-003 — Session and sign-out**

*As a* signed-in person, *I want to* stay signed in on my phone and sign out when I choose, *so that* I do not sign in at every stop and nobody else uses my login.

Behaviour:

1. On every page load the app asks the server who is signed in; the answer is the person's `id`, `name`, `email`, `role`, or 401 when there is no valid session, in which case the app treats the person as signed out.
2. A session lasts 14 days from sign-in unless the person signs out first.
3. Signing out (in the board menu, the management layout, or the driver header) ends the session on the server, clears the cookie and shows `/`. The previous session cookie no longer works afterwards.
4. A role change made by a manager takes effect on the affected person's next request, with no need to sign in again.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in person | The page is reloaded | They are still signed in with the same name and role |
| AC-2 | No cookie | The session lookup is called | 401 |
| AC-3 | A signed-in person | They sign out and press Back | Protected pages show the access notice and the old cookie gets 401 |
| AC-4 | A session older than 14 days | Any protected call is made | 401 |
| AC-5 | A driver signed in on another device | A manager changes their role to manager | Their next session lookup answers role `manager` |

**Requirement AUTH-004 — Manager and driver roles, in the pages and in the API**

*As the* manager, *I want* drivers kept out of the manager's pages and data, *so that* each person sees only what is theirs.

Behaviour:

1. Pages `/today`, `/report`, `/orders`, `/orders/:id`, `/team` and `/settings` are for managers; `/my-orders` is for drivers. Anyone else opening them sees the access notice (see `site`). A page is never drawn first and hidden afterwards.
2. The API enforces the same: a call with no session gets 401; a call by a signed-in person of the wrong role gets 403 and no data.
3. Listing accounts is for managers only. A driver reading the accounts collection gets only their own account; reading another account by id gets 404. A driver learns another person's name only as the driver name on one of their own orders.
4. An account's email is visible to managers and to that person only.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A driver | Opens `/today` | The access notice for managers is shown and no board data was requested successfully |
| AC-2 | A manager | Opens `/my-orders` | The access notice for drivers is shown |
| AC-3 | No session | The accounts list is requested | 401 |
| AC-4 | A driver session | The accounts list is requested | Only the driver's own account is returned |
| AC-5 | A driver session | Another account is requested by id | 404 |
| AC-6 | A driver session | Any manager-only endpoint is called | 403 |

**Requirement AUTH-005 — Team page: change a person's role**

*As the* manager, *I want to* promote a driver or change someone's details on `/team`, *so that* the right people have the right access.

Behaviour:

1. `/team` shows the heading "Team", a search field "Search names and emails", a filter "Role" (Manager, Driver) and a table of accounts with Name, Email and Role. There is no "Add" button: accounts are created on `/sign-up`. The eight-person team fits on one page without paging controls beyond the design's.
2. A row's menu offers "Edit" and "Delete". Edit opens a dialog with name, email and role (Manager, Driver) and "Save changes"; the change shows in the table at once and holds after sign-out and sign-in.
3. Changing a role is manager-only. A manager promoted becomes able to open manager pages on their next request; a manager demoted loses them the same way.
4. The last manager that can sign in cannot be demoted or deleted; the dialog shows the server's message and nothing changes.
5. Delete asks "Delete <name>?" for confirmation. An account that owns orders (as driver) cannot be deleted; the server answers 409 and the page shows its message. A manager cannot delete their own account: the server answers 409 "You cannot delete your own account." (checked before the last-manager rule), the row stays and the page shows that message.
6. Searching by part of a name or email, and filtering by role, are answered by the database for any number of accounts.
7. An email changed to one that another account has is refused with 422 naming `email`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A manager | Opens `/team` | Heading, search, Role filter and a table of Name, Email, Role are shown, with no "Add" button |
| AC-2 | A table of 8 accounts | `/team` loads | All eight rows are visible without paging |
| AC-3 | A driver account | The manager sets its role to Manager and saves, signs out and in | `/team` still shows Manager for that account |
| AC-4 | A role change request | Sent with no session | 401 |
| AC-5 | A role change request | Sent by a driver | 403 and the role is unchanged |
| AC-6 | One manager that can sign in | The manager tries to set their own role to Driver | Refused; the role stays Manager and a message is shown |
| AC-7 | An account with orders | The manager deletes it | 409, the row remains and a message is shown |
| AC-8 | The text "ben" in search | Typed | Only accounts whose name or email contains "ben" (case and accents ignored) are listed |
| AC-9 | Role filter set to Driver | Applied | Only drivers are listed |
| AC-10 | An email already used by another account | Saved in Edit | 422 naming `email`, shown in the dialog |
| AC-11 | A manager, with another manager also able to sign in | They choose "Delete" on their own row and confirm | 409 "You cannot delete your own account."; the row stays, the message is shown and they remain signed in |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Sign-up or sign-in fields empty or malformed | The inline messages of AUTH-001/002; nothing saved |
| Boundary | Name 60, email 100, password 100 characters | Accepted; one more is refused, 422 naming the field |
| Boundary | Password of exactly 8 characters | Accepted |
| Conflict | Two sign-ups with the same email at the same moment | One succeeds; the other gets the "already has an account" message |
| Not permitted | No session / wrong role | 401 / 403 as in AUTH-004; pages show the access notice |
| Upstream failure | The server cannot be reached on sign-in or sign-up | The person stays on the form with their entries kept and is not signed in. The design draws no separate error state, so the form shows the server's or network message in the field area of the first field (open question below) |
| Not found | A role change for an account that does not exist | 404 |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| name | text | yes | 1–60 characters, trimmed |
| email | text | yes | 3–100 characters, lower-cased, unique |
| role | text | yes | `manager` or `driver`; default `driver` |
| password | secret | yes at sign-up | 8–100 characters; stored hashed; never returned |
| session | cookie | — | HTTP-only, 14 days |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Sign in (`/sign-in`) | Sign-in card with lilac scene | AUTH-002 | default; field errors; demo sample buttons (demo mode only) |
| Create account (`/sign-up`) | Sign-up card with three-step card | AUTH-001 | default; field errors |
| Team (`/team`) | Management list "Team" | AUTH-005 | default; empty ("Nothing here yet" / "Nothing matches those filters" with "Clear filters"); edit dialog; delete confirmation |

The scene beside both forms, drawn in the approved design, shows: a "Late" chip reading "N minutes past its time turns a stop yellow" (N is the grace minutes of the late rule), on desktop a chart "Deliveries, day by day" tagged "Example", and two chips "Delivered — Marked by the driver on their phone" and "No driver — Stays at the top until someone has it". N is read from the stored late rule; the chart is a fixed example.

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Security | Passwords stored only as salted, slow hashes; the session cookie is HTTP-only; no response contains a password or hash |
| Performance | Sign-in answers within 1 s when 8 accounts exist, on a 1 Mbps connection with a cold cache |
| Responsive | Sign-in and sign-up work from 320px with no horizontal scroll; `/team` from 390px |
| Accessibility | Every field has a label; errors are tied to their field; the first wrong field takes focus |
| Privacy | Stored personal data: name, email, hashed password — needed to identify who delivers what |

## 7. Dependencies and assumptions

- **Depends on:** `data` for the accounts table and its paged API; `site` for the access notice and menus.
- **Assumption:** the team is about eight people, so the Team list needs no paging beyond the table's own pager.
- **Assumption (accepted for the owner):** sessions last 14 days; the last manager cannot be demoted or deleted; an account that owns orders cannot be deleted; the first sign-up with no manager able to sign in becomes the manager. The owner can reverse any of these.

| Open question | Proposed default | Who decides |
|---|---|---|
| What does the sign-in form say when the server cannot be reached? | The generic error shown under the form's first field: "Something went wrong. Try again." | Stakeholder |
| Should a manager be able to change a person's name and email, or only role? | All three (the design's dialog has all three) | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Account sign-up, sign-in and manager/driver roles | AUTH-001, AUTH-002, AUTH-003, AUTH-004, AUTH-005 | `test-cases/account-sign-up-sign-in-and-manager-driver-roles.md` |
