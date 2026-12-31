# Story — Driver view: my orders and mark delivered

Module: `orders` · SRS: ORD-008, ORD-009, ORD-010, ORD-011 (and the driver-side rules of AUTH-004 by reference)

## User story

As a **driver**, I want to see only my own stops on my phone and mark each one delivered with one press, so that I know where to go next and the manager sees at once what is done.

## In scope

- `/my-orders` ("Your stops", `MyOrders.tsx`) wired to the server: header (logo, name from 640px, sign-out), date, "N stops left", delivered ring, Late and Delivered chips, large next-stop card, "After that" list, "Delivered today" list with "Undo", "No stops are assigned to you yet" and "All done for today" states.
- Backend endpoints, built and tested here:
  - `GET /v1/me/stops` — only orders whose driver is the session account (never taken from the request); open orders dated today or earlier, plus delivered orders dated today or delivered today; ordered earliest date then earliest limit; each carries code, customer, address, dueBy, items, notes, date, status, late flag, minutes past.
  - `GET /v1/orders/{id}` for a driver — own order only, otherwise 404.
  - `POST /v1/orders/{id}/deliver` — driver (own order) or manager (any order with a driver); server stamps delivery time and delivering driver, decides delivered-late, idempotent.
  - `POST /v1/orders/{id}/undo-delivery` — driver (own order) or manager; returns to Assigned, clears delivery time and delivered-late mark.
  - Any other order write by a driver answers 403.
- Pending state on the pressed button, failure/offline message, retry, loading state with no stop card.
- Manager's Today board and Orders table show the delivery on their next read (they read the same server data; no change to those screens).

## Out of scope

- Manager add/edit/assign/delete, the Orders table, export and `/orders/:id` panel UI — story "Manager orders: add, edit and assign to drivers" (the manager's "Mark delivered"/"Undo delivered" button on `/orders/:id` is built there, calling the endpoints created here).
- Today board queues and charts, the late rule itself (BOARD-001) — used by reference.
- Sign-in, accounts, roles, access notices' logic — `auth`; tables and generic paged API — `data`.
- Photo or signature proof, customer tracking, driver-manager chat, map, route planning, offline queueing: deliberately not built. A failed press is retried by the driver.

## UI scope

One screen, `/my-orders`, at 320–430px (designed at 390px). States: loading, default, no stops, all done, pending button, not-saved message, manager/visitor access notice. Wording for the two undrawn states (accepted default): pending button text "Saving…"; failure "Not saved. Check your signal and try again." Build with theme tokens only; large button at least 44 × 44 px; every button's accessible name includes the code ("Mark delivered #1209"); pending state announced (`aria-live`/`aria-busy`).

## Acceptance criteria

SC-1 [ORD-008 AC-1]: With driver A having 3 orders and driver B 4, A on a 390px phone sees exactly A's 3 stops and none of B's.
SC-2 [ORD-008 AC-2]: With stops due 09:00, 11:00 and any time, the 09:00 stop is the large card; the other two are under "After that".
SC-3 [ORD-008 AC-3]: With 3 open stops the page reads "3 stops left"; with 1, "1 stop left".
SC-4 [ORD-008 AC-4]: A stop 12 minutes past its time makes the Late chip read "1 past its time" and the card tag show "Late" with "+12 min".
SC-5 [ORD-008 AC-5]: A manager's note on the next stop is shown in the card.
SC-6 [ORD-008 AC-6]: A driver with no stops sees "No stops are assigned to you yet".
SC-7 [ORD-008 AC-7]: When all of A's stops are delivered, "All done for today" is shown.
SC-8 [ORD-008 AC-8]: A request carrying `driverId=<B>` still returns only A's orders.
SC-9 [ORD-008 AC-9]: An earlier-dated undelivered order of A is listed as an open stop ahead of today's.
SC-10 [ORD-008 AC-10]: A requesting B's order id gets 404.
SC-11 [ORD-008 AC-11]: A manager opening `/my-orders` sees the access notice for drivers.
SC-12 [ORD-008 AC-12]: Delivering an open stop dated yesterday keeps it listed under "Delivered today"; "N stops left" drops by one, "Delivered — N so far today" rises by one, the ring total is unchanged.
SC-13 [ORD-008 AC-13]: A stop dated and delivered yesterday is neither shown nor counted today.
SC-14 [ORD-009 AC-1]: Priya with 2 open stops presses "Mark delivered" on the large card; the stop is under "Delivered today", the count reads 1 and the next stop becomes the large card.
SC-15 [ORD-009 AC-2]: After that, the manager's `/orders` shows the order "Delivered".
SC-16 [ORD-009 AC-3]: An order due 10:00 with grace 10, delivered at 10:30 (server clock), shows "Delivered late".
SC-17 [ORD-009 AC-4]: An order due 10:00 delivered at 10:05 shows "Delivered", not late.
SC-18 [ORD-009 AC-5]: Sending deliver again answers success and the stored delivery time is unchanged.
SC-19 [ORD-009 AC-6]: Driver A sending deliver for driver B's order id gets 403 and the order stays undelivered.
SC-20 [ORD-009 AC-7]: Driver A sending an edit of their own order's address gets 403.
SC-21 [ORD-009 AC-8]: Deliver with no session answers 401.
SC-22 [ORD-009 AC-9]: At 390px the large "Mark delivered" button measures at least 44 × 44 px.
SC-23 [ORD-009 AC-10]: A driver sending deliver for an order with no driver gets 403.
SC-24 [ORD-009 AC-11]: With the manager's Today board open, a delivery of a yesterday-dated order raises the board's "Delivered" chip by one on its next read and lists the order as delivered.
SC-25 [ORD-009 AC-12]: An order dated yesterday and due 10:00, delivered today at 08:00, shows "Delivered late".
SC-26 [ORD-007 AC-7]: A manager's deliver on an open assigned order records the assigned driver (Priya), not the manager, as the delivering driver.
SC-27 [ORD-010 AC-1]: "Undo" on my delivered stop makes it an open stop again and the delivered count drops; delivery time and delivered-late mark are cleared.
SC-28 [ORD-010 AC-2]: Undo sent for another driver's delivered order answers 403.
SC-29 [ORD-011 AC-1]: While a delivery is sending, the pressed button shows "Saving…", is disabled, and a second press sends nothing.
SC-30 [ORD-011 AC-2]: With the phone offline, pressing "Mark delivered" shows "Not saved. Check your signal and try again.", the stop stays open and the button works again.
SC-31 [ORD-011 AC-3]: After the connection returns, pressing again delivers the stop exactly once.
SC-32 [ORD-011 AC-4]: While the first load is in flight, "No stops are assigned to you yet" is not shown.
SC-33 [ORD-009 failure table]: Deliver for a non-existent id answers 404; if the manager reassigns or deletes the order, the driver's press gets 403/404 with the not-saved message and the stop disappears on the next read.
SC-34 [ORD-008 AC-8, Privacy]: No `/my-orders` response contains another driver's name, order or customer data.

## Dependencies

- Needs `auth` (session, role `driver`, `RequireRole`), `data` (orders and accounts tables), and `board` (late rule, delivery-day key, minutes past) merged first; this story calls the late rule rather than redefining it.
- Plan items 4 (manager orders) and 5 (Today board) read the same data; no edits to their screens here.
- No external accounts or keys.

## Assumptions

- Pending/failure wording as above; a driver may undo their own delivery; delivery time comes from the server clock (`bizclock`), never the device.
