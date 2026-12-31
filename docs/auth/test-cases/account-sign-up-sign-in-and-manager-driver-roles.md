# Test cases — Account sign-up, sign-in and manager/driver roles

Module: `auth` · Story: `docs/auth/stories/account-sign-up-sign-in-and-manager-driver-roles.md` · Requirements: AUTH-001 to AUTH-005 (`docs/auth/SRS.md`) · Contract: `docs/architecture/services.md` §2.3, §3.2–3.9

Risk level: **high**. The story creates accounts, starts sessions and decides who can change roles and delete people, so every denial path is covered, not only the happy path.

Where the story plan and the contract disagree, the contract is followed and the difference is listed under "Conflicts with the story" at the end.

Endpoints used by these cases (from the contract):
- `POST /v1/auth/sign-up` — 201 with `Set-Cookie: runsheet_session`, body Session
- `POST /v1/auth/sign-in` — 200 with cookie, body Session
- `POST /v1/auth/sign-out` — 204, cookie cleared
- `GET /v1/auth/session` — 200 Session, or 401
- `GET /v1/accounts` — 200 `{items, total, page, limit}`; a driver gets only their own account
- `GET /v1/accounts/{id}` — 200 Account; 404 for a driver asking for another person
- `PUT /v1/accounts/{id}` — manager only; 401 / 403 / 404 / 409 / 422 as in the contract
- `DELETE /v1/accounts/{id}` — manager only; 204, or 409 with `SELF_DELETE`, `LAST_MANAGER` or `HAS_ORDERS`

Accounts used in the Givens are made by the tester through `POST /v1/auth/sign-up`, and the demo-data state by `set_db_state`. The emails carry `{{unique}}` so a repeated run does not collide.

## Sign-up (AUTH-001)

**Scenario**: Sign-up page shows the heading, line, fields, button, sign-in link and the three-step card
**Given**: a visitor with no session opens `/sign-up`
**When**: the page loads
**Then**: the heading "Create your account", the line "New accounts start as drivers. The manager can change that.", the fields "Your name", "Email" and "Password, 8 characters or more", the button "Create account", the link "Already have one? Sign in" and the card "A driver's day, in three taps" with the steps "Open your stops on your phone", "Start with the one due first" and "Press Mark delivered" are all visible
Traces: SC-1 (AUTH-001 AC-1)
Check: render_url

**Scenario**: Submitting empty fields shows three field errors and focuses the name field
**Given**: a visitor opens `/sign-up` with all fields empty
**When**: the person presses "Create account"
**Then**: "Type your name." is shown under "Your name", "Type a full email address." under "Email" and "Use at least 8 characters." under the password field, and the focused element is the "Your name" field
Traces: SC-2 (AUTH-001 AC-2)
Check: interact_page

**Scenario**: A 7-character password is refused and no account is created
**Given**: a visitor opens `/sign-up` and types the name "Ana Test", the email "ana.{{unique}}@example.com" and the password "1234567" (7 characters)
**When**: the person presses "Create account"
**Then**: "Use at least 8 characters." is shown under the password field, the person stays on `/sign-up`, and a `GET /v1/accounts` answered by a manager session does not list "ana.{{unique}}@example.com"
Traces: SC-3 (AUTH-001 AC-3)
Check: interact_page

**Scenario**: A password of exactly 8 characters is accepted by the server
**Given**: no account exists with the email "eight.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-up` is sent with `{"name":"Eight","email":"eight.{{unique}}@example.com","password":"12345678"}`
**Then**: the answer is 201 and the body holds the new account's role; a repeated `GET /v1/auth/session` with the returned cookie answers 200
Traces: SC-3 (AUTH-001 AC-3); contract §3.2
Check: fetch_url

**Scenario**: A password of 7 characters sent directly is refused with 422 naming the password field
**Given**: no account exists with the email "short.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-up` is sent with `{"name":"Short","email":"short.{{unique}}@example.com","password":"1234567"}`
**Then**: the answer is 422 `VALIDATION_FAILED` with `details` containing `{"field":"password","code":"TOO_SHORT"}`, and no account is created for that email
Traces: SC-3 (AUTH-001 AC-3); contract §3.2
Check: fetch_url

**Scenario**: The sign-up boundary values are accepted: name 60, email 100, password 100 characters
**Given**: no account exists with an email of exactly 100 characters, built as a local part of letters followed by "{{unique}}@example.com" and padded with letters so the total is 100 characters
**When**: `POST /v1/auth/sign-up` is sent with a name of exactly 60 characters, that 100-character email, and a password of exactly 100 characters
**Then**: the answer is 201 and the stored name is the 60 characters unchanged
Traces: SC-8 (AUTH-001 AC-8, boundary)
Check: fetch_url

**Scenario**: A name of 61 characters sent directly is refused with 422 naming the field name
**Given**: no account exists with the email "long.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-up` is sent with a name of 61 characters, the email "long.{{unique}}@example.com" and the password "longpass123"
**Then**: the answer is 422 `VALIDATION_FAILED` with `details` containing `{"field":"name","code":"TOO_LONG"}` and no account is created
Traces: SC-8 (AUTH-001 AC-8)
Check: fetch_url

