# Test cases — Manager orders: add, edit and assign to drivers

Module: `orders` · Story: `docs/orders/stories/manager-orders-add-edit-and-assign-to-drivers.md` · Requirements: ORD-001 to ORD-005 (`docs/orders/SRS.md`) · Contract: `docs/architecture/services/_base.md` §2.5, §3.12, §3.13, §3.15–3.17, §3.21

Risk level: **high**. The story writes orders, enforces roles (manager-only writes, driver denial), and drives the server-owned status and code allocation. Every role named in the SRS is covered: visitor (401), driver (403), manager (allowed).

## Conventions

- Business clock for every today-dependent case: `Given the business's clock reads 2026-12-31T09:00:00+07:00` (today = `2026-12-31`, business zone `Asia/Ho_Chi_Minh`).
- Sessions: "signed in as the manager" means the owner's manager account created at start (`MANAGER_EMAIL`); "signed in as driver Priya Nair" means a driver account with that name. The tester signs in through the page with the seeded credentials; secrets are never written here.
- Seed records are created with `set_db_state` where a case needs them and are removed afterwards: a driver account "Priya Nair" (role `driver`), a driver account "Sam Whitfield" (role `driver`), a second driver with 7 orders on the test date, and 45 orders dated 2026-12-31 for the paging cases.
- A request sent "directly" is a `fetch_url` call against the `/v1` API (the browser's `/api/v1` path, the edge strips `/api`).
- The 20-rows-per-page and 45-orders cases are about the table's own paging (`limit` 20), not the contract's maximum of 100.
- The late flag (`late`, `minutesPast`) is computed by the board's rule (BOARD-001). Where a case needs an order that is late, the tester sets its `dueBy` in the past with `set_db_state`; if the board story is not yet merged the server reports `late: ok` and the case is UNVERIFIED with that reason.

## Automated and manual coverage

Every case below is `Check:` one of `fetch_url`, `render_url`, `measure_styles` or `interact_page`. No case is `manual`: each interaction is `interact_page`, each visual fact is `measure_styles`, each response is `fetch_url`, each text the visitor reads is `render_url` or read after `interact_page`.

---

## ORD-001 — the orders table

**Scenario**: Orders page shows its title, search, four filters, actions and six columns (SC-1)
**Given**: signed in as the manager; the business's clock reads 2026-12-31T09:00:00+07:00; at least one order exists
**When**: `/orders` is opened
**Then**: the page shows the heading "Orders", the field "Search orders", the filters Day, Status, Timing and Driver, the buttons "Export all" and "New order", and the table headings Order, Customer, Driver, Status, Deliver by, Date
Traces: SC-1 (ORD-001 AC-1)
Check: render_url

**Scenario**: 45 orders page at 20 rows with three pages, the last page holding 5 (SC-2)
**Given**: signed in as the manager; 45 orders dated 2026-12-31 exist
**When**: `/orders` is opened, then the pager's page 3 is pressed
**Then**: page 1 shows 20 data rows and the footer reads 3 pages; page 3 shows exactly 5 data rows
Traces: SC-2 (ORD-001 AC-2)
Check: interact_page

**Scenario**: Searching "1109" brings an order that sat on page 3 to page 1 (SC-3, code)
**Given**: signed in as the manager; 45 orders exist and order "#1109" is on page 3 of the default view
**When**: "1109" is typed in "Search orders"
**Then**: the table lists order "#1109" in its first row on page 1 of the result; the footer shows one page
Traces: SC-3 (ORD-001 AC-3)
Check: interact_page

**Scenario**: Search ignores case and accents and matches customer and address across every order (SC-3, customer and address)
**Given**: signed in as the manager; order "#1120" has customer "Café Lumière" and address "5 Rue des Pins"; 45 orders exist
**When**: "CAFE LUMIERE" is typed in "Search orders", the search is cleared and "rue des pins" is typed
**Then**: after the first entry the table lists "#1120" and no other order; after the second entry the table lists "#1120" and no other order
Traces: SC-3 (ORD-001 AC-3)
Check: interact_page

**Scenario**: Driver filter lists only that driver's orders across all pages (SC-4)
**Given**: signed in as the manager; drivers Priya Nair and Sam Whitfield have orders on 2026-12-31 and the Priya set spans more than one page
**When**: the Driver filter is set to "Priya Nair"
**Then**: every listed row's Driver cell reads "Priya Nair"; the pager counts pages over Priya's orders only, and paging to the last page keeps every row Priya's
Traces: SC-4 (ORD-001 AC-4)
Check: interact_page

**Scenario**: Status "No driver" lists only orders without a driver (SC-5)
**Given**: signed in as the manager; orders exist in all three statuses (No driver, Assigned, Delivered)
**When**: the Status filter is set to "No driver"
**Then**: every listed row's Status badge reads "No driver"; no row reads "Assigned" or "Delivered"
Traces: SC-5 (ORD-001 AC-5)
Check: interact_page

**Scenario**: Timing "Late" lists only orders the server flags late (SC-6)
**Given**: signed in as the manager; the business's clock reads 2026-12-31T09:00:00+07:00; an open order dated 2026-12-31 with dueBy "08:00" exists and is flagged late by the server; an open order with dueBy "10:00" exists and is not late
**When**: the Timing filter is set to "Late"
**Then**: the table lists the 08:00 order, shows the "Late" tag on it, and does not list the 10:00 order
Traces: SC-6 (ORD-001 AC-6)
Check: interact_page

**Scenario**: Pressing the Customer heading twice sorts ascending then descending across all pages (SC-7)
**Given**: signed in as the manager; 45 orders exist with customers whose first and last alphabetical values fall on different pages
**When**: the Customer heading is pressed once, its first row is read, then the heading is pressed again and its first row is read
**Then**: after one press the first row is the alphabetically first customer across all 45 orders; after two presses the first row is the alphabetically last customer across all 45 orders
Traces: SC-7 (ORD-001 AC-7)
Check: interact_page

**Scenario**: The address carries filters, sort, page and rows per page; a copied link opens the same view (SC-8)
**Given**: signed in as the manager; 45 orders exist
**When**: Status is set to "Assigned", Customer sort is pressed once, page 2 is pressed and rows per page is set to 20, then the address is opened in a new tab
**Then**: the address contains the status, sort, page and rows-per-page values; the new tab shows the same filter, sort order and page 2 of the same list
Traces: SC-8 (ORD-001 AC-8)
Check: interact_page

**Scenario**: "Delivered late" is whole and not cut off at 390px (SC-9)
**Given**: signed in as the manager; at least one order is delivered late (dueBy in the past, deliveredAt after it); the viewport is 390px wide
**When**: `/orders` is opened and the row's "Delivered late" tag is measured
**Then**: the tag's text is "Delivered late" on one line; its scrollWidth is not greater than its clientWidth; the tag is fully inside the table's visible width
Traces: SC-9 (ORD-001 AC-9)
Check: measure_styles

**Scenario**: A filter that matches nothing shows "Nothing matches those filters" and "Clear filters" restores the list (SC-10)
**Given**: signed in as the manager; orders exist; no order has customer "Nonexistent Ltd"
**When**: "Nonexistent Ltd" is typed in "Search orders", then "Clear filters" is pressed
**Then**: while the search is set the page shows "Nothing matches those filters" and the button "Clear filters"; after pressing it the search field is empty and the table lists the orders again
Traces: SC-10 (ORD-001 AC-10)
Check: interact_page

**Scenario**: A driver opening the manager's list sees the access notice (SC-11, screen)
**Given**: signed in as driver Priya Nair
**When**: `/orders` is opened
**Then**: the page shows the manager access notice and does not show the table or the "New order" button
Traces: SC-11 (ORD-001 AC-11)
Check: render_url

**Scenario**: A driver's request to the orders list answers 403 (SC-11, API)
**Given**: signed in as driver Priya Nair
**When**: `GET /v1/orders` is sent
**Then**: the response status is 403 with `error.code` "PERMISSION_DENIED"
Traces: SC-11 (ORD-001 AC-11)
Check: fetch_url

**Scenario**: No orders in the database shows "Nothing here yet" (SC-12)
**Given**: signed in as the manager; the orders table holds no rows (`set_db_state` clears it)
**When**: `/orders` is opened
**Then**: the table area shows "Nothing here yet" and no data row
Traces: SC-12 (ORD-001 AC-12)
Check: render_url

**Scenario**: The Today board's delivered link lists an order dated yesterday and delivered today (SC-13)
**Given**: signed in as the manager; order "#1150" is dated 2026-12-30, is delivered at 2026-12-31T08:30:00+07:00 and is not late for the server's rule; the business's clock reads 2026-12-31T09:00:00+07:00
**When**: `/orders?status=delivered&deliveredOn=2026-12-31` is opened
**Then**: the table lists order "#1150" with the status "Delivered" and the Date cell "30 Dec 2026"
Traces: SC-13 (ORD-001 AC-13)
Check: render_url

**Scenario**: The `deliveredOn` filter answers over the recorded delivery day through the API (SC-13, API)
**Given**: the same data as the case above
**When**: `GET /v1/orders?status=delivered&deliveredOn=2026-12-31` is sent
**Then**: the response is 200 and `items` contains order "#1150"; `total` is 1 if no other order was delivered on 2026-12-31
Traces: SC-13 (ORD-001 AC-13)
Check: fetch_url

---

## ORD-002 — export as CSV

**Scenario**: "Export all" with 45 orders downloads 45 rows, ten headings and shows the notice (SC-14)
**Given**: signed in as the manager; 45 orders exist and no filter is set
**When**: "Export all" is pressed
**Then**: a file named `orders-2026-12-31.csv` is downloaded whose first line is the ten headings Order, Date, Deliver by, Customer, Address, What is in it, Driver, Status, Late, Note; it has 45 data rows; the page shows the notice "45 orders downloaded" and the notice has a close control
Traces: SC-14 (ORD-002 AC-1)
Check: interact_page

**Scenario**: The export file for 45 orders has 45 data rows and the header through the API (SC-14, API)
**Given**: signed in as the manager; 45 orders exist and no filter is set
**When**: `GET /v1/orders/export` is sent
**Then**: the response is 200 with `Content-Type` `text/csv; charset=utf-8`, the header `X-Row-Count` is "45", and the body has 46 lines (one header and 45 rows)
Traces: SC-14 (ORD-002 AC-1)
Check: fetch_url

**Scenario**: Export all respects the Driver filter (SC-15)
**Given**: signed in as the manager; driver Sam Whitfield has exactly 7 orders
**When**: `GET /v1/orders/export?driverId=<Sam's account id>` is sent
**Then**: the response is 200, `X-Row-Count` is "7", and the body has 8 lines
Traces: SC-15 (ORD-002 AC-2)
Check: fetch_url

**Scenario**: "Export these 20" writes the 20 on-screen rows with the same columns (SC-16)
**Given**: signed in as the manager; 45 orders exist; the table shows page 1 of 20 rows
**When**: "Export these 20" is pressed
**Then**: a CSV is downloaded with 20 data rows and the same ten headings as "Export all"
Traces: SC-16 (ORD-002 AC-3)
Check: interact_page

**Scenario**: "Export these 20" request carries the page and limit, and returns the same columns (SC-16, API)
**Given**: signed in as the manager; 45 orders exist
**When**: `GET /v1/orders/export?page=1&limit=20` is sent
**Then**: the response is 200, `X-Row-Count` is "20", and the first line is "Order,Date,Deliver by,Customer,Address,What is in it,Driver,Status,Late,Note" after the byte-order mark
Traces: SC-16 (ORD-002 AC-3)
Check: fetch_url

**Scenario**: An assigned order exports its driver's name and the status label (SC-17, assigned)
**Given**: signed in as the manager; order "#1201" with customer "Harbour Cafe" is assigned to "Sam Whitfield", status assigned, not late
**When**: `GET /v1/orders/export?code=%231201` is sent
**Then**: the single data row's Driver column is "Sam Whitfield", Status is "Assigned", and Late is "No"; no raw id or code such as `assigned` appears in the row
Traces: SC-17 (ORD-002 AC-4)
Check: fetch_url

**Scenario**: An order with no driver exports an empty Driver cell and the "No driver" label (SC-17, waiting)
**Given**: signed in as the manager; order "#1202" has no driver and status waiting
**When**: `GET /v1/orders/export?code=%231202` is sent
**Then**: the data row's Driver column is empty and Status is "No driver"
Traces: SC-17 (ORD-002 AC-5)
Check: fetch_url

**Scenario**: A customer beginning with `=` is neutralised in the file (SC-18)
**Given**: signed in as the manager; order "#1203" has customer `=SUM(A1)`
**When**: `GET /v1/orders/export?code=%231203` is sent
**Then**: the Customer column of the data row begins with `'` followed by `=SUM(A1)`; the cell does not begin with `=`
Traces: SC-18 (ORD-002 AC-6)
Check: fetch_url

**Scenario**: An address with a comma and a quote is quoted and parses back to the same text (SC-19)
**Given**: signed in as the manager; order "#1204" has address `12 Mill Lane, "Rear" door`
**When**: `GET /v1/orders/export?code=%231204` is sent
**Then**: the body begins with the UTF-8 byte-order mark (bytes EF BB BF); the Address field is `"12 Mill Lane, ""Rear"" door"` and, parsed as CSV, returns `12 Mill Lane, "Rear" door`
Traces: SC-19 (ORD-002 AC-7)
Check: fetch_url

**Scenario**: The footer has no "Export these" button when the page has no rows (SC-20)
**Given**: signed in as the manager; orders exist
**When**: a Search value matching no order ("zzz-no-such-order") is typed in "Search orders"
**Then**: the page shows "Nothing matches those filters" and no button named "Export these" is shown
Traces: SC-20 (ORD-002 AC-8)
Check: interact_page

---

## ORD-003 — add an order

**Scenario**: The New order dialog shows its seven fields, hint, buttons and today's date (SC-21)
**Given**: signed in as the manager; the business's clock reads 2026-12-31T09:00:00+07:00
**When**: "New order" is pressed on `/orders`
**Then**: the dialog title starts "New order #"; the fields are Customer, Address, Delivery date (value 2026-12-31), Deliver by with the hint "Leave empty for any time that day", What is in it, Driver (first option "No driver yet"), Note for the driver; the buttons "Cancel" and "Add order" are shown
Traces: SC-21 (ORD-003 AC-1)
Check: interact_page

**Scenario**: Empty Customer and Address show "This is needed" and nothing is saved (SC-22)
**Given**: signed in as the manager; the New order dialog is open with Customer and Address empty; the table holds 45 orders
**When**: "Add order" is pressed
**Then**: "This is needed" is shown under Customer and under Address; the dialog stays open; a `GET /v1/orders` total after closing is still 45
Traces: SC-22 (ORD-003 AC-2)
Check: interact_page

**Scenario**: An order without a driver is saved as "No driver" and the notice shows its code (SC-23)
**Given**: signed in as the manager; the highest code in use is "#1210"; the New order dialog is open
**When**: Customer "Harbour Cafe", Address "3 Quay Street" are typed, Driver stays "No driver yet", and "Add order" is pressed
**Then**: the dialog closes; the notice reads "#1211 added to the board"; the new row shows customer "Harbour Cafe" with the Status badge "No driver" and the Driver cell "No driver yet"
Traces: SC-23 (ORD-003 AC-3)
Check: interact_page

**Scenario**: An order with a driver is saved as "Assigned" with the driver's name (SC-24)
**Given**: signed in as the manager; driver "Priya Nair" exists; the New order dialog is open
**When**: Customer "Harbour Cafe", Address "3 Quay Street" are typed, Driver "Priya Nair" is chosen, and "Add order" is pressed
**Then**: the new row's Status badge reads "Assigned" and its Driver cell reads "Priya Nair"; the notice shows the saved code
Traces: SC-24 (ORD-003 AC-4)
Check: interact_page

**Scenario**: The new code is one above the highest in use (SC-25, after #1210)
**Given**: signed in as the manager; the highest code in use is "#1210"
**When**: `POST /v1/orders` is sent with customer "Harbour Cafe", address "3 Quay Street", date "2026-12-31" and no driver
**Then**: the response is 201, `Location` is `/v1/orders/<id>`, and the body's `code` is "#1211" and `status` is "waiting"
Traces: SC-25 (ORD-003 AC-5)
Check: fetch_url

**Scenario**: The first order ever gets #1001 (SC-25, empty table)
**Given**: signed in as the manager; the orders table holds no rows
**When**: `POST /v1/orders` is sent with customer "Harbour Cafe", address "3 Quay Street", date "2026-12-31"
**Then**: the response is 201 and the body's `code` is "#1001"
Traces: SC-25 (ORD-003 AC-5)
Check: fetch_url

**Scenario**: A customer of 61 characters sent directly is refused and the field is named (SC-26)
**Given**: signed in as the manager
**When**: `POST /v1/orders` is sent with customer of 61 "a" characters, address "3 Quay Street", date "2026-12-31"
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"customer","code":"TOO_LONG"}`; no order is created
Traces: SC-26 (ORD-003 AC-6)
Check: fetch_url

**Scenario**: A customer of exactly 60 characters is accepted and 61 is refused (SC-26, boundary)
**Given**: signed in as the manager
**When**: `POST /v1/orders` is sent once with a 60-character customer and once with a 61-character customer, both with a valid address and date
**Then**: the 60-character request answers 201; the 61-character request answers 422 naming `customer`
Traces: SC-26 (ORD-003 AC-6, ORD-003.2 maxima)
Check: fetch_url

**Scenario**: A driver's add is refused with 403 and no session with 401 (SC-27)
**Given**: signed in as driver Priya Nair
**When**: `POST /v1/orders` is sent with a valid body
**Then**: the response is 403 with `error.code` "PERMISSION_DENIED"; no order is created
Traces: SC-27 (ORD-003 AC-7)
Check: fetch_url

**Scenario**: A request with no session is refused with 401 (SC-27, visitor)
**Given**: no session cookie is sent
**When**: `POST /v1/orders` is sent with a valid body
**Then**: the response is 401 with `error.code` "UNAUTHENTICATED"; no order is created
Traces: SC-27 (ORD-003 AC-7)
Check: fetch_url

**Scenario**: Cancel closes the dialog and saves nothing (SC-28, Cancel)
**Given**: signed in as the manager; the table holds 45 orders; the New order dialog is open with Customer "Typed Ltd" and Address "1 Test Road" typed in
**When**: "Cancel" is pressed
**Then**: the dialog closes; the table still holds 45 orders and no row reads "Typed Ltd"
Traces: SC-28 (ORD-003 AC-8)
Check: interact_page

**Scenario**: Escape closes the dialog and saves nothing (SC-28, Escape)
**Given**: signed in as the manager; the table holds 45 orders; the New order dialog is open with Customer "Typed Ltd" and Address "1 Test Road" typed in
**When**: the Escape key is pressed
**Then**: the dialog closes; the table still holds 45 orders and no row reads "Typed Ltd"
Traces: SC-28 (ORD-003 AC-8)
Check: interact_page

**Scenario**: A "Deliver by" of 25:99 sent directly is refused and names dueBy (SC-29)
**Given**: signed in as the manager
**When**: `POST /v1/orders` is sent with a valid customer, address and date and `"dueBy":"25:99"`
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"dueBy","code":"INVALID_FORMAT"}`; no order is created
Traces: SC-29 (ORD-003 AC-9)
Check: fetch_url

**Scenario**: Two dialogs previewing #1211 saved in turn give #1211 and #1212 (SC-30)
**Given**: signed in as the manager in two browser tabs; the highest code in use is "#1210"; both tabs have the New order dialog open and both previews read "#1211"
**When**: tab A's dialog is filled (Customer "First Ltd", Address "1 A Road") and "Add order" is pressed; then tab B's dialog is filled (Customer "Second Ltd", Address "2 B Road") and "Add order" is pressed
**Then**: tab A's notice reads "#1211 added to the board"; tab B's notice reads "#1212 added to the board"; the table holds one order "#1211" for "First Ltd" and one order "#1212" for "Second Ltd"; no code appears twice
Traces: SC-30 (ORD-003 AC-10)
Check: interact_page

---

## ORD-004 — edit an order

**Scenario**: "Edit" on a row opens the nine-field dialog with current values; Status is not editable (SC-31)
**Given**: signed in as the manager; order "#1205" exists with customer "Harbour Cafe", address "3 Quay Street", driver "Priya Nair", dueBy "14:00", items "2 boxes", notes "Ring twice"
**When**: the row menu of "#1205" is opened and "Edit" is pressed
**Then**: the dialog is titled "Edit #1205" and shows the text "Changes show on the site as soon as they are saved."; it holds the fields Order, Customer, Address, Driver, Deliver by, Status, Delivery date, What is in it, Note for the driver with the values above; the Status field is read-only (not editable); the buttons "Cancel" and "Save changes" are shown
Traces: SC-31 (ORD-004 AC-1)
Check: interact_page

**Scenario**: A changed address shows in the table and on the order page and survives reload (SC-32)
**Given**: signed in as the manager; order "#1205" has address "3 Quay Street"
**When**: the edit dialog of "#1205" has its address changed to "9 Mill Road" and "Save changes" is pressed; `/orders/<id of #1205>` is then opened and reloaded
**Then**: the table row for "#1205" shows "9 Mill Road"; the order page shows the text "Saved." after the save and, after the reload, the address field reads "9 Mill Road"
Traces: SC-32 (ORD-004 AC-2, AC-9)
Check: interact_page

**Scenario**: The due time changed from 14:00 to 15:30 is stored on the order (SC-33)
**Given**: signed in as the manager; order "#1205" has dueBy "14:00" and driver "Priya Nair"
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"dueBy":"15:30"}`, then `GET /v1/orders/<id of #1205>` is sent
**Then**: the PUT answers 200 with `dueBy` "15:30"; the GET answers 200 with `dueBy` "15:30" and `driverName` "Priya Nair"
Traces: SC-33 (ORD-004 AC-3)
Check: fetch_url

