# Test cases — Order record: delete and delivery panel

Module: `orders`. Story: `docs/orders/stories/order-record-delete-and-delivery-panel.md`. Implements ORD-006 and ORD-007 of `docs/orders/SRS.md`.

Risk level: **high**. The delete rule and the delivery rule change what the manager's board and the weekly totals count, and they are the only place a manager's press writes a delivery record. Every role named in the SRS (visitor, manager, driver) is covered for each write.

Endpoints used, as the story plan names them: `DELETE /v1/orders/{id}`, `POST /v1/orders/{id}/deliver` (manager and driver share one server rule), `POST /v1/orders/{id}/undo-delivery`, and `GET /v1/orders/{id}` (the order record, which carries `minutesPast`). A request field the contract does not define is refused with 400; a case that sends one expects that.

Conventions:
- Accounts exist from the auth story: manager (`manager@example.com`), driver Priya Nair (`priya@example.com`), driver Sam Whitfield (`sam@example.com`). The tester signs in through the page with `{{secret:KEY}}` for the owner's credentials.
- Any case that depends on the time names the business clock in its `Given`.
- Orders are created by the case with `{{unique}}` in the customer name, so an expect can name them.

## Delete (ORD-006)

**Scenario**: Confirming delete of an open order removes it from the orders table and a reload does not bring it back
**Given**: A signed-in manager; an open order with customer `Delete List {{unique}}`, no driver, on `/orders`
**When**: The row menu "Delete" is pressed on that row, then "Delete" is pressed in the confirmation "Delete #…?"; then the page is reloaded and `{{unique}}` is typed in "Search orders"
**Then**: The row is gone; after the reload the text "Nothing matches those filters" is shown
Traces: SC-1 (ORD-006 AC-1)
Check: interact_page

**Scenario**: Confirming delete from the order page returns the manager to the orders list without the order
**Given**: A signed-in manager; an open order with customer `Delete Page {{unique}}` on `/orders/<its id>`
**When**: "Delete" is pressed in the header, then "Delete" is pressed in the confirmation "Delete #…?"
**Then**: The page moves to `/orders`; a search for `{{unique}}` shows "Nothing matches those filters"
Traces: SC-2 (ORD-006 AC-1)
Check: interact_page

**Scenario**: Cancelling the delete confirmation keeps the order and sends no request
**Given**: A signed-in manager; an open order `Delete Cancel {{unique}}` on `/orders`
**When**: The row menu "Delete" is pressed, then "Cancel" is pressed; then the confirmation is opened again and Escape is pressed
**Then**: Each confirmation closes; the order's row remains in the table; no `DELETE /v1/orders/<id>` request was sent during the interaction
Traces: SC-3 (ORD-006 AC-2)
Check: interact_page

**Scenario**: Deleting a delivered order from its page shows the 409 message and the order remains
**Given**: A signed-in manager; a delivered order on `/orders/<its id>`
**When**: "Delete" is pressed in the header and confirmed with "Delete #…?"
**Then**: The text "A delivered order stays in the records." is shown; the status badge still reads "Delivered"; the page is still `/orders/<id>`
Traces: SC-4 (ORD-006 AC-3)
Check: interact_page

**Scenario**: The API answers 409 with the message for a delivered order and the order remains
**Given**: A delivered order `<id>`
**When**: A signed-in manager sends `DELETE /v1/orders/<id>`, then `GET /v1/orders/<id>`
**Then**: The delete answers 409 with the message "A delivered order stays in the records."; the read answers 200 with status "Delivered"
Traces: SC-4 (ORD-006 AC-3)
Check: fetch_url

**Scenario**: A driver's delete is refused with 403 and a request with no session with 401; the order remains
**Given**: An open order `<id>` assigned to Priya Nair
**When**: Priya's session sends `DELETE /v1/orders/<id>`; then a request with no session sends `DELETE /v1/orders/<id>`; then the manager reads `GET /v1/orders/<id>`
**Then**: The driver's delete answers 403; the no-session delete answers 401; the manager's read answers 200 with the order present
Traces: SC-5 (ORD-006 AC-4)
Check: fetch_url

**Scenario**: Deleting an unknown id answers 404 and the order page shows "This record is not here"
**Given**: No order has id `999999999`; a signed-in manager
**When**: `DELETE /v1/orders/999999999` is sent; then `/orders/999999999` is opened in the browser
**Then**: The delete answers 404; the page shows "This record is not here", "It may have been deleted since the link was made." and "Back to the list"
Traces: SC-6 (ORD-006 AC-1)
Check: fetch_url