**Scenario**: An email of 101 characters and a password of 101 characters are each refused with 422 naming their field
**Given**: no account exists with either email used here
**When**: `POST /v1/auth/sign-up` is sent once with an email of 101 characters and a valid name and password, and once with a password of 101 characters and a valid name and email
**Then**: each answer is 422 `VALIDATION_FAILED`, the first with `details` naming `email` and the second with `details` naming `password`
Traces: SC-8 (AUTH-001 AC-8, boundary)
Check: fetch_url

**Scenario**: A sign-up that sends a `role` field is refused with 400, so a visitor cannot choose manager
**Given**: no manager that can sign in exists yet
**When**: `POST /v1/auth/sign-up` is sent with `{"name":"Role Try","email":"roletry.{{unique}}@example.com","password":"longpass123","role":"manager"}`
**Then**: the answer is 400 `MALFORMED_REQUEST` with `details` containing `{"field":"role","code":"UNKNOWN_FIELD"}`, and no account is created
Traces: SC-5 (AUTH-001 AC-5); contract §3.2 and §2.3.1
Check: fetch_url

**Scenario**: The sign-up name and email are stored trimmed, and the email lower-cased
**Given**: no account exists with the email "mixed.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-up` is sent with the name "  Mixed Case  " and the email "  MIXED.{{unique}}@Example.COM  " and a valid password
**Then**: the answer is 201 and the body holds the name "Mixed Case" and the email "mixed.{{unique}}@example.com"
Traces: SC-9 (AUTH-001 AC-6)
Check: fetch_url

**Scenario**: With a manager able to sign in already present, a new sign-up is a driver and lands on My orders
**Given**: a manager account "Lead {{unique}}" exists with a password, created by `POST /v1/auth/sign-up` on a fresh database, and a visitor has no session
**When**: the visitor opens `/sign-up`, types the name "Driver {{unique}}", the email "driver.{{unique}}@example.com" and the password "longpass123", and presses "Create account"
**Then**: the page goes to `/my-orders`, and a `GET /v1/auth/session` answers the new person with role `driver`
Traces: SC-4 (AUTH-001 AC-4)
Check: interact_page

**Scenario**: With no manager able to sign in, a sign-up becomes the manager and lands on Today
**Given**: the database holds no account with role `manager` that has a password (set_db_state removes them, or the database is fresh), and a visitor has no session
**When**: the visitor opens `/sign-up`, types the name "First {{unique}}", the email "first.{{unique}}@example.com" and the password "longpass123", and presses "Create account"
**Then**: the page goes to `/today`, and a `GET /v1/auth/session` answers the new person with role `manager`
Traces: SC-5 (AUTH-001 AC-5)
Check: interact_page

**Scenario**: A second sign-up with the same email in different case is refused with the field message and no account is added
**Given**: an account exists with the email "kit.{{unique}}@example.com", and a visitor opens `/sign-up` and the accounts count is recorded by a manager session
**When**: the visitor types the name "Kit Again", the email "KIT.{{unique}}@example.com" (upper case) and the password "longpass123", and presses "Create account"
**Then**: "That email already has an account." is shown under the Email field, and the accounts count read by the manager session is unchanged
Traces: SC-6 (AUTH-001 AC-6)
Check: interact_page

**Scenario**: The API refuses a duplicate email with 409 EMAIL_TAKEN naming the email field
**Given**: an account exists with the email "dup.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-up` is sent with the email "DUP.{{unique}}@example.com" in upper case and a valid name and password
**Then**: the answer is 409 `CONFLICT` with `details` containing `{"field":"email","code":"EMAIL_TAKEN"}`, and no second account is created
Traces: SC-6 (AUTH-001 AC-6); contract §3.2
Check: fetch_url

**Scenario**: A sign-up response never contains the password or a hash
**Given**: a visitor sends a valid sign-up
**When**: `POST /v1/auth/sign-up` answers, and then `GET /v1/accounts` is answered for a manager session
**Then**: neither response body contains the key `password`, a `password_hash` key, nor any string that starts with `$2` (the bcrypt prefix) or equals the submitted password
Traces: SC-7 (AUTH-001 AC-7)
Check: fetch_url

## Sign-in (AUTH-002)

**Scenario**: Sign-in page shows the heading, line, fields, button, create-account link and the card
**Given**: a visitor with no session opens `/sign-in`
**When**: the page loads
**Then**: the heading "Sign in", the line "Managers see the whole board. Drivers see their own stops.", the fields "Email" and "Password", the button "Sign in", the link "New here? Create an account" and the card "One board for the whole team" with "The manager hands out stops. Each driver ticks them off." are all visible
Traces: SC-10 (AUTH-002 AC-1)
Check: render_url

**Scenario**: Pressing Sign in with both fields empty shows two messages and focuses the email field
**Given**: a visitor opens `/sign-in` with both fields empty
**When**: the person presses "Sign in"
**Then**: "Type your email." is shown under Email, "Type your password." under Password, and the focused element is the Email field
Traces: SC-11 (AUTH-002 AC-2)
Check: interact_page