**Scenario**: Emptying Customer in the edit dialog shows "Customer is needed" and saves nothing (SC-34)
**Given**: signed in as the manager; the edit dialog of "#1205" is open
**When**: the Customer field is emptied and "Save changes" is pressed
**Then**: "Customer is needed" is shown under the Customer field; the dialog stays open; a subsequent `GET /v1/orders/<id of #1205>` still returns the previous customer
Traces: SC-34 (ORD-004 AC-4)
Check: interact_page

**Scenario**: A code already used by another order is refused and the field named (SC-35)
**Given**: signed in as the manager; orders "#1205" and "#1206" exist
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"code":"#1206"}`
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"code","code":"ALREADY_USED"}`; `GET /v1/orders/<id of #1205>` still returns code "#1205"
Traces: SC-35 (ORD-004 AC-5)
Check: fetch_url

**Scenario**: An unknown order id opens the "not here" page with the back link (SC-36, page)
**Given**: signed in as the manager; no order has id `00000000-0000-4000-8000-000000000000`
**When**: `/orders/00000000-0000-4000-8000-000000000000` is opened
**Then**: the page shows "This record is not here", "It may have been deleted since the link was made." and a link "Back to the list"
Traces: SC-36 (ORD-004 AC-6)
Check: render_url

**Scenario**: An unknown order id answers 404 (SC-36, API)
**Given**: signed in as the manager; no order has id `00000000-0000-4000-8000-000000000000`
**When**: `GET /v1/orders/00000000-0000-4000-8000-000000000000` is sent
**Then**: the response is 404 with `error.code` "NOT_FOUND"
Traces: SC-36 (ORD-004 AC-6)
Check: fetch_url

