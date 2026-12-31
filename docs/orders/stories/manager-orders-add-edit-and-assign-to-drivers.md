# Story — Manager orders: add, edit and assign to drivers

Module: `orders` · Requirements: ORD-001 to ORD-005 (`docs/orders/SRS.md`)

## User story

As the **manager**, I want to find, add, edit, assign and export orders, so that every stop has the right details and a driver and the team's work reaches the board.

## In scope

- `/orders` table: search, four filters, sort, 20-per-page paging, URL-held state, row menu, empty and no-match states (ORD-001).
- CSV export, "Export all" and "Export these N", with driver name and status label (ORD-002). Fixes the design's raw-id export (followups.design_pr1).
- "New order" dialog (on `/orders` and `/today`), server-allocated code (ORD-003).
- Edit dialog and `/orders/:id` record page with fields, "Saved." and not-found state (ORD-004).
- Server-owned status and driver assignment rules (ORD-005).
- Backend: orders list (filters, search, sort, paging, `deliveredOn`), get, create, update, CSV data; manager-only (401 / 403), 422 naming the field, 409 rules. The late flag comes from the board's rule (BOARD-001), not redefined here.
- The "Delivered late" tag must not be cut off at 390px.

## Out of scope

- Delete with confirmation (ORD-006) and the "Where it stands" panel with Mark delivered / Undo delivered (ORD-007): split into the follow-on item "Order record: delete and delivery panel" to keep this story within the criteria limit. The row menu's "Delete" and the panel are built there.
- Today board queues, charts, assign-from-board (`board`); weekly totals and CSV (`reports`).
- Sign-in, accounts, roles (`auth`); generic storage (`data`).
- Driver's `/my-orders` screen and deliver/undo (ORD-008 to ORD-011).
- Photo/signature proof, customer tracking, chat, maps, import or bulk upload: not built.

## UI scope

Screens: Orders (`/orders`), New order dialog, Edit dialog, One order (`/orders/:id`, fields and save). States: default, loading, empty, no match, field errors, saved, not found, "N orders downloaded" notice, save failure. Approved design, dashboard scope tokens; no new tokens.

## Acceptance criteria

**Table (ORD-001)**
- SC-1 [ORD-001 AC-1]: `/orders` shows the title "Orders", "Search orders", Day/Status/Timing/Driver filters, "Export all", "New order" and the six columns.
- SC-2 [ORD-001 AC-2]: With 45 orders, 20 rows show per page, 3 pages, page 3 has 5 rows.
- SC-3 [ORD-001 AC-3]: Searching "1109" finds an order that sat on page 3, shown on page 1 of the result; search ignores case and accents and matches code, customer and address over all orders.
- SC-4 [ORD-001 AC-4]: Driver filter lists only that driver's orders across all pages.
- SC-5 [ORD-001 AC-5]: Status "No driver" lists only orders without a driver.
- SC-6 [ORD-001 AC-6]: Timing "Late" lists only orders the server flags late.
- SC-7 [ORD-001 AC-7]: Pressing Customer twice sorts ascending then descending across all pages.
- SC-8 [ORD-001 AC-8]: Filters, sort, page and rows per page are in the address; a copied link opens the same view.
- SC-9 [ORD-001 AC-9]: "Delivered late" is whole at 390px.
- SC-10 [ORD-001 AC-10]: A no-match filter shows "Nothing matches those filters"; "Clear filters" restores the list.
- SC-11 [ORD-001 AC-11]: A driver sees the manager access notice and the API answers 403.
- SC-12 [ORD-001 AC-12]: No orders shows "Nothing here yet".
- SC-13 [ORD-001 AC-13]: `/orders?status=delivered&deliveredOn=<today>` lists an order dated yesterday and delivered today.