**Scenario**: The order page of a deleted order shows "This record is not here" with a link back
**Given**: A signed-in manager; an open order deleted from `/orders` a moment earlier, its page `/orders/<id>` copied
**When**: The copied `/orders/<id>` is opened in the browser
**Then**: The page shows "This record is not here", "It may have been deleted since the link was made." and "Back to the list"
Traces: SC-6 (ORD-006 AC-1)
Check: render_url

**Scenario**: While the delete is sending the confirm button is disabled and a second press sends nothing
**Given**: A signed-in manager; an open order on `/orders`; the server holds the `DELETE` answer for 3 seconds
**When**: The row menu "Delete" is pressed, then the confirmation's "Delete" is pressed twice in quick succession
**Then**: The confirm button reads disabled while the request is in flight; exactly one `DELETE /v1/orders/<id>` request is sent
Traces: SC-7 (ORD-006 AC-1)
Check: interact_page

**Scenario**: A failed delete keeps the order and the dialog open and shows the server's message
**Given**: A signed-in manager; an open order on `/orders`; the server answers `DELETE` with 500 INTERNAL
**When**: The row menu "Delete" is pressed, then the confirmation's "Delete" is pressed
**Then**: The confirmation stays open with the server's message shown; the confirm button is enabled again; after "Cancel" the order's row is still in the table
Traces: SC-7 (ORD-006 AC-1)
Check: interact_page

**Scenario**: The row-menu Delete and the page Delete read the same at 390px with nothing cut off
**Given**: A signed-in manager on a 390px-wide viewport; an open order on `/orders` and on `/orders/<id>`
**When**: "Delete" is pressed in the row menu on `/orders` and the dialog is read; then, on `/orders/<id>`, "Delete" in the header is pressed
**Then**: Both confirmations read "Delete #…?" with the order's code; the dialog's text and buttons are fully inside the viewport
Traces: SC-21 (ORD-006 AC-1)
Check: measure_styles

## Where it stands and delivery (ORD-007)

**Scenario**: "Mark delivered" on an open assigned order sets the panel to Delivered and `/today` counts it
**Given**: A signed-in manager; an open order `Deliver Panel {{unique}}` assigned to Priya Nair on `/orders/<id>`; the panel reads "Assigned"
**When**: "Mark delivered" is pressed in the panel; then `/today` is opened
**Then**: The panel's status badge reads "Delivered" and "Undo delivered" replaces "Mark delivered"; `/today` counts the order as delivered and lists it as delivered
Traces: SC-8 (ORD-007 AC-1)
Check: interact_page

**Scenario**: The API marks an assigned order delivered and the next read shows Delivered
**Given**: An open order `<id>` assigned to Priya Nair
**When**: A signed-in manager sends `POST /v1/orders/<id>/deliver`, then `GET /v1/orders/<id>`
**Then**: The deliver answers 200; the read shows status "Delivered" with a delivery time set
Traces: SC-8 (ORD-007 AC-1)
Check: fetch_url

**Scenario**: "Undo delivered" returns a delivered order to Assigned with no delivery time and shows "Mark delivered"
**Given**: A signed-in manager; a delivered order assigned to Priya Nair on `/orders/<id>`; the panel reads "Delivered" with "Undo delivered"
**When**: "Undo delivered" is pressed in the panel
**Then**: The panel's status badge reads "Assigned"; the button reads "Mark delivered"; no delivery time is shown in the panel
Traces: SC-9 (ORD-007 AC-2)
Check: interact_page

**Scenario**: An order with no driver shows "Choose a driver above and save first." and no delivery button
**Given**: A signed-in manager; an open order with no driver on `/orders/<id>`
**When**: The page is loaded
**Then**: The panel shows "No driver yet" and "Choose a driver above and save first."; no "Mark delivered" or "Undo delivered" button is in the panel
Traces: SC-10 (ORD-007 AC-3)
Check: render_url

**Scenario**: The API refuses "Mark delivered" on an order with no driver with 409 and changes nothing
**Given**: An open order `<id>` with no driver
**When**: A signed-in manager sends `POST /v1/orders/<id>/deliver`, then `GET /v1/orders/<id>`
**Then**: The deliver answers 409 with a message that a driver is needed; the read shows status "No driver" and no delivery time
Traces: SC-19 (ORD-007 AC-1)
Check: fetch_url