**Scenario**: A manager signs in and lands on Today, and a reload keeps them signed in
**Given**: a manager account "mgr.{{unique}}@example.com" with the password "longpass123" exists
**When**: the visitor opens `/sign-in`, types that email and password, presses "Sign in", then reloads the page
**Then**: the page is at `/today` after sign-in, and after the reload it is still at `/today` with the manager's name shown and no sign-in form
Traces: SC-12 (AUTH-002 AC-3)
Check: interact_page

**Scenario**: A driver signs in and lands on My orders
**Given**: a driver account "drv.{{unique}}@example.com" with the password "longpass123" exists
**When**: the visitor opens `/sign-in`, types that email and password, and presses "Sign in"
**Then**: the page is at `/my-orders`
Traces: SC-13 (AUTH-002 AC-4)
Check: interact_page

**Scenario**: An existing email with a wrong password shows the one generic message
**Given**: a driver account "wrongpw.{{unique}}@example.com" with the password "longpass123" exists
**When**: the visitor types that email and the password "not-the-password" and presses "Sign in"
**Then**: "That email and password do not match." is shown, the person stays on `/sign-in`, and the password field is still filled in
Traces: SC-14 (AUTH-002 AC-5)
Check: interact_page

**Scenario**: The API answers the wrong password with 401 and the generic message
**Given**: a driver account "wrongapi.{{unique}}@example.com" with the password "longpass123" exists
**When**: `POST /v1/auth/sign-in` is sent with that email and the password "not-the-password"
**Then**: the answer is 401 `UNAUTHENTICATED` with the message "That email and password do not match.", no `Set-Cookie` header is sent, and the body holds no password
Traces: SC-14 (AUTH-002 AC-5); contract §3.3
Check: fetch_url

**Scenario**: An unknown email shows the same message word for word as a wrong password
**Given**: no account exists with the email "nobody.{{unique}}@example.com"
**When**: the visitor types that email and the password "longpass123" and presses "Sign in"
**Then**: "That email and password do not match." is shown, the same text shown for a wrong password in the previous case
Traces: SC-15 (AUTH-002 AC-6)
Check: interact_page

**Scenario**: An unknown email gets the same 401 body as a wrong password
**Given**: no account exists with the email "nobody2.{{unique}}@example.com"
**When**: `POST /v1/auth/sign-in` is sent with that email and the password "longpass123"
**Then**: the answer is 401 `UNAUTHENTICATED` with the message "That email and password do not match.", identical in code, message and shape to the wrong-password answer
Traces: SC-15 (AUTH-002 AC-6); contract §3.3
Check: fetch_url

**Scenario**: A demo member with no password cannot sign in with any password
**Given**: a demo member exists with an email (the seed row with `source` "demo" and no password hash, read by a manager from `GET /v1/accounts`)
**When**: the visitor types that member's email and the password "longpass123" and presses "Sign in"
**Then**: "That email and password do not match." is shown and the person is not signed in
Traces: SC-16 (AUTH-002 AC-7)
Check: interact_page

**Scenario**: The sign-in API answers 401 for a demo member with any password
**Given**: a demo member exists with an email (seed row with `source` "demo" and no password hash)
**When**: `POST /v1/auth/sign-in` is sent with that email and the password "longpass123"
**Then**: the answer is 401 `UNAUTHENTICATED` with "That email and password do not match." and no `Set-Cookie` header
Traces: SC-16 (AUTH-002 AC-7); contract §3.3
Check: fetch_url

**Scenario**: The running site does not show the sample-account buttons
**Given**: the site is running in its normal mode (not the Studio preview)
**When**: a visitor opens `/sign-in`
**Then**: the text "Sample accounts, shown while you preview" is not shown and no button labelled "Manager" or "Driver" is on the page
Traces: SC-17 (AUTH-002 AC-8)
Check: interact_page

**Scenario**: In demo mode the sample label and two buttons sign in without typing
**Given**: the app runs in demo mode (the Studio preview, where the sample accounts are enabled)
**When**: a visitor opens `/sign-in`, sees the label, presses the "Driver" sample button
**Then**: the label "Sample accounts, shown while you preview" and the buttons "Manager" and "Driver" are shown before the press, and after it the page is at `/my-orders`
Traces: SC-18 (AUTH-002 AC-9)
Check: interact_page

**Scenario**: Sign-in response holds the four fields, no password, an HTTP-only cookie
**Given**: a manager account "resp.{{unique}}@example.com" with the password "longpass123" exists
**When**: `POST /v1/auth/sign-in` is sent with that email and password
**Then**: the answer is 200, the body holds `id`, `name`, `email` and `role` and no `password` or hash key, and the `Set-Cookie` header for `runsheet_session` contains `HttpOnly` and `SameSite=Lax`
Traces: SC-19 (AUTH-002 AC-10); contract §3.3
Check: fetch_url

**Scenario**: Sign-in matches the email case-insensitively
**Given**: a driver account "casey.{{unique}}@example.com" with the password "longpass123" exists
**When**: `POST /v1/auth/sign-in` is sent with the email "CASEY.{{unique}}@EXAMPLE.com" and the same password
**Then**: the answer is 200 and the body's `email` is "casey.{{unique}}@example.com"
Traces: SC-19 (AUTH-002 AC-10)
Check: fetch_url