**Export (ORD-002)**
- SC-14 [ORD-002 AC-1]: "Export all" with 45 orders downloads `orders-<date>.csv` with 45 rows and the ten headings, and shows "45 orders downloaded".
- SC-15 [ORD-002 AC-2]: With a Driver filter on a driver with 7 orders, "Export all" has 7 rows.
- SC-16 [ORD-002 AC-3]: "Export these 20" writes the 20 on-screen rows with the same columns.
- SC-17 [ORD-002 AC-4, AC-5]: Driver cell is the name (empty with none) and Status the label, never ids; Late is Yes/No.
- SC-18 [ORD-002 AC-6]: A customer `=SUM(A1)` is neutralised in the file.
- SC-19 [ORD-002 AC-7]: A comma/quote address is quoted and parses back identically; file is UTF-8 with BOM.
- SC-20 [ORD-002 AC-8]: A table page with no rows has no "Export these" button.

**Add (ORD-003)**
- SC-21 [ORD-003 AC-1]: The dialog shows seven fields, hint, "Cancel", "Add order", date defaulting to today.
- SC-22 [ORD-003 AC-2]: Empty Customer and Address show "This is needed" and nothing is saved.
- SC-23 [ORD-003 AC-3]: Without a driver the order is saved "No driver" and "<code> added to the board" shows.
- SC-24 [ORD-003 AC-4]: With driver Priya Nair it is "Assigned" with her name.
- SC-25 [ORD-003 AC-5]: With highest code #1210 the new code is #1211 (first ever #1001).
- SC-26 [ORD-003 AC-6]: A 61-character customer sent directly gets 422 naming `customer`.
- SC-27 [ORD-003 AC-7]: Driver session gets 403, no session 401.
- SC-28 [ORD-003 AC-8]: Cancel or Escape saves nothing.
- SC-29 [ORD-003 AC-9]: `dueBy` "25:99" gets 422 naming `dueBy`.
- SC-30 [ORD-003 AC-10]: Two dialogs previewing #1211 saved in turn give #1211 and #1212; the second notice reads "#1212 added to the board".

**Edit (ORD-004)**
- SC-31 [ORD-004 AC-1]: "Edit" opens the nine-field dialog with current values; Status is not editable.
- SC-32 [ORD-004 AC-2, AC-9]: A saved address change shows in the table and `/orders/:id` and survives reload.
- SC-33 [ORD-004 AC-3]: Changing due time 14:00 to 15:30 shows "by 15:30" in that driver's order data.
- SC-34 [ORD-004 AC-4]: Emptying Customer shows "Customer is needed" and saves nothing.
- SC-35 [ORD-004 AC-5]: A code used by another order gets 422 naming `code`.
- SC-36 [ORD-004 AC-6]: `/orders/<unknown id>` shows "This record is not here" and "Back to the list".
- SC-37 [ORD-004 AC-7]: A driver session editing gets 403.
- SC-38 [ORD-004 AC-8]: A body with `status: "delivered"` does not make the order delivered.
- SC-39 [ORD-004 failure table]: A failed save keeps the dialog open with entries and shows the server message; nothing is half-saved.

**Assign (ORD-005)**
- SC-40 [ORD-005 AC-1]: Choosing a driver on a "No driver" order makes it "Assigned".
- SC-41 [ORD-005 AC-2]: Clearing the driver makes it "No driver".
- SC-42 [ORD-005 AC-3]: An unknown `driverId` gets 422 naming `driverId`.
- SC-43 [ORD-005 AC-4]: A manager account id as `driverId` gets 422 naming `driverId`.
- SC-44 [ORD-005 AC-5]: Changing a delivered order's driver gets 409 "A delivered order cannot be reassigned. Undo the delivery first." and nothing changes.
- SC-45 [ORD-005 AC-6]: After a delivery is undone, a driver change is accepted and status is "Assigned".

## Dependencies

- "Site data from the database" (tables, paged API) and "Account sign-up, sign-in and manager/driver roles" (session, `RequireRole`, driver accounts).
- Late rule and `deliveredOn` filter from "Today board with late orders flag and late rule"; until it lands the late flag reads false.
- SC-44/SC-45 undo path is exercised through the data written by the follow-on item; tests seed a delivered order directly.
- No external accounts or keys.

## Assumptions

- Orders are typed in by the manager; no import.
- Delivered orders cannot be reassigned until undone.
- Code allocated under a transaction-scoped lock at save; last write wins on concurrent edits.