**Scenario**: A driver's edit is refused with 403 (SC-37)
**Given**: signed in as driver Priya Nair; "#1205" is assigned to Priya
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"address":"Anywhere"}`
**Then**: the response is 403 with `error.code` "PERMISSION_DENIED"; a subsequent manager read of "#1205" still shows the previous address
Traces: SC-37 (ORD-004 AC-7)
Check: fetch_url

**Scenario**: An edit with no session is refused with 401 (SC-37, visitor)
**Given**: no session cookie is sent
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"address":"Anywhere"}`
**Then**: the response is 401 with `error.code` "UNAUTHENTICATED"
Traces: SC-37 (ORD-004.6)
Check: fetch_url

**Scenario**: A body with status "delivered" does not make the order delivered (SC-38)
**Given**: signed in as the manager; order "#1205" is open (status "Assigned" with driver Priya Nair)
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"status":"delivered"}`
**Then**: the response is 200 (the contract accepts and ignores the read-only `status` echo) and its `status` is "assigned"; `GET /v1/orders/<id of #1205>` returns `status` "assigned" and no delivery time; the order is not listed under "Delivered"
Traces: SC-38 (ORD-004 AC-8); contract §2.5 read-only echoes
Check: fetch_url

**Scenario**: A failed save while the database refuses connections keeps the dialog open with its entries (SC-39, page)
**Given**: signed in as the manager; the edit dialog of "#1205" is open with address changed to "9 Mill Road"; the database is taken away with `set_db_available` off
**When**: "Save changes" is pressed
**Then**: the dialog stays open with address "9 Mill Road" still in the field; a notice shows the server's message for an unavailable service; no row in the table shows "9 Mill Road"; the database is restored with `set_db_available` on afterwards
Traces: SC-39 (ORD-004 failure table, Upstream failure)
Check: interact_page