**Scenario**: Sign-in with an empty email or password is refused with 422 REQUIRED
**Given**: no session exists
**When**: `POST /v1/auth/sign-in` is sent once with an empty email and a password, and once with an email and an empty password
**Then**: each answer is 422 `VALIDATION_FAILED` with `details` containing `{"code":"REQUIRED"}` for the empty field, and no session cookie is set
Traces: SC-11 (AUTH-002 AC-2); contract §3.3
Check: fetch_url

**Scenario**: Sign-in with an unknown field is refused with 400
**Given**: a driver account "unk.{{unique}}@example.com" with the password "longpass123" exists
**When**: `POST /v1/auth/sign-in` is sent with that email, that password and an extra field `"remember":true`
**Then**: the answer is 400 `MALFORMED_REQUEST` with `details` containing `{"field":"remember","code":"UNKNOWN_FIELD"}`, and no session cookie is set
Traces: contract §3.3 and §2.3 (rule for undefined fields); AUTH-002 "remember me" is not built
Check: fetch_url

**Scenario**: With the server unreachable, sign-in keeps the entries and shows the network message under the first field
**Given**: the visitor has typed the email "net.{{unique}}@example.com" and the password "longpass123" on `/sign-in`, and the backend has been stopped so the gateway answers 502
**When**: the person presses "Sign in"
**Then**: "Something went wrong. Try again." is shown in the field area of the Email field, the email and password values are still in their fields, the person stays on `/sign-in`, and no session is set
Traces: story assumption (network-failure message); SRS AUTH-002 failure table
Check: interact_page

**Scenario**: With the server unreachable, sign-up keeps the entries and shows the network message under the first field
**Given**: a visitor has typed the name "Net Up", the email "netup.{{unique}}@example.com" and the password "longpass123" on `/sign-up`, and the backend has been stopped so the gateway answers 502
**When**: the person presses "Create account"
**Then**: "Something went wrong. Try again." is shown in the field area of the "Your name" field, the three entries are still in their fields, the person stays on `/sign-up`, and no session is set
Traces: story assumption (network-failure message); SRS AUTH-001 failure table
Check: interact_page

## Session and sign-out (AUTH-003)

**Scenario**: A signed-in manager keeps the same name and role after a reload
**Given**: a manager account "Reload Mgr {{unique}}" with the password "longpass123" exists, and the visitor has signed in on `/sign-in`
**When**: the person reloads a manager page such as `/today`
**Then**: the page still shows "Reload Mgr {{unique}}" and the manager's pages, and the role is not shown as driver anywhere on the page
Traces: SC-20 (AUTH-003 AC-1)
Check: interact_page

**Scenario**: The session lookup with no cookie answers 401
**Given**: a request carries no `runsheet_session` cookie
**When**: `GET /v1/auth/session` is called
**Then**: the answer is 401 `UNAUTHENTICATED`
Traces: SC-21 (AUTH-003 AC-2); contract §3.5
Check: fetch_url

**Scenario**: With no session the app treats the person as signed out on a protected page
**Given**: a visitor has no session cookie
**When**: the visitor opens `/today`
**Then**: the access notice is shown with a link to sign in, and the page shows no board content
Traces: SC-21 (AUTH-003 AC-2)
Check: render_url

**Scenario**: After sign-out, the person is shown `/` and Back shows the access notice
**Given**: a driver account "out.{{unique}}@example.com" with the password "longpass123" is signed in on `/my-orders`
**When**: the person chooses sign-out in the driver header, and then presses the browser Back button
**Then**: the page is `/` after sign-out, and after Back the page shows the access notice for a signed-out person and no order content
Traces: SC-22 (AUTH-003 AC-3)
Check: interact_page

**Scenario**: After sign-out the old session cookie is refused with 401
**Given**: a driver has signed in and the cookie value `runsheet_session` is held from that sign-in
**When**: `POST /v1/auth/sign-out` is sent with the cookie, and then `GET /v1/auth/session` is sent with the same cookie
**Then**: the sign-out answer is 204 with a `Set-Cookie` that clears `runsheet_session`, and the session lookup answers 401 `UNAUTHENTICATED`
Traces: SC-22 (AUTH-003 AC-3); contract §3.4 and §3.5
Check: fetch_url

**Scenario**: A session older than 14 days is refused on a protected call
**Given**: a driver is signed in, and set_db_state moves that session's creation time back 15 days
**When**: `GET /v1/auth/session` is sent with the session cookie
**Then**: the answer is 401 `UNAUTHENTICATED`, and a `GET /v1/accounts/{id}` for the same person with the same cookie also answers 401
Traces: SC-23 (AUTH-003 AC-4); contract §3.5
Check: fetch_url

**Scenario**: A session 13 days old is still accepted
**Given**: a driver is signed in, and set_db_state moves that session's creation time back 13 days
**When**: `GET /v1/auth/session` is sent with the session cookie
**Then**: the answer is 200 with the driver's `id`, `name`, `email` and `role`
Traces: SC-23 (AUTH-003 AC-4, boundary)
Check: fetch_url