**Scenario**: A late open order 25 minutes past its deliver-by time shows "25 minutes past its time" in the panel
**Given**: The business's clock reads 2026-12-31T14:25:00+07:00; an open order dated 2026-12-31 with deliver-by 14:00, assigned to Priya Nair, on `/orders/<id>`
**When**: The page is loaded
**Then**: The panel shows "25 minutes past its time" and the status tag reads "Late"
Traces: SC-11 (ORD-007 AC-4)
Check: render_url

**Scenario**: The API returns minutesPast 25 for that late open order
**Given**: The business's clock reads 2026-12-31T14:25:00+07:00; an open order `<id>` dated 2026-12-31, deliver-by 14:00, assigned to Priya Nair
**When**: A signed-in manager sends `GET /v1/orders/<id>`
**Then**: The response is 200 with `minutesPast` 25 and the late flag true
Traces: SC-11 (ORD-007 AC-4)
Check: fetch_url

**Scenario**: An open order with no deliver-by time shows minutes past the day cut-off
**Given**: The business's clock reads 2026-12-31T18:25:00+07:00; the day cut-off is 18:00; an open order dated 2026-12-31 with no deliver-by time, assigned to Priya Nair, on `/orders/<id>`
**When**: The page is loaded
**Then**: The panel shows "25 minutes past its time"
Traces: SC-12 (ORD-007 AC-6)
Check: render_url

**Scenario**: An open late order dated before today shows the late status and no minutes figure
**Given**: The business's clock reads 2026-12-31T14:25:00+07:00; an open order dated 2025-12-30 with deliver-by 14:00, assigned to Priya Nair, on `/orders/<id>`
**When**: The page is loaded
**Then**: The panel's status shows "Late"; the text "minutes past its time" is not on the page
Traces: SC-13 (ORD-007 AC-8)
Check: render_url

**Scenario**: An order delivered late and then undone has no delivered-late mark afterwards
**Given**: The business's clock reads 2026-12-31T10:30:00+07:00; an open order dated 2026-12-31 with deliver-by 10:00, assigned to Priya Nair, and marked delivered by the manager (it reads "Delivered late")
**When**: "Undo delivered" is pressed in the panel; then `/orders` is opened and the order is searched by its customer name
**Then**: The panel reads "Assigned"; the table row shows neither "Delivered late" nor "Delivered" for the order
Traces: SC-14 (ORD-007 AC-5)
Check: interact_page

**Scenario**: The manager's "Mark delivered" on an order assigned to Priya records Priya as the delivering driver
**Given**: A signed-in manager; an open order `<id>` assigned to Priya Nair
**When**: A signed-in manager sends `POST /v1/orders/<id>/deliver`, then `GET /v1/orders/<id>`
**Then**: The deliver answers 200; the read shows the delivering driver as Priya Nair's account and not the manager's account
Traces: SC-15 (ORD-007 AC-7)
Check: fetch_url

**Scenario**: A manager's delivery of an order due earlier than its delivery time is marked delivered late by the server
**Given**: The business's clock reads 2026-12-31T10:30:00+07:00; an open order `<id>` dated 2026-12-31 due 10:00, assigned to Priya Nair
**When**: A signed-in manager sends `POST /v1/orders/<id>/deliver`, then `GET /v1/orders/<id>`
**Then**: The read shows status "Delivered" and the delivered-late mark true; a request body carrying `deliveredAt` is refused with 400 and the order stays open
Traces: SC-16 (ORD-007 AC-1)
Check: fetch_url

**Scenario**: A repeated "Mark delivered" keeps the first delivery time and answers success
**Given**: The business's clock reads 2026-12-31T09:00:00+07:00; an open order `<id>` assigned to Priya Nair; the manager has delivered it once at 09:00
**When**: The clock reads 2026-12-31T09:20:00+07:00 and a signed-in manager sends `POST /v1/orders/<id>/deliver` again, then `GET /v1/orders/<id>`
**Then**: The second deliver answers 200; the read's delivery time is 09:00 and the order is counted once
Traces: SC-17 (ORD-007 AC-1)
Check: fetch_url

