# SRS — Orders

Module: `orders`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers two plan items: "Manager orders: add, edit and assign to drivers" (ORD-001 to ORD-007) and "Driver view: my orders and mark delivered" (ORD-008 to ORD-011). The late rule is specified once, in `board` (BOARD-001), and used here by reference.

## 1. Purpose

Orders are the product's one kind of record. The manager types them in, gives each a driver and an optional time, and finds and exports them; each driver sees on their phone only their own stops and marks each one delivered with one press. Without this module nobody can put work on the board or take it off.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in | Nothing: every call answers 401 |
| Manager | Role `manager` | List, search, filter, sort, export, add, edit, assign, delete (not delivered), mark delivered and undo any order |
| Driver | Role `driver` | See only own orders; mark own order delivered; undo own delivery. Nothing else; no edit of any field |

## 3. Scope

**In scope** — both plan items named above: `/orders`, `/orders/:id`, the "New order" dialog, `/my-orders`, and the business rules over orders.

**Out of scope**

- The Today board's queues, charts and the assign-from-the-board control — `board` (it uses the assign rule defined here, ORD-005).
- The weekly totals and the weekly CSV — `reports`.
- Who may sign in, roles, accounts — `auth`. Storage and the generic paged API — `data`.
- Photo or signature proof of delivery, the time and person recorded for audit with a photo, customer tracking links, driver-to-manager chat, a map, route planning — deliberately not built (the owner left them out). The delivery time and driver that are recorded (ORD-009) exist so that late and weekly totals can be counted, nothing more.
- Orders arriving from a shop system or a spreadsheet, and bulk upload — the brief's open question is answered "typed in by the manager" (the settings note "Typed in by the manager"); import is not built.

## 4. Functional requirements

### 4.1 Manager orders: add, edit and assign to drivers

**Requirement ORD-001 — The orders table: search, filter, sort, page**

*As the* manager, *I want to* find any order quickly, *so that* I can check or change it.

Behaviour:

1. `/orders` is titled "Orders". Above the table are a search field "Search orders", four filters — Day (Today, Yesterday, then each date that has orders, newest first, up to 31), Status (No driver, Assigned, Delivered), Timing (Late, On time), Driver (every driver by name) — and, when any is set, a "Clear" control; the top bar has "Export all" and "New order".
2. The table has columns Order (code), Customer, Driver (the driver's name, or "No driver yet" in grey), Status, Deliver by (the time, or "Any time"), Date (e.g. "31 Dec 2026"). Order, Customer, Driver, Status and Date sort ascending and descending when their heading is pressed. Below 1024px the Driver, Deliver by and Date columns move out of the table to the row's secondary view, as in the design.
3. The Status cell shows a badge: "No driver", "Assigned" or "Delivered"; an order the server says is late shows the yellow tag "Late" (an open order) or "Delivered late" (a delivered one), the latter never cut off or wrapped at 390px.
4. The table shows 20 rows a page with a footer: range text, "Rows per page" selector, "Export these N" and numbered pages. Search, filters, sort, page and rows per page are kept in the address, so a shared link opens the same view and Back returns to it.
5. Search matches order code, customer and address, accents and case ignored, over every order, not just the page on screen. Filters combine (AND). The Today board's links (`/orders?status=waiting`, `?status=delivered&deliveredOn=<today>`, `?driverId=<id>&date=<today>`) open with those filters set. `deliveredOn=<YYYY-MM-DD>` is a read-only filter the server answers over the recorded delivery day (BOARD-002.7), so it lists an order dated yesterday and delivered today.
6. A row opens `/orders/:id`; the row menu offers "Edit" and "Delete".
7. With no order at all the table shows "Nothing here yet"; with filters that match nothing it shows "Nothing matches those filters" and a "Clear filters" button that clears them.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A manager | Opens `/orders` | The title, search, four filters, "Export all", "New order" and the six columns are shown |
| AC-2 | 45 orders | `/orders` opens at 20 rows a page | Rows 1–20 show, the pager shows 3 pages, and page 3 shows 5 rows |
| AC-3 | An order with code "#1109" sits on page 3 | "1109" is typed in search | It appears on page 1 of the result |
| AC-4 | Orders for 3 drivers | The Driver filter is set to one driver | Only that driver's orders are listed, across all pages |
| AC-5 | Orders in all three statuses | The Status filter is "No driver" | Only orders without a driver are listed |
| AC-6 | Late and on-time open orders | Timing is "Late" | Only orders the server flags late are listed |
| AC-7 | Any list | Customer heading is pressed twice | Ascending, then descending by customer, across all pages |
| AC-8 | A filtered, page-2 view | The address is copied into a new tab | The same filters, sort and page open |
| AC-9 | An order delivered after its limit | The row is read at 390px wide | "Delivered late" is whole, not cut off |
| AC-10 | Filters that match nothing | The list is shown | "Nothing matches those filters" and "Clear filters" are shown; the button restores the list |
| AC-11 | A driver | Opens `/orders` | The access notice for managers is shown, and the API answers 403 |
| AC-12 | No orders in the database | The list is shown | "Nothing here yet" is shown |
| AC-13 | An order dated yesterday, delivered today | `/orders?status=delivered&deliveredOn=<today>` is opened | The order is listed |

**Requirement ORD-002 — Export the orders as CSV**

*As the* manager, *I want to* download the orders I am looking at, *so that* I can open them in a spreadsheet.

Behaviour:

1. "Export all" downloads every order that matches the current search and filters (not only the visible page) as `orders-<today's date>.csv`, then shows the notice "N orders downloaded" (closable).
2. "Export these N" in the table's footer downloads the N rows of the page on screen, with exactly the same columns and wording; it is shown only when the page has rows.
3. Both files have the header row Order, Date, Deliver by, Customer, Address, What is in it, Driver, Status, Late, Note, and one row per order. Driver is the driver's name (empty with no driver), Status is the label ("No driver", "Assigned", "Delivered"), Late is "Yes" or "No" from the server's late flag, never ids or raw codes such as `waiting`. This corrects the approved design's "Export these N", which wrote raw ids.
4. Text opens correctly in a spreadsheet: UTF-8 with a byte-order mark, commas, quotes and line breaks inside a value quoted; a value beginning with `=`, `+`, `-` or `@` is neutralised so the spreadsheet does not run it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 45 orders, no filter | "Export all" is pressed | A CSV with 45 data rows and the ten headings is downloaded, and "45 orders downloaded" is shown |
| AC-2 | 45 orders, Driver filter on a driver with 7 orders | "Export all" | 7 data rows |
| AC-3 | A table page of 20 rows | "Export these 20" | 20 data rows with the same columns as "Export all" |
| AC-4 | An assigned order for "Sam Whitfield" | Either export | The Driver cell is "Sam Whitfield" and the Status cell "Assigned" |
| AC-5 | An order with no driver | Either export | Driver is empty and Status "No driver" |
| AC-6 | A customer named `=SUM(A1)` | Either export | The cell is not executed when opened |
| AC-7 | An address with a comma and a quote | Either export | The value is quoted and parses back to the same text |
| AC-8 | A table with no rows | The footer is shown | No "Export these" button |

**Requirement ORD-003 — Add an order**

*As the* manager, *I want to* add an order and optionally give it a driver, *so that* work reaches the board.

Behaviour:

1. "New order" (on `/orders` and on `/today`) opens a dialog titled "New order #<code>", where <code> is only a preview: the next free code as the server reads it when the dialog opens, not reserved for this dialog. The dialog has fields Customer*, Address*, Delivery date* (starts at today), Deliver by (hint "Leave empty for any time that day"), What is in it, Driver (choice, first option "No driver yet", then each driver by name), Note for the driver, and buttons "Cancel" and "Add order".
2. Required fields left empty show "This is needed" under the field and nothing is saved. Fields stop at their maxima: customer 60, address 120, what is in it 80, note 200.
3. "Add order" saves. The server gives the order the next free code (a `#` and a number one above the highest in use, starting at `#1001`), makes its status "No driver" when no driver was chosen and "Assigned" when one was, and the dialog closes. The code is given at save, one order at a time, so two orders never share a code: when another manager saved an order after this dialog opened, the new order gets the next free code after theirs and the notice shows the code actually saved, not the preview. The new order is in the table straight away, and the notice "<code> added to the board" is shown.
4. "Cancel" or Escape closes the dialog and saves nothing.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The dialog | It is opened | All seven fields, "Cancel", "Add order" and the hint are shown; the date is today |
| AC-2 | The dialog | "Add order" is pressed with Customer and Address empty | "This is needed" is shown under both; no order is added |
| AC-3 | Customer "Harbour Cafe", address "3 Quay Street", no driver | "Add order" | An order with status "No driver" exists and "<code> added to the board" is shown |
| AC-4 | The same with driver "Priya Nair" | "Add order" | The order has status "Assigned" and Priya's name |
| AC-5 | Highest code is #1210 | An order is added | Its code is #1211 |
| AC-6 | A customer of 61 characters sent directly | The request is made | 422 naming `customer` |
| AC-7 | A driver session | An order is added | 403; no session → 401 |
| AC-8 | The dialog with entries | "Cancel" | Dialog closes, no order added |
| AC-9 | An order with a "Deliver by" of "25:99" sent directly | The request is made | 422 naming `dueBy` |
| AC-10 | Two managers open the dialog when the highest code is #1210 (both previews read #1211) | Both press "Add order", one after the other | The first order is #1211 and the second #1212; the second manager's notice reads "#1212 added to the board"; no code is used twice |

**Requirement ORD-004 — Edit an order**

*As the* manager, *I want to* correct an order, *so that* the driver gets the right address and time.

Behaviour:

1. The row menu's "Edit" opens a dialog "Edit <code>" with the text "Changes show on the site as soon as they are saved." and fields Order (code), Customer, Address, Driver, Deliver by, Status (shown, not editable), Delivery date, What is in it, Note for the driver, with "Cancel" and "Save changes". A required field emptied shows "<Label> is needed"; a too-long value shows "<Label> is at most N characters".
2. `/orders/:id` shows the same fields on a page titled "Orders" with a breadcrumb back to `/orders`, the order's code as heading, "Delete" and "Save changes", and "Saved." after a save. An id that does not exist shows "This record is not here", "It may have been deleted since the link was made." and "Back to the list".
3. Changes are saved on the server and show on `/today`, `/my-orders` and the table at once.
4. The order code is unique: a code already used by another order is refused with 422 naming `code`.
5. Editing a delivered order's address, time, items or note is allowed; changing its driver is refused (see ORD-005).
6. Only a manager may edit: 401 with no session, 403 for a driver. A driver's own order is never editable by that driver.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An order | "Edit" is chosen on its row | The dialog holds the nine fields with the order's values and the status is not editable |
| AC-2 | The edit dialog | The address is changed and saved | The table and `/orders/:id` show the new address |
| AC-3 | The edit dialog | The due time is changed from 14:00 to 15:30 | `/my-orders` of that driver shows "by 15:30" |
| AC-4 | The edit dialog | Customer is emptied and saved | "Customer is needed" and nothing is saved |
| AC-5 | Two orders | One is saved with the other's code | 422 naming `code` |
| AC-6 | `/orders/<unknown id>` | The page opens | "This record is not here" and "Back to the list" are shown |
| AC-7 | A driver session | A change is sent for any order | 403 |
| AC-8 | A body with `status: "delivered"` | An edit is sent | The status does not become delivered through this call |
| AC-9 | A saved order | `/orders/:id` is reloaded | The saved values are shown |

**Requirement ORD-005 — Assign orders to drivers**

*As the* manager, *I want to* give an order to a driver, change the driver or take it back, *so that* each stop has someone.

Behaviour:

1. The server alone decides status: no driver → "No driver" (`waiting`); a driver → "Assigned" (`assigned`); delivered stays "Delivered". A client cannot set status or the late flag.
2. Giving a driver on create or edit sets "Assigned"; clearing the driver sets "No driver".
3. `driverId` must be an existing account whose role is `driver`; any other value (unknown, or a manager's account) is refused with 422 naming `driverId`.
4. A delivered order's driver cannot be changed or cleared: the server answers 409 "A delivered order cannot be reassigned. Undo the delivery first." and nothing changes.
5. The same rule is used when the manager gives a waiting order a driver from the Today board (BOARD-004).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An order with no driver | A driver is chosen and saved | Status becomes "Assigned" |
| AC-2 | An assigned order | The driver is cleared and saved | Status becomes "No driver" |
| AC-3 | A driver id that does not exist | Saved | 422 naming `driverId` |
| AC-4 | The manager's own account id | Saved as `driverId` | 422 naming `driverId` |
| AC-5 | A delivered order | Its driver is changed | 409, driver unchanged |
| AC-6 | A delivered order | Undone, then its driver changed | Accepted; status "Assigned" with the new driver |

**Requirement ORD-006 — Delete an order**

*As the* manager, *I want to* remove an order made by mistake, *so that* it stops counting.

Behaviour:

1. "Delete" in the row menu, and on `/orders/:id`, asks "Delete <code>?" and deletes on confirmation; after deleting on `/orders/:id` the manager returns to `/orders`.
2. A delivered order cannot be deleted: the server answers 409 "A delivered order stays in the records." and the page shows that message; weekly totals depend on it.
3. 401 with no session, 403 for a driver.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An open order | "Delete" is confirmed | The order is gone from the table |
| AC-2 | An open order | "Delete" is asked then cancelled | The order remains |
| AC-3 | A delivered order | "Delete" is confirmed | 409, message shown, order remains |
| AC-4 | A driver session | A delete is sent | 403 |

**Requirement ORD-007 — Mark delivered or undo, from the order page (manager)**

*As the* manager, *I want to* mark an order delivered or undo it from its page, *so that* the board is right when a driver forgot.

Behaviour:

1. `/orders/:id` has a panel "Where it stands" with the order's status badge, the driver's name or "No driver yet", and, for an open order that is late today, "N minutes past its time" (N is the minutes past of BOARD-001.2, the same figure as "+N min" on the board: counted from the order's deliver-by time, or from the day cut-off for an order with no time; an open late order dated earlier than today gets no figure).
2. An assigned open order has the button "Mark delivered"; a delivered order has "Undo delivered"; an order with no driver shows "Choose a driver above and save first." and no button.
3. "Mark delivered" does what the driver's button does (ORD-009) for any order that has a driver. The delivering driver recorded is the order's assigned driver, not the manager; the manager's own account is not recorded. "Undo delivered" returns the order to "Assigned", clears its delivery time and its delivered-late mark.
4. A driver's call to the manager's undo answers 403 for an order that is not theirs.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An open assigned order | "Mark delivered" | Status "Delivered", and `/today` counts it delivered |
| AC-2 | A delivered order | "Undo delivered" | Status "Assigned" and no delivery time |
| AC-3 | An order with no driver | The panel is read | "Choose a driver above and save first." and no button |
| AC-4 | A late open order 25 minutes past its time | The panel is read | "25 minutes past its time" |
| AC-5 | An order delivered late, then undone | The record is read | The delivered-late mark is gone |
| AC-6 | An open order with no time, cut-off 18:00, now 18:25, dated today | The panel is read | "25 minutes past its time" |
| AC-7 | An open order assigned to Priya | The manager presses "Mark delivered" | The delivering driver recorded is Priya, not the manager |
| AC-8 | An open late order dated yesterday | The panel is read | The status shows late and no "minutes past" figure |

**Failure, boundary and permission behaviour (manager orders)**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Required field empty; a field over its maximum; malformed time or date | Inline messages in the dialog; direct calls answer 422 naming the field |
| Boundary | Customer 60, address 120, items 80, note 200, code 12 characters | Accepted; one more refused |
| Not found | Order id that does not exist | 404; `/orders/:id` shows "This record is not here" |
| Not permitted | No session / driver | 401 / 403 |
| Conflict | Two managers save the same order | Last write wins; the page that saved earlier shows the new values after refetch |
| Upstream failure | The save fails | The dialog stays open with its entries and shows the server's message in a notice; nothing is half-saved |

**Data touched** — `orders`: code (unique, ≤12), customer (≤60), address (≤120), driverId (a driver account or empty), dueBy (`HH:MM` or empty), date (`YYYY-MM-DD`), items (≤80), notes (≤200); set by the server: status, late flag, delivery time, delivering driver, `updated_at`. Reads `accounts` (names of drivers).

### 4.2 Driver view: my orders and mark delivered

**Requirement ORD-008 — My stops: only my own, earliest first**

*As a* driver, *I want to* see my own stops on my phone, *so that* I know where to go next.

Behaviour:

1. `/my-orders` is titled "Your stops", shows today's long date, and, when I have at least one stop, "N stops left" ("1 stop left" for one) and a ring showing delivered of total.
2. Two chips: "Late — N past their time" ("1 past its time") counting my open late stops, and "Delivered — N so far today".
3. Stops are the orders assigned to me that are either **open** and dated today or earlier, or **delivered** and dated today or delivered today (the delivery day of BOARD-002.7). So an earlier-dated stop I deliver this morning stays on the list under "Delivered today" and counts in "Delivered — N so far today"; a stop delivered on an earlier day is not shown. The server returns only orders whose driver is the signed-in account, taken from the session, never from anything the request sends. Each carries customer, address, deliver-by time, items, the manager's note and the late flag.
4. The first open stop in order (earliest date, then earliest limit as defined in BOARD-001.2; an order with no time is limited by the day cut-off) is the large card: "<code> · by <HH:MM>" or "<code> · any time today", the customer, the address, the items, the manager's note when there is one, a status tag ("Assigned", or "Late" with "+N min" when it is past its time) and the large button "Mark delivered".
5. The other open stops are under "After that", each with the code, customer, address, "by <time>" or "any time today" and its own "Mark delivered" button. Delivered stops are under "Delivered today", each with its status tag ("Delivered" or "Delivered late") and an "Undo" button.
6. With no stops at all the card reads "No stops are assigned to you yet"; with stops all delivered it reads "All done for today".
7. The header has the logo (to `/`), my name (from 640px up) and a sign-out button.
8. Other drivers' orders are never present: not in the list, not by id (404), not by write (403).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Driver A has 3 orders, driver B 4 | A signs in on a 390px phone | Exactly A's 3 stops appear, and none of B's |
| AC-2 | A's orders due 09:00, 11:00, any time | `/my-orders` loads | The 09:00 stop is the large card; the others are under "After that" |
| AC-3 | A has 3 open stops | The page loads | "3 stops left" is shown; with 1 open, "1 stop left" |
| AC-4 | A has a stop 12 minutes past its time | The page loads | The Late chip reads "1 past its time" and the card's tag shows "Late" with "+12 min" |
| AC-5 | A stop with a manager's note | It is the next stop | The note is shown in the card |
| AC-6 | A has no stops | The page loads | "No stops are assigned to you yet" is shown |
| AC-7 | All of A's stops are delivered | The page loads | "All done for today" is shown |
| AC-8 | A request carries `driverId=<B>` | The list is read | Still only A's orders |
| AC-9 | An earlier-dated undelivered order of A | The page loads | It is listed as an open stop, ahead of today's |
| AC-10 | B's order id | A requests it by id | 404 |
| AC-11 | A manager | Opens `/my-orders` | The access notice for drivers is shown |
| AC-12 | A has an open stop dated yesterday, shown as the large card | A presses "Mark delivered" | The stop is still listed, now under "Delivered today"; "N stops left" drops by one, "Delivered — N so far today" rises by one and the ring's total is unchanged |
| AC-13 | A has a stop dated yesterday and delivered yesterday | `/my-orders` loads today | It is not shown and not counted |

**Requirement ORD-009 — Mark an order delivered**

*As a* driver, *I want to* mark a stop delivered with one press, *so that* the manager sees it at once.

Behaviour:

1. Pressing "Mark delivered" (the large button or a stop's own) marks that stop delivered on the server. The only write a driver can make on an order is this one, and its undo (ORD-010); every other field is refused with 403.
2. The server records the delivery time and the delivering driver, and works out whether it was delivered late: it is "delivered late" when the delivery time, cut to the minute, is later than the order's limit on its date (BOARD-001.2 and .6), or when the order is dated before the day it is delivered. The driver's device clock is never used.
3. The call is idempotent: pressing twice, or a retry after a lost answer, leaves one delivery with its first delivery time and answers success.
4. A driver delivering an order that is not theirs, or has no driver, gets 403 and nothing changes. With no session, 401.
5. On success the stop moves to "Delivered today", "N stops left" drops by one, "Delivered — N so far today" rises by one, the ring updates, and the next open stop becomes the large card. This holds for a stop dated earlier than today: it stays on the list (ORD-008.3) and is counted by the delivery day, and the manager's "Delivered" chip rises with it (BOARD-002.2). The manager's Today board and Orders table show it "Delivered" (or "Delivered late") on their next read.
6. The button is large enough to press with a thumb (at least 44 × 44 px) at 390px wide.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Driver Priya with 2 open stops | "Mark delivered" on the large card | The stop is under "Delivered today" and the count reads 1 |
| AC-2 | The same | The manager opens `/orders` | That order shows "Delivered" |
| AC-3 | An order due 10:00, grace 10, delivered at 10:30 | Marked | It shows "Delivered late" |
| AC-4 | An order due 10:00, delivered at 10:05 | Marked | It shows "Delivered" and not late |
| AC-5 | A delivered order | The same request is sent again | Success, the stored delivery time is unchanged |
| AC-6 | Driver A | Sends deliver for driver B's order id | 403 and the order stays undelivered |
| AC-7 | Driver A | Sends an edit of the address of their own order | 403 |
| AC-8 | No session | Deliver is sent | 401 |
| AC-9 | A 390px phone | The large button is measured | At least 44 × 44 px |
| AC-10 | An order with no driver | A driver sends deliver | 403 |
| AC-11 | An open order dated yesterday, and the manager's Today board open | The driver presses "Mark delivered" | It is under "Delivered today" on the phone, the phone's delivered count rises by one, and on the board's next read the "Delivered" chip rises by one and the order is listed as delivered |
| AC-12 | An order dated yesterday and due 10:00 | A driver delivers it today at 08:00 | It shows "Delivered late" (dated before the day it was delivered) |

**Requirement ORD-010 — Undo a delivery**

*As a* driver, *I want to* undo a delivery I marked by mistake, *so that* the board is not wrong.

Behaviour:

1. "Undo" beside a delivered stop returns it to "Assigned" and clears its delivery time and delivered-late mark; it goes back among the open stops.
2. A driver can undo only their own orders (403 otherwise); a manager can undo any (ORD-007).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A delivered stop of mine | "Undo" | It is an open stop again and the delivered count drops |
| AC-2 | Another driver's delivered order | Undo is sent | 403 |

**Requirement ORD-011 — Waiting, failure and nothing-to-do on the phone**

*As a* driver, *I want to* know whether my press took, *so that* I do not deliver twice or think it is done when it is not.

Behaviour:

1. While a delivery is being sent the pressed button shows a pending state and cannot be pressed again; the stop stays where it is until the server says yes.
2. When the server cannot be reached or refuses, the stop stays undelivered, the button works again, and a message says the delivery was not saved and can be tried again.
3. While my stops are first loading the page shows no stop card (not "No stops are assigned") until the answer arrives.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A slow connection | "Mark delivered" is pressed | The button shows a pending state and a second press sends nothing |
| AC-2 | The phone is offline | "Mark delivered" is pressed | A message is shown, the stop remains open and the button can be pressed again |
| AC-3 | The same, then the connection returns | The button is pressed again | The stop is delivered once |
| AC-4 | The page is loading | The first answer has not arrived | "No stops are assigned to you yet" is not shown |

**Failure, boundary and permission behaviour (driver view)**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Another driver's order, by list, by id or by write | Absent from the list; 404 by id; 403 by write |
| Not found | Deliver for an id that does not exist | 404 |
| Conflict | The manager reassigns or deletes an order while the driver presses | The driver's press gets 403 or 404 and the message of ORD-011; the stop disappears on the next read |
| Upstream failure | Offline or server error | ORD-011 |
| Empty | No stops | "No stops are assigned to you yet" |

**Data touched** — `orders` read: code, customer, address, dueBy, items, notes, date, status, late flag, driver (own only). Written by the server on delivery: status, delivery time, delivering driver, late mark.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Orders (`/orders`) | Management list "Orders" | ORD-001, ORD-002, ORD-003, ORD-004, ORD-005, ORD-006 | default; loading (table); empty ("Nothing here yet"); no match ("Nothing matches those filters"); edit dialog; delete confirmation; "N orders downloaded" notice |
| New order dialog | "New order" dialog | ORD-003, ORD-005 | default; field errors ("This is needed") |
| One order (`/orders/:id`) | Record page "Orders" | ORD-004, ORD-006, ORD-007 | default; saved ("Saved."); not found ("This record is not here"); delete confirmation |
| My orders (`/my-orders`) | Driver's phone screen "Your stops" | ORD-008, ORD-009, ORD-010 | default (next stop, "After that", "Delivered today"); no stops; all done |

States added by the plan and not drawn in the approved design: the pending button and the "not saved, try again" message of ORD-011. They are required by the plan item's acceptance and have no design; the open question below asks for wording.

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The orders list answers within 500 ms at p95 over 10,000 orders; marking delivered answers within 1 s on a 1 Mbps connection with a cold cache |
| Responsive | `/my-orders` works from 320px wide with no horizontal scroll and every control at least 44 × 44 px; `/orders` works from 390px |
| Accessibility | Every button has a visible label or an accessible name that includes the order code ("Mark delivered #1209"); the pending state is announced; focus is visible |
| Correctness | Status and late flag come only from the server; the browser's clock decides nothing |
| Privacy | A driver's responses contain no other driver's data. A customer's name and address are shown only to the manager and the assigned driver |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (session, role, driver accounts), `data` (storage and paged API), `board` (the late rule and the late flag).
- **Assumption (accepted for the owner):** a manager cannot delete a delivered order; a delivered order's driver cannot be changed until the delivery is undone; a driver may undo their own delivery; the server numbers new orders from `#1001`.
- **Assumption:** the owner's answer about where orders come from is "typed in by the manager".

| Open question | Proposed default | Who decides |
|---|---|---|
| Wording of the driver's "pending" and "not saved" states (the design draws neither) | Pending: the button text shows "Saving…"; failure: "Not saved. Check your signal and try again." | Stakeholder |
| Should a driver be able to undo a delivery? The approved design has "Undo" | Yes, for own orders | Stakeholder |
| Do drivers always have mobile signal, and is a photo or signature wanted at delivery? | Not built; a failed press can be retried | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Manager orders: add, edit and assign to drivers | ORD-001, ORD-002, ORD-003, ORD-004, ORD-005, ORD-006, ORD-007 | `test-cases/manager-orders-add-edit-and-assign-to-drivers.md` |
| Driver view: my orders and mark delivered | ORD-008, ORD-009, ORD-010, ORD-011 | `test-cases/driver-view-my-orders-and-mark-delivered.md` |