**Scenario**: After a manager changes a signed-in driver to manager, that driver's next session lookup shows manager
**Given**: a driver "Role Shift {{unique}}" is signed in on one cookie, and a manager is signed in on a second cookie
**When**: the manager sends `PUT /v1/accounts/{id}` for the driver with `{"role":"manager"}`, and then the driver's cookie sends `GET /v1/auth/session`
**Then**: the PUT answers 200 with role `manager`, and the session lookup answers 200 with role `manager`, with no sign-in in between
Traces: SC-24 (AUTH-003 AC-5)
Check: fetch_url

## Roles in the pages and the API (AUTH-004)

**Scenario**: A driver opening Today sees the manager access notice and no board content
**Given**: a driver is signed in on `/my-orders`
**When**: the driver opens `/today`
**Then**: the access notice for manager-only pages is shown, and no board content (no order table, no weekly figures) is on the page
Traces: SC-25 (AUTH-004 AC-1)
Check: render_url

**Scenario**: The same driver is refused every manager page
**Given**: a driver is signed in
**When**: the driver opens each of `/report`, `/orders`, `/team` and `/settings` in turn
**Then**: each page shows the manager access notice and no page content
Traces: SC-25 (AUTH-004 AC-1)
Check: render_url

**Scenario**: A manager opening My orders sees the driver access notice
**Given**: a manager is signed in
**When**: the manager opens `/my-orders`
**Then**: the access notice for driver-only pages is shown and no order content is on the page
Traces: SC-26 (AUTH-004 AC-2)
Check: interact_page

**Scenario**: A signed-out person opening a protected page sees the notice with a sign-in link
**Given**: no session exists
**When**: the visitor opens `/my-orders`
**Then**: the access notice is shown with a link whose text is a sign-in link leading to `/sign-in`
Traces: SC-26 (AUTH-004 AC-2)
Check: render_url

**Scenario**: The accounts list with no session answers 401
**Given**: no session cookie is sent
**When**: `GET /v1/accounts` is called
**Then**: the answer is 401 `UNAUTHENTICATED`
Traces: SC-27 (AUTH-004 AC-3); contract §3.6
Check: fetch_url

**Scenario**: A driver reading the accounts list gets only their own account, and no other email
**Given**: a driver "Scope {{unique}}" is signed in, and two other accounts exist
**When**: `GET /v1/accounts` is called with the driver's cookie
**Then**: the answer is 200 with `total` 1 and one item whose `id` is the driver's own id; the other two accounts' names and emails appear nowhere in the body
Traces: SC-28 (AUTH-004 AC-4); contract §3.6
Check: fetch_url

**Scenario**: A manager reading the accounts list sees every account's email
**Given**: a manager is signed in and at least one driver account exists with the email "seen.{{unique}}@example.com"
**When**: `GET /v1/accounts` is called with the manager's cookie
**Then**: the answer is 200 and the items include an account with the email "seen.{{unique}}@example.com"
Traces: SC-28 (AUTH-004 AC-4, email visibility)
Check: fetch_url

**Scenario**: A driver asking for another person's account by id gets 404
**Given**: a driver is signed in, and a different driver account exists with a known id
**When**: `GET /v1/accounts/{id}` is called with the first driver's cookie and the other account's id
**Then**: the answer is 404 `NOT_FOUND`, with no name or email in the body
Traces: SC-29 (AUTH-004 AC-5); contract §3.7
Check: fetch_url

**Scenario**: A driver calling a manager-only endpoint gets 403 and the data is unchanged
**Given**: a driver is signed in, and a different driver account exists with the known id
**When**: the driver calls `PUT /v1/accounts/{id}` with `{"role":"manager"}` for the other driver, and then `DELETE /v1/accounts/{id}` for that driver
**Then**: each answer is 403 `PERMISSION_DENIED`, and a manager's `GET /v1/accounts/{id}` for that driver still shows role `driver` and the account still exists
Traces: SC-30 (AUTH-004 AC-6); contract §3.8 and §3.9
Check: fetch_url

## Team page and role changes (AUTH-005)

**Scenario**: Team page shows the heading, search, Role filter and a table with Name, Email, Role, and no Add button
**Given**: a manager is signed in
**When**: the manager opens `/team`
**Then**: the heading "Team", the search field "Search names and emails", the filter "Role", and a table with the columns Name, Email and Role are visible, and no button labelled "Add" is on the page
Traces: SC-31 (AUTH-005 AC-1)
Check: render_url

**Scenario**: Eight accounts are all listed on one page without paging
**Given**: eight accounts exist (the manager and seven others made by `POST /v1/auth/sign-up`)
**When**: the manager opens `/team`
**Then**: eight table rows are visible, and the request made by the page is `GET /v1/accounts` with `total` 8 and all eight accounts in one answer
Traces: SC-32 (AUTH-005 AC-2)
Check: interact_page

**Scenario**: A driver promoted to manager by the Team edit dialog keeps the role after sign-out and sign-in
**Given**: a driver "Promote {{unique}}" exists and the manager is signed in on `/team`
**When**: the manager opens the row menu, chooses "Edit", sets Role to "Manager", presses "Save changes", then signs out, signs in again as the manager, and opens `/team`
**Then**: after "Save changes" the row shows Manager at once, and after the sign-out and sign-in `/team` still shows Manager for "Promote {{unique}}"
Traces: SC-33 (AUTH-005 AC-3)
Check: interact_page