**Scenario**: A driver's undo of another driver's order is refused with 403, and unknown ids answer 404
**Given**: A delivered order `<id>` assigned to Priya Nair; a signed-in driver Sam Whitfield
**When**: Sam's session sends `POST /v1/orders/<id>/undo-delivery`; then `POST /v1/orders/999999999/undo-delivery` is sent by the manager; then the manager reads `GET /v1/orders/<id>`
**Then**: Sam's undo answers 403; the unknown id answers 404; the read shows the order still "Delivered" with Priya as the driver
Traces: SC-18 (ORD-007.4)
Check: fetch_url

**Scenario**: While "Mark delivered" is sending the button is pending and cannot be pressed twice
**Given**: A signed-in manager; an open order assigned to Priya Nair on `/orders/<id>`; the server holds the deliver answer for 2 seconds
**When**: "Mark delivered" is pressed, then pressed again while the request is in flight
**Then**: The button reads disabled with a pending state; exactly one deliver request is sent; once answered the panel reads "Delivered"
Traces: SC-20 (ORD-007 AC-2)
Check: interact_page

**Scenario**: A failed "Mark delivered" or "Undo delivered" leaves the status unchanged and shows the server's message
**Given**: A signed-in manager; an open order assigned to Priya Nair on `/orders/<id>`; the server answers the deliver request with 500 INTERNAL
**When**: "Mark delivered" is pressed in the panel; then the server answers undo with 500 INTERNAL for a delivered order, and "Undo delivered" is pressed
**Then**: After the deliver failure the panel still reads "Assigned" and "Mark delivered" is enabled; after the undo failure the panel still reads "Delivered" and "Undo delivered" is enabled; the server's message is shown in a notice each time
Traces: SC-20 (ORD-007 AC-2)
Check: interact_page

**Scenario**: The page shows the refusal when "Mark delivered" is pressed on an order with no driver, and the status stays
**Given**: A signed-in manager; an open order with no driver on `/orders/<id>`; the panel shows no delivery button
**When**: The manager's deliver request for the order is sent from the page's "Mark delivered" control by pressing it through the API client the page uses, and the page is reloaded
**Then**: The panel's status still reads "No driver" and the text "Choose a driver above and save first." is shown; no "Delivered" text is shown
Traces: SC-19 (ORD-007 AC-1)
Check: interact_page

**Scenario**: The "Delivered late" tag for a manager's late delivery is read on the orders table
**Given**: The business's clock reads 2026-12-31T10:30:00+07:00; an open order `Late Tag {{unique}}` dated 2026-12-31 due 10:00, assigned to Priya Nair, on `/orders/<id>`
**When**: "Mark delivered" is pressed in the panel; then `/orders` is opened and the order is searched by its customer name
**Then**: The row's status cell shows the tag "Delivered late"
Traces: SC-16 (ORD-007 AC-1)
Check: interact_page

## Criteria coverage

| Criterion | Cases |
|---|---|
| SC-1 | Delete from the list removes the row and survives a reload |
| SC-2 | Delete from the page returns to `/orders` |
| SC-3 | Cancel and Escape keep the order and send no request |
| SC-4 | Delivered delete shows the 409 message (page and API) |
| SC-5 | Driver 403 and no-session 401 |
| SC-6 | Unknown id 404 (API and page) |
| SC-7 | Confirm disabled while sending; failure keeps order and dialog |
| SC-8 | Mark delivered updates the panel, `/today` and the API |
| SC-9 | Undo delivered returns to Assigned with no delivery time |
| SC-10 | No driver: "Choose a driver above and save first." and no button |
| SC-11 | "25 minutes past its time" (page and API) |
| SC-12 | Cut-off figure for an order with no deliver-by time |
| SC-13 | Late order dated before today: no figure |
| SC-14 | Delivered-late mark cleared on undo |
| SC-15 | Delivering driver is the assigned driver |
| SC-16 | Server decides delivered-late; `deliveredAt` refused with 400 |
| SC-17 | Repeated delivery keeps the first time |
| SC-18 | Driver undo of another's order 403; unknown id 404 |
| SC-19 | Deliver with no driver refused 409 |
| SC-20 | Pending state; failure keeps status and shows message |
| SC-21 | Row-menu and page Delete read the same at 390px |

## Not checked here

- Undo of a driver's own delivery on `/my-orders` is the driver view story's case, not this one.
- The late rule's arithmetic (grace minutes, day cut-off) is BOARD-001's; these cases read its results only.
- A failed database connection (set_db_available) is not arranged here; the failure cases above use a 500 INTERNAL from the server.