**Scenario**: A save while the database refuses connections answers 503 and changes nothing (SC-39, API)
**Given**: signed in as the manager; the database is taken away with `set_db_available` off
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"address":"9 Mill Road"}`
**Then**: the response is 503 with `error.code` "UNAVAILABLE"; after `set_db_available` is turned on, `GET /v1/orders/<id of #1205>` still returns the previous address
Traces: SC-39 (ORD-004 failure table, Upstream failure)
Check: fetch_url

---

## ORD-005 — assign orders to drivers

**Scenario**: Choosing a driver on a "No driver" order makes it "Assigned" (SC-40)
**Given**: signed in as the manager; order "#1207" has status "No driver"; driver "Priya Nair" exists
**When**: the edit dialog of "#1207" is opened, Driver is set to "Priya Nair" and "Save changes" is pressed
**Then**: the table row for "#1207" shows the Status badge "Assigned" and the Driver cell "Priya Nair"
Traces: SC-40 (ORD-005 AC-1)
Check: interact_page

**Scenario**: Clearing the driver makes the order "No driver" (SC-41)
**Given**: signed in as the manager; order "#1207" is assigned to "Priya Nair"
**When**: the edit dialog of "#1207" is opened, Driver is set to "No driver yet" and "Save changes" is pressed
**Then**: the table row for "#1207" shows the Status badge "No driver" and the Driver cell "No driver yet"
Traces: SC-41 (ORD-005 AC-2)
Check: interact_page