**Scenario**: A role change request with no session answers 401
**Given**: no session cookie is sent
**When**: `PUT /v1/accounts/{id}` is called with `{"role":"manager"}` for any existing account
**Then**: the answer is 401 `UNAUTHENTICATED`, and the account's role is unchanged
Traces: SC-34 (AUTH-005 AC-4); contract §3.8
Check: fetch_url

**Scenario**: A role change by a driver answers 403 and leaves the role unchanged
**Given**: a driver "Denied {{unique}}" is signed in, and another driver "Target {{unique}}" exists
**When**: the first driver calls `PUT /v1/accounts/{id}` with `{"role":"manager"}` for "Target {{unique}}"
**Then**: the answer is 403 `PERMISSION_DENIED`, and a manager's `GET /v1/accounts/{id}` for "Target {{unique}}" shows role `driver`
Traces: SC-35 (AUTH-005 AC-5); contract §3.8
Check: fetch_url

**Scenario**: The only manager who can sign in cannot demote themselves; the dialog shows the server message and nothing changes
**Given**: exactly one manager account with a password exists and is signed in on `/team`
**When**: the manager opens "Edit" on their own row, sets Role to "Driver" and presses "Save changes"
**Then**: the dialog shows the server's message for the last manager, the dialog stays open, the row still shows Manager, and a `GET /v1/accounts/{id}` for that manager still shows role `manager`
Traces: SC-36 (AUTH-005 AC-6)
Check: interact_page

**Scenario**: The API refuses to demote the last manager with 409 LAST_MANAGER
**Given**: exactly one manager account with a password exists
**When**: that manager calls `PUT /v1/accounts/{id}` with `{"role":"driver"}` for their own id
**Then**: the answer is 409 `CONFLICT` with `details` containing `{"code":"LAST_MANAGER"}`, and the role remains `manager`
Traces: SC-36 (AUTH-005 AC-6); contract §3.8
Check: fetch_url

**Scenario**: The last manager cannot be deleted; the API answers 409 and the row stays
**Given**: exactly one manager account with a password exists, and a second signed-in manager is NOT present
**When**: a driver-less check is made by calling `DELETE /v1/accounts/{id}` for that last manager from a session that is not that manager's own (a second manager cannot exist, so the caller is a manager created by set_db_state and then removed; see Not checked here)
**Then**: the answer is 409 `CONFLICT`
Traces: SC-36 (AUTH-005 AC-6); contract §3.9
Check: fetch_url

**Scenario**: Deleting an account that owns orders is refused with 409 and the row stays
**Given**: a driver "Owner {{unique}}" exists and set_db_state gives that driver one order row, and the manager is signed in on `/team`
**When**: the manager opens "Delete" on the row of "Owner {{unique}}", reads "Delete Owner {{unique}}?", and presses the confirm button
**Then**: the page shows the server message for the refused delete, the row for "Owner {{unique}}" is still in the table, and a `GET /v1/accounts/{id}` for that driver still answers 200
Traces: SC-37 (AUTH-005 AC-7); contract §3.9 (`HAS_ORDERS`)
Check: interact_page

**Scenario**: Deleting an account with no orders removes the row after the confirmation
**Given**: a driver "Plain {{unique}}" exists with no orders, and the manager is signed in on `/team`
**When**: the manager opens "Delete" on the row of "Plain {{unique}}", reads "Delete Plain {{unique}}?", and presses the confirm button
**Then**: the row for "Plain {{unique}}" is no longer in the table, and a `GET /v1/accounts/{id}` for that driver answers 404
Traces: SC-37 (AUTH-005 AC-7)
Check: interact_page

**Scenario**: Searching "ben" lists only accounts whose name or email contains it, ignoring case and accents
**Given**: the accounts "Ben Carter {{unique}}" (email "ben.{{unique}}@example.com"), "Bénédicte Ruiz {{unique}}" (email "bn.{{unique}}@example.com") and "Ana Lopez {{unique}}" (email "ana.{{unique}}@example.com") exist, and the manager is on `/team`
**When**: the manager types "ben" into "Search names and emails"
**Then**: the table lists "Ben Carter {{unique}}" and "Bénédicte Ruiz {{unique}}" and does not list "Ana Lopez {{unique}}"
Traces: SC-38 (AUTH-005 AC-8)
Check: interact_page

**Scenario**: The search answer for "ben" comes from the database and matches accents
**Given**: the accounts from the previous case exist
**When**: `GET /v1/accounts?q=ben` is called with a manager's cookie
**Then**: the answer is 200 with `total` 2 and the items are "Ben Carter {{unique}}" and "Bénédicte Ruiz {{unique}}" only
Traces: SC-38 (AUTH-005 AC-8); contract §3.6
Check: fetch_url

**Scenario**: The Role filter set to Driver lists only drivers
**Given**: the manager is signed in on `/team` and at least one manager and one driver exist
**When**: the manager sets the filter "Role" to "Driver"
**Then**: every listed row shows Driver in the Role column and no row shows Manager
Traces: SC-39 (AUTH-005 AC-9)
Check: interact_page

