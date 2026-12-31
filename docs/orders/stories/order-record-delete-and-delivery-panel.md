# Story — Order record: delete and delivery panel

Module: `orders`. Implements ORD-006 and ORD-007 of `docs/orders/SRS.md`.

## User story

As a manager, I want to delete an order made by mistake and to mark an order delivered or undo it from its own page, so that the board and the weekly totals are right when an order was entered wrongly or a driver forgot to press the button.

## In scope

- "Delete" in the row menu on `/orders` and the "Delete" button on `/orders/:id`, each asking "Delete <code>?" and deleting on confirmation; after deleting from `/orders/:id` the manager returns to `/orders`.
- Server delete rule: a delivered order answers 409 "A delivered order stays in the records." and the message is shown; 401 with no session, 403 for a driver, 404 for an unknown id.
- The panel "Where it stands" on `/orders/:id`: status badge, driver name or "No driver yet", and "N minutes past its time" for an open order that is late today.
- "Mark delivered" (assigned open order) and "Undo delivered" (delivered order) for the manager; "Choose a driver above and save first." and no button for an order with no driver.
- Server endpoints for these: `DELETE /v1/orders/{id}`, manager deliver and undo on an order (the same delivery rule the driver uses, with the delivering driver recorded as the order's assigned driver), and the minutes-past figure returned with the order record.
- Delivered-late and delivery time cleared on undo.

## Out of scope

- The orders table, search, filters, export, add and edit dialogs, and the assign rule itself (ORD-001 to ORD-005): story "Manager orders: add, edit and assign to drivers", which this story depends on.
- The driver's own "Mark delivered" and "Undo" on `/my-orders` (ORD-008 to ORD-011): story "Driver view: my orders and mark delivered". Only the shared server rule is reused here; this story adds no driver screen.
- The late rule itself (BOARD-001) and the Today board: story "Today board with late orders flag and late rule". Used here by reference.
- Photo or signature proof, audit of who pressed the button, customer tracking: not built (the owner left them out). The manager's own account is not recorded on delivery.
- Soft delete, restore, or bulk delete: not built.

## UI scope

Screens: `/orders` (row menu "Delete", delete confirmation, error notice) and `/orders/:id` (header "Delete", "Where it stands" panel, delete confirmation, 409 message, not-found state "This record is not here"). States: open assigned, open no-driver, open late today, open late earlier date, delivered, delivered late, pending button, failure notice. The panel is drawn in the approved design; the pending and failure wording follows the existing dialogs (the server's message in a notice, button disabled while sending).

## Acceptance criteria

SC-1 [ORD-006 AC-1]: Confirming "Delete <code>?" for an open order removes it from the `/orders` table, and a reload does not bring it back.
SC-2 [ORD-006 AC-1]: Deleting from `/orders/:id` and confirming returns the manager to `/orders`, where the order is absent.
SC-3 [ORD-006 AC-2]: Choosing "Delete" and then cancelling the confirmation (button or Escape) leaves the order in place and sends no delete request.
SC-4 [ORD-006 AC-3]: Confirming delete of a delivered order shows "A delivered order stays in the records." and the order remains; the API answers 409.
SC-5 [ORD-006 AC-4]: A driver session sending a delete gets 403 and the order remains; with no session the API answers 401.
SC-6 [ORD-006 AC-1]: Deleting an id that does not exist answers 404; on `/orders/:id` it shows "This record is not here" with "Back to the list".
SC-7 [ORD-006 AC-1]: While the delete is sending, the confirm button is disabled so it cannot be pressed twice; if the request fails the order stays, the dialog stays open and the server's message shows.
SC-8 [ORD-007 AC-1]: "Mark delivered" on an open assigned order changes the panel status to "Delivered", and `/today` counts it as delivered on its next read.
SC-9 [ORD-007 AC-2]: "Undo delivered" on a delivered order returns it to "Assigned" with no delivery time, and the button becomes "Mark delivered".
SC-10 [ORD-007 AC-3]: For an order with no driver the panel shows "Choose a driver above and save first." and no "Mark delivered" button.
SC-11 [ORD-007 AC-4]: An open order 25 minutes past its deliver-by time, dated today, shows "25 minutes past its time" in the panel (the same figure as "+25 min" on the board).
SC-12 [ORD-007 AC-6]: An open order dated today with no deliver-by time, cut-off 18:00 and now 18:25, shows "25 minutes past its time".
SC-13 [ORD-007 AC-8]: An open late order dated before today shows the late status in the panel and no "minutes past" figure.
SC-14 [ORD-007 AC-5]: An order delivered late and then undone has no delivered-late mark afterwards (the "Delivered late" tag is gone from the record and the table).
SC-15 [ORD-007 AC-7]: An open order assigned to Priya, delivered by the manager's button, records Priya as the delivering driver and not the manager's account.
SC-16 [ORD-007 AC-1]: The delivered-late result of the manager's "Mark delivered" follows the same rule as the driver's (ORD-009.2); the manager's clock or browser time decides nothing.
SC-17 [ORD-007 AC-1]: Pressing "Mark delivered" twice, or retrying after a lost answer, leaves one delivery with its first delivery time and answers success.
SC-18 [ORD-007.4]: A driver session calling the manager's undo for an order that is not theirs gets 403 and nothing changes; with no session, 401; unknown id, 404.
SC-19 [ORD-007 AC-1]: "Mark delivered" on an order with no driver is refused by the server (409 naming that a driver is needed) and nothing changes.
SC-20 [ORD-007 AC-2]: While "Mark delivered" or "Undo delivered" is sending the button shows a pending state and cannot be pressed twice; on failure the status is unchanged and the server's message shows.
SC-21 [ORD-006 AC-1]: The row-menu "Delete" on `/orders` and the "Delete" on `/orders/:id` use the same confirmation text and the same rule, at 390px wide with nothing cut off.

## Dependencies

- Depends on 'Manager orders: add, edit and assign to drivers' (the orders table, `/orders/:id` page, order store and assign rule).
- Uses the late rule and late flag of 'Today board with late orders flag and late rule' by reference, and `auth` for session and role.
- No external account or key is needed.

## Assumptions

- The manager's deliver call reuses the driver's server rule; it is one rule, written once in the orders package.
- Deleting is permanent for an open order (no trash); the confirmation is the only protection.
- "Mark delivered" on an order with no driver is refused with 409, since the delivering driver cannot be recorded.