**Scenario**: A driver id that does not exist is refused and the field named (SC-42)
**Given**: signed in as the manager; no account has id `00000000-0000-4000-8000-000000000000`
**When**: `PUT /v1/orders/<id of #1207>` is sent with `{"driverId":"00000000-0000-4000-8000-000000000000"}`
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"driverId","code":"NOT_A_DRIVER"}`; the order is unchanged
Traces: SC-42 (ORD-005 AC-3)
Check: fetch_url

**Scenario**: The manager's own account id as driverId is refused (SC-43)
**Given**: signed in as the manager; the manager account's id is known from `GET /v1/auth/session`
**When**: `PUT /v1/orders/<id of #1207>` is sent with `{"driverId":"<manager account id>"}`
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"driverId","code":"NOT_A_DRIVER"}`; the order is unchanged
Traces: SC-43 (ORD-005 AC-4)
Check: fetch_url

**Scenario**: Changing the driver of a delivered order is refused with 409 and nothing changes (SC-44, API)
**Given**: signed in as the manager; order "#1208" is delivered to "Priya Nair"; driver "Sam Whitfield" exists
**When**: `PUT /v1/orders/<id of #1208>` is sent with `{"driverId":"<Sam's account id>"}`
**Then**: the response is 409 with `error.code` "CONFLICT" and `details[0].code` "DELIVERED_LOCKED", and `error.message` is exactly "A delivered order cannot be reassigned. Undo the delivery first."; `GET /v1/orders/<id of #1208>` still returns driver "Priya Nair" and status "delivered"
Traces: SC-44 (ORD-005 AC-5)
Check: fetch_url