**Scenario**: A search with no match shows the empty message and Clear filters restores the list
**Given**: the manager is signed in on `/team`
**When**: the manager types "zzqx-no-such-name" into "Search names and emails", then presses "Clear filters"
**Then**: "Nothing matches those filters" and the button "Clear filters" are shown while the search has no match, and after "Clear filters" the search field is empty and the rows are listed again
Traces: SC-39 (AUTH-005 AC-9); design state "empty" in the SRS section 5
Check: interact_page

**Scenario**: Saving an email already used by another account shows 422 ALREADY_USED in the dialog
**Given**: accounts "Mail A {{unique}}" (email "a.{{unique}}@example.com") and "Mail B {{unique}}" (email "b.{{unique}}@example.com") exist, and the manager opens "Edit" on "Mail B {{unique}}"
**When**: the manager types "a.{{unique}}@example.com" into Email and presses "Save changes"
**Then**: the dialog stays open and shows the message for the email already in use under the Email field, and the row for "Mail B {{unique}}" still shows "b.{{unique}}@example.com"
Traces: SC-40 (AUTH-005 AC-10); contract §3.8 (`ALREADY_USED`)
Check: interact_page

**Scenario**: The API refuses an email already used by another account with 422 naming email
**Given**: accounts "Mail C {{unique}}" (email "c.{{unique}}@example.com") and "Mail D {{unique}}" (email "d.{{unique}}@example.com") exist
**When**: a manager calls `PUT /v1/accounts/{id}` for "Mail D {{unique}}" with `{"email":"C.{{unique}}@example.com"}`
**Then**: the answer is 422 `VALIDATION_FAILED` with `details` containing `{"field":"email","code":"ALREADY_USED"}`
Traces: SC-40 (AUTH-005 AC-10); contract §3.8
Check: fetch_url

**Scenario**: A role change or edit of an account that does not exist answers 404
**Given**: a manager is signed in and the id "00000000-0000-0000-0000-000000000000" is not an account
**When**: `PUT /v1/accounts/00000000-0000-0000-0000-000000000000` is called with `{"role":"driver"}`
**Then**: the answer is 404 `NOT_FOUND`
Traces: SC-40 (AUTH-005 AC-10, not found); contract §3.8
Check: fetch_url

**Scenario**: A manager cannot delete their own row; the message shows and they stay signed in
**Given**: two manager accounts with passwords exist, and the first manager is signed in on `/team`
**When**: the first manager opens "Delete" on their own row, reads "Delete <own name>?", and presses the confirm button
**Then**: the page shows "You cannot delete your own account.", the row for the first manager is still in the table, and the first manager stays on `/team` signed in
Traces: SC-41 (AUTH-005 AC-11)
Check: interact_page

**Scenario**: The API answers a self-delete with 409 SELF_DELETE before the last-manager rule
**Given**: two manager accounts with passwords exist, and the first is signed in
**When**: the first manager calls `DELETE /v1/accounts/{id}` with their own id
**Then**: the answer is 409 `CONFLICT` with `details` containing `{"code":"SELF_DELETE"}` and the message "You cannot delete your own account.", and a `GET /v1/accounts/{id}` for that manager still answers 200
Traces: SC-41 (AUTH-005 AC-11); contract §3.9
Check: fetch_url

## Not checked here

Each line says what cannot be observed with the listed instruments and why. None of these is marked `manual`; they are not written as cases.

- **Two simultaneous sign-ups with the same email, one winning** (SRS AUTH-001 failure table; SC-6 second half) — the instruments send one request at a time; the unique index answer for the loser (409 `EMAIL_TAKEN`) is covered by the single duplicate case.
- **Two simultaneous first sign-ups both becoming manager** — the advisory-lock race in contract §3.2 needs two requests at the same instant. Covered only by the single-request case that the first sign-up is a manager.
- **The password stored as a salted (bcrypt) hash in the database** (SC-7 storage half) — no instrument reads the `accounts` table directly. The response half (no password or hash in any response) is covered.
- **The session token stored hashed in the `sessions` table** — same reason; the cookie's HTTP-only attribute is covered.
- **LAST_MANAGER on DELETE** (contract §3.9) — a caller must be a signed-in manager, and a signed-in manager is one who can sign in, so a last signable manager is always the caller and the SELF_DELETE rule answers first. The API path to LAST_MANAGER on delete is therefore not reachable by a signed-in request; the case that exercises the rule is the self-delete one.
- **Sign-in answers within 1 s on a 1 Mbps cold cache** (SRS §6 Performance) — no instrument sets network throttling or times a request.
- **The protected page is never drawn before the access notice** (AUTH-004 "never drawn first") — render_url reads the page after scripts run; the intermediate frame is not observable.
- **Rate limits** (`limits.SignUp` 10 per hour, `limits.SignIn` 20 per hour) — not a story acceptance criterion; the instruments could send the requests, but the cases are left out to keep the file within the criteria.
- **320px with no horizontal scroll (sign-in, sign-up) and 390px for `/team`** (SRS §6 Responsive) — not an SC-n criterion of this story; the design walk (`test_design_ui`) measures widths for every route.
- **Label and error association on every field** (SRS §6 Accessibility) — not an SC-n criterion here; the sign-in and sign-up cases read the focus target, which covers the first-wrong-field rule.
- **Demo mode cases** (SC-18) — need the Studio preview build; if the preview cannot be opened by the verifying role, those cases are UNVERIFIED for that reason only.

## Conflicts with the story and the SRS

1. **Session path.** The story says `GET /v1/session`; the contract (§3.5) defines `GET /v1/auth/session`. These cases use the contract path.
2. **Duplicate email status.** The SRS and the story describe only the field message. The contract answers 409 `CONFLICT` with `EMAIL_TAKEN`, not 422. The cases follow the contract for the API and keep the field message for the page.
3. **Listing accounts for drivers.** SRS AUTH-004.3 says "listing accounts is for managers only", while AUTH-004 AC-4 and contract §3.6 say a driver gets their own account only. These cases follow AC-4 and contract §3.6. Denials for drivers are covered on the manager-only writes (`PUT`, `DELETE`) with 403.
4. **Edit method.** The story and SRS say "edit"; the contract defines `PUT /v1/accounts/{id}` and not `PATCH`. The cases use `PUT`.
5. **Last-manager refusal status.** Neither the SRS nor the story gives a status; the contract gives 409 `CONFLICT` with `LAST_MANAGER`. The cases use it, and the dialog message is the server's.
6. **Undefined request fields.** The contract rejects `role` on sign-up and `remember` on sign-in with 400 `MALFORMED_REQUEST` / `UNKNOWN_FIELD`. The cases expect that rejection.

## Coverage of the story's acceptance criteria

| Criterion | Cases |
|---|---|
| SC-1 | Sign-up page shows heading, line, fields, button, link, card |
| SC-2 | Submitting empty sign-up fields |
| SC-3 | 7-character password page; 7-character API 422; 8-character API 201 |
| SC-4 | Sign-up with a manager present lands on `/my-orders` |
| SC-5 | Sign-up with no manager lands on `/today`; `role` field refused with 400 |
| SC-6 | Duplicate email page message; API 409 `EMAIL_TAKEN` |
| SC-7 | Sign-up and accounts-list responses hold no password or hash |
| SC-8 | Name 61 422; 60/100/100 accepted; email 101 and password 101 422 |
| SC-9 | Name and email stored trimmed and lower-cased |
| SC-10 | Sign-in page renders the heading, line, fields, button, link, card |
| SC-11 | Empty sign-in shows two messages and focuses Email; API empty fields 422 REQUIRED |
| SC-12 | Manager sign-in lands on `/today`; reload keeps the session |
| SC-13 | Driver sign-in lands on `/my-orders` |
| SC-14 | Wrong password: page message; API 401 |
| SC-15 | Unknown email: page message; API 401 identical body |
| SC-16 | Demo member cannot sign in: page message; API 401 |
| SC-17 | Running site shows no sample buttons |
| SC-18 | Demo mode shows the label and buttons, and Driver signs in |
| SC-19 | Sign-in response fields, no password, HttpOnly and SameSite cookie; email case-insensitive |
| SC-20 | Reload keeps the name and role |
| SC-21 | No cookie: 401; protected page shows notice to signed-out person |
| SC-22 | Sign-out then Back shows notice; old cookie gets 401 |
| SC-23 | 15-day session gets 401; 13-day session accepted |
| SC-24 | Manager change takes effect on the driver's next session lookup |
| SC-25 | Driver on `/today` and other manager pages sees the notice |
| SC-26 | Manager on `/my-orders` sees the notice; signed-out sees notice with sign-in link |
| SC-27 | Accounts list with no session: 401 |
| SC-28 | Driver list holds only their own account; manager sees emails |
| SC-29 | Driver asks for another account by id: 404 |
| SC-30 | Driver PUT and DELETE: 403, data unchanged |
| SC-31 | Team page heading, search, Role filter, table columns, no Add button |
| SC-32 | Eight rows visible without paging |
| SC-33 | Edit to Manager holds after sign-out and sign-in |
| SC-34 | Role change with no session: 401 |
| SC-35 | Role change by a driver: 403, role unchanged |
| SC-36 | Last manager demote refused in the dialog; API 409 `LAST_MANAGER` |
| SC-37 | Delete of an account with orders: 409 and row stays; delete with no orders removes the row |
| SC-38 | Search "ben" on the page; search answered by the database with accents ignored |
| SC-39 | Role filter Driver; empty results and Clear filters |
| SC-40 | Duplicate email in dialog 422 `ALREADY_USED`; API 422; missing account 404 |
| SC-41 | Self-delete message on the page; API 409 `SELF_DELETE` |

All 41 criteria have at least one case. Cases on the failure paths named in the requirements (wrong password, unknown email, demo member, expired session, sign-out then old cookie, driver denial, last manager, orders-owning delete, self-delete, duplicate email, network failure) each have their own case.

## Summary

- Cases: automated (`fetch_url`, `interact_page`, `render_url`) — every case. No case is marked `manual`.
- Risk: high. Denial and session paths are covered as their own cases.
- Ambiguity raised for the stakeholder: the status code of the last-manager refusal is not stated in the story; this file follows the contract's 409.