**Scenario**: The same refusal is shown to the manager on the edit dialog (SC-44, page)
**Given**: signed in as the manager; order "#1208" is delivered to "Priya Nair"; the edit dialog of "#1208" is open
**When**: the Driver is set to "Sam Whitfield" and "Save changes" is pressed
**Then**: the notice shows exactly "A delivered order cannot be reassigned. Undo the delivery first."; the Driver field and the table still show "Priya Nair" after the dialog is closed
Traces: SC-44 (ORD-005 AC-5)
Check: interact_page

**Scenario**: After a delivery is undone, a driver change is accepted and the status is "Assigned" (SC-45)
**Given**: signed in as the manager; order "#1209" is set by `set_db_state` back to status "assigned" with no delivery time, driver "Priya Nair", and driver "Sam Whitfield" exists
**When**: `PUT /v1/orders/<id of #1209>` is sent with `{"driverId":"<Sam's account id>"}`
**Then**: the response is 200 with `status` "assigned" and `driverName` "Sam Whitfield"
Traces: SC-45 (ORD-005 AC-6)
Check: fetch_url

---

## Failure, boundary and permission behaviour (manager orders)

**Scenario**: A field one character past its maximum is refused on edit and the field named (boundary, SRS maxima)
**Given**: signed in as the manager; order "#1205" exists
**When**: `PUT /v1/orders/<id of #1205>` is sent once with `address` of 121 characters, once with `items` of 81, once with `notes` of 201, once with `code` of 13 characters
**Then**: each request answers 422 with `error.code` "VALIDATION_FAILED" and `details` naming, respectively, `address` (TOO_LONG), `items` (TOO_LONG), `notes` (TOO_LONG) and `code` (TOO_LONG); the order is unchanged
Traces: SC-35, SC-26 family (ORD-003.2, ORD-004.1 maxima; contract §2.5)
Check: fetch_url

**Scenario**: A key the contract does not define is refused with 422 and the key named (contract §2.5)
**Given**: signed in as the manager; order "#1205" exists
**When**: `PUT /v1/orders/<id of #1205>` is sent with `{"colour":"red"}`
**Then**: the response is 422 with `error.code` "VALIDATION_FAILED" and `details` contains `{"field":"colour","code":"UNKNOWN_FIELD"}`; the order is unchanged
Traces: contract (PUT /v1/orders/{id}, §2.5 collection writes)
Check: fetch_url

**Scenario**: A malformed body or wrong content type is refused with 400 (contract §2.3)
**Given**: signed in as the manager
**When**: `POST /v1/orders` is sent once with the body `{"customer":` (invalid JSON) and once with the valid body under `Content-Type: text/plain`
**Then**: each answers 400 with `error.code` "MALFORMED_REQUEST"; no order is created
Traces: contract (POST /v1/orders, §2.3)
Check: fetch_url

**Scenario**: An order id that is not a uuid answers 404 (contract §3)
**Given**: signed in as the manager
**When**: `GET /v1/orders/not-a-uuid` is sent
**Then**: the response is 404 with `error.code` "NOT_FOUND"
Traces: contract (GET /v1/orders/{id}, §3)
Check: fetch_url

**Scenario**: Two managers saving the same order: the later save wins and the earlier page shows it after refetch (conflict)
**Given**: signed in as the manager; order "#1205" has address "3 Quay Street"
**When**: `PUT /v1/orders/<id of #1205>` is sent with address "Manager A Road", then a second `PUT` with address "Manager B Road" is sent; then `GET /v1/orders/<id of #1205>` is sent
**Then**: both PUTs answer 200; the GET returns address "Manager B Road" and an `updated_at` later than the first PUT's
Traces: SC-32 family (ORD-004 failure table, Conflict; contract §3.17 notes)
Check: fetch_url

**Scenario**: The CSV export is refused for a driver with 403 (ORD-002 permission)
**Given**: signed in as driver Priya Nair
**When**: `GET /v1/orders/export` is sent
**Then**: the response is 403 with `error.code` "PERMISSION_DENIED"
Traces: SC-14 family (ORD-002; contract §3.21)
Check: fetch_url

---

## Not checked here

- ORD-006 Delete and the ORD-007 "Where it stands" panel with Mark delivered and Undo delivered: the follow-on item "Order record: delete and delivery panel".
- ORD-008 to ORD-011 driver view (`/my-orders`, deliver, undo, pending and failure states): the story "Driver view: my orders and mark delivered".
- The late rule itself and the Today board's queues, assign-from-board and `late` / `minutesPast` values: the story "Today board with late orders flag and late rule". Cases in this file that depend on a late order read the server's flag and are UNVERIFIED with that reason if the board story is not merged.
- Weekly totals and the weekly CSV: the story "Weekly report: totals, charts and export".
- Accounts, sign-in and the driver role's creation: the story "Account sign-up, sign-in and manager/driver roles".
- Two saves at the same instant: no instrument can make two requests land together. The sequential forms (SC-30, the last-write-wins case) are checked instead.
- The mobile "Delivered late" layout beyond the 390px measurement of SC-9, and the 1024px column move of ORD-001.2: not a criterion of this story's acceptance list; no case is written for them.

## Notes for TL review

- SC-38: the story says a body with `status: "delivered"` "does not make the order delivered". The contract (§2.5, read-only echoes) accepts `status` and ignores it, so the case expects 200 with status unchanged, not 400. Both readings keep the order undelivered; the case follows the contract.
- SC-44 and SC-45 use `set_db_state` to seed a delivered order and to undo it, because the undo endpoint belongs to the driver-view story. This is the arrangement the story's own assumptions name.
- Accent-insensitive search (SC-3) relies on the server's `q` parameter; the case uses the page's search box, which the contract maps to `q`.

## Coverage check against the story plan

| Criterion | Cases |
|---|---|
| SC-1 | Orders page shows its title, search, filters, actions and six columns |
| SC-2 | 45 orders page at 20 rows, three pages, last page 5 |
| SC-3 | Searching "1109" (code); accent/case-insensitive customer and address search |
| SC-4 | Driver filter across all pages |
| SC-5 | Status "No driver" filter |
| SC-6 | Timing "Late" filter |
| SC-7 | Customer heading sorts asc then desc across all pages |
| SC-8 | Address holds filters, sort, page; copied link opens the same view |
| SC-9 | "Delivered late" whole at 390px |
| SC-10 | No-match message and "Clear filters" |
| SC-11 | Driver sees access notice; API 403 |
| SC-12 | "Nothing here yet" |
| SC-13 | `deliveredOn` page and API |
| SC-14 | "Export all" 45 rows and notice; API 45 rows |
| SC-15 | Export all with Driver filter, 7 rows |
| SC-16 | "Export these 20" 20 rows; API page 1 limit 20 |
| SC-17 | Driver name and status label; no driver empty and "No driver" |
| SC-18 | `=SUM(A1)` neutralised |
| SC-19 | Comma and quote quoted; UTF-8 BOM |
| SC-20 | No "Export these" button on a page with no rows |
| SC-21 | New order dialog fields, hint, buttons, date |
| SC-22 | Empty Customer and Address show "This is needed" |
| SC-23 | No driver saved "No driver"; notice with code |
| SC-24 | Driver Priya Nair saved "Assigned" |
| SC-25 | Code after #1210 is #1211; first ever #1001 |
| SC-26 | Customer 61 refused with 422; 60 accepted |
| SC-27 | Driver 403; no session 401 |
| SC-28 | Cancel and Escape save nothing |
| SC-29 | dueBy "25:99" refused with 422 |
| SC-30 | Two dialogs previewing #1211 give #1211 and #1212 |
| SC-31 | Edit dialog nine fields, Status read-only |
| SC-32 | Address change in table and order page; survives reload; "Saved." |
| SC-33 | dueBy 14:00 to 15:30 stored |
| SC-34 | Empty Customer on edit: "Customer is needed", nothing saved |
| SC-35 | Code used by another order: 422 naming code |
| SC-36 | Unknown order id: "This record is not here" page; API 404 |
| SC-37 | Driver edit 403; no session 401 |
| SC-38 | status "delivered" in body does not deliver the order |
| SC-39 | Failed save: dialog stays open with entries; API 503; nothing half-saved |
| SC-40 | No driver to Assigned on choosing a driver |
| SC-41 | Clearing the driver gives No driver |
| SC-42 | Unknown driverId: 422 naming driverId |
| SC-43 | Manager's own account id as driverId: 422 naming driverId |
| SC-44 | Delivered order driver change: 409 with exact message, unchanged; shown on the dialog |
| SC-45 | After undo, driver change accepted, status Assigned |

Count: 45 of 45 criteria covered (SC-1 to SC-45), each with at least one case.
