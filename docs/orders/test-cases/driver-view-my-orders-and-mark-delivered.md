# Test cases — Driver view: my orders and mark delivered

Module: `orders` · Story: `docs/orders/stories/driver-view-my-orders-and-mark-delivered.md` · SRS: ORD-008, ORD-009, ORD-010, ORD-011 · Contract: `docs/architecture/services.md` §3.19, §3.20, §3.22, §3.23

Risk level: **high**. The driver's screen is the only place a driver writes, and the delivered state, the late mark and the weekly counts all depend on it. Permissions (another driver's order, a manager's session on the driver page) and idempotency are covered in full.

Conventions used below:
- Today is `2026-12-31`; yesterday is `2026-12-30`. Times are the business zone, `Asia/Ho_Chi_Minh` (+07:00). Each `Given` that depends on the moment names it with `Given the business's clock reads …`.
- Driver A is **Priya Nair**, driver B is **Jonah Reyes**, and the manager is a manager account. The tester creates these accounts and their orders with `set_db_state` (or the manager's `POST /v1/orders`) before each case; order codes are the ones written in the case, and `{{unique}}` is not needed because each case that writes starts from a reset state.
- "Signs in as Priya" means the tester signs in through `/sign-in` with `{{secret:DRIVER_PASSWORD}}`-style credentials, never a typed value in the file.
- Grace is 10 minutes and the day cut-off 18:00 (the seeded `settings` rules).

## Cases

### Driver's own list (ORD-008)

**Scenario**: Driver sees only their own stops on a 390px phone
**Given**: Priya Nair has 3 open orders dated today and Jonah Reyes has 4 open orders dated today; the tester is signed in as Priya at a 390px-wide viewport
**When**: Priya opens `/my-orders`
**Then**: The page lists exactly Priya's 3 order codes; none of Jonah's 4 codes or customers appears on the page
Traces: SC-1 (ORD-008 AC-1)
Check: render_url

**Scenario**: The earliest-limit stop is the large card, the others are under "After that"
**Given**: Priya has three open orders dated today: one due 09:00, one due 11:00 and one with no time ("any time today")
**When**: Priya opens `/my-orders`
**Then**: The large card shows the 09:00 order's code with "by 09:00"; the 11:00 and the any-time orders are listed under the heading "After that", each with "by 11:00" and "any time today" respectively
Traces: SC-2 (ORD-008 AC-2)
Check: render_url

**Scenario**: Stop count reads "3 stops left" with three open stops and "1 stop left" with one
**Given**: Priya has three open stops dated today (case A), then only one open stop and no delivered stops (case B)
**When**: Priya opens `/my-orders` in case A and then in case B
**Then**: Case A shows the text "3 stops left"; case B shows "1 stop left"
Traces: SC-3 (ORD-008 AC-3)
Check: render_url

**Scenario**: A stop 12 minutes past its time shows the Late chip and the card tag
**Given**: Priya has one open order due 10:00 dated today; the business's clock reads 2026-12-31T10:22:00+07:00 (12 minutes past 10:00 plus grace is not subtracted, so the order is late with minutesPast 12 counted from the due time; grace 10 is applied by the one late rule, so the order is late from 10:10)
**When**: Priya opens `/my-orders`
**Then**: The Late chip reads "1 past its time"; the large card's status tag reads "Late" and shows "+12 min"
Traces: SC-4 (ORD-008 AC-4)
Check: render_url

**Scenario**: The manager's note is shown in the card of the next stop
**Given**: Priya's next stop has the manager's note "Ring twice at the side gate"
**When**: Priya opens `/my-orders`
**Then**: The large card shows the text "Ring twice at the side gate"
Traces: SC-5 (ORD-008 AC-5)
Check: render_url

**Scenario**: A driver with no stops sees the empty message
**Given**: Priya has no orders assigned to her
**When**: Priya opens `/my-orders`
**Then**: The card reads "No stops are assigned to you yet"
Traces: SC-6 (ORD-008 AC-6)
Check: render_url

**Scenario**: All stops delivered shows "All done for today"
**Given**: Priya has two orders dated today, both delivered today
**When**: Priya opens `/my-orders`
**Then**: The card reads "All done for today"; "Delivered today" lists both codes
Traces: SC-7 (ORD-008 AC-7)
Check: render_url

**Scenario**: A request carrying another driver's id returns only the signed-in driver's orders
**Given**: Priya has order P-1 and Jonah has order J-1, both open and dated today; Priya's session cookie is held by the tester
**When**: The tester sends `GET /v1/me/stops?driverId=<Jonah's account id>` as Priya
**Then**: The answer is `400 MALFORMED_REQUEST` with `details[].code = UNKNOWN_PARAMETER` (the contract refuses any parameter on this endpoint); the same call without the parameter answers 200 and lists P-1 and not J-1
Traces: SC-8 (ORD-008 AC-8); contract (GET /v1/me/stops)
Check: fetch_url

**Scenario**: An earlier-dated open order is listed as an open stop ahead of today's
**Given**: Priya has an open order dated 2026-12-30 with no time and an open order dated today due 09:00
**When**: Priya opens `/my-orders`
**Then**: The large card is the order dated 2026-12-30 (earliest date first); today's 09:00 order is under "After that"
Traces: SC-9 (ORD-008 AC-9)
Check: render_url

**Scenario**: Requesting another driver's order by id answers 404
**Given**: Jonah has order J-1; the tester is signed in as Priya
**When**: The tester sends `GET /v1/orders/<J-1 id>` as Priya
**Then**: The answer is `404 NOT_FOUND` with error code `NOT_FOUND`; the body contains no field of J-1
Traces: SC-10 (ORD-008 AC-10)
Check: fetch_url

**Scenario**: A manager opening the driver page sees the driver access notice
**Given**: The tester is signed in as the manager
**When**: The manager opens `/my-orders`
**Then**: The driver-only access notice is shown and no stop card, "Your stops" list or "Mark delivered" button is shown
Traces: SC-11 (ORD-008 AC-11)
Check: render_url

**Scenario**: A manager calling the driver list is refused
**Given**: The tester is signed in as the manager
**When**: The tester sends `GET /v1/me/stops` as the manager
**Then**: The answer is `403 PERMISSION_DENIED`
Traces: SC-11 (ORD-008 AC-11); contract (GET /v1/me/stops)
Check: fetch_url

**Scenario**: An open stop dated yesterday stays listed under "Delivered today" after delivery
**Given**: Priya has an open order dated 2026-12-30 (large card) and one open order dated today; the figures read "2 stops left" and "Delivered — 0 so far today" with a ring total of 2
**When**: Priya presses "Mark delivered" on the large card
**Then**: The stop is listed under "Delivered today"; the text "1 stop left" is shown; "Delivered — 1 so far today" is shown; the ring total is still 2
Traces: SC-12 (ORD-008 AC-12)
Check: interact_page

**Scenario**: A stop dated and delivered yesterday is neither shown nor counted today
**Given**: Priya has an order dated 2026-12-30 delivered on 2026-12-30 and one open order dated today
**When**: The tester sends `GET /v1/me/stops` as Priya
**Then**: The answer is 200; the order dated 2026-12-30 appears in neither `open` nor `delivered`; `figures.total` is 1 and `figures.delivered` is 0
Traces: SC-13 (ORD-008 AC-13)
Check: fetch_url

### Mark delivered (ORD-009)

**Scenario**: Priya marks the large card delivered with one press
**Given**: Priya has two open orders dated today, due 09:00 (large card) and 11:00; the figures read "2 stops left"
**When**: Priya presses "Mark delivered" on the large card
**Then**: The 09:00 order is listed under "Delivered today"; "1 stop left" and "Delivered — 1 so far today" are shown; the large card becomes the 11:00 order
Traces: SC-14 (ORD-009 AC-1)
Check: interact_page

**Scenario**: The manager's orders table shows the delivered order as "Delivered"
**Given**: Priya's order P-1 is open, dated today; the tester has delivered it through `POST /v1/orders/<P-1 id>/deliver` as Priya
**When**: The manager opens `/orders` with the Search field set to "P-1 code"
**Then**: The row for the order's code shows the status badge "Delivered"
Traces: SC-15 (ORD-009 AC-2)
Check: render_url

**Scenario**: A delivery at 30 minutes past a 10:00 limit with 10 minutes grace is delivered late
**Given**: The business's clock reads 2026-12-31T10:30:00+07:00; Priya has an open order dated today due 10:00
**When**: The tester sends `POST /v1/orders/<id>/deliver` as Priya
**Then**: The answer is `200` with the order's `status` `delivered` and `late` `overdue`; the order's `minutesPast` is `null`
Traces: SC-16 (ORD-009 AC-3)
Check: fetch_url

**Scenario**: A delivery at 10:05 against a 10:00 limit is delivered on time
**Given**: The business's clock reads 2026-12-31T10:05:00+07:00; Priya has an open order dated today due 10:00
**When**: The tester sends `POST /v1/orders/<id>/deliver` as Priya
**Then**: The answer is `200` with `status` `delivered` and `late` `ok`
Traces: SC-17 (ORD-009 AC-4)
Check: fetch_url

**Scenario**: Delivering a delivered order again keeps the first delivery time
**Given**: The business's clock reads 2026-12-31T10:05:00+07:00; Priya's order was delivered at 10:05; the clock is then moved to 2026-12-31T10:20:00+07:00
**When**: The tester sends `POST /v1/orders/<id>/deliver` as Priya a second time
**Then**: The answer is `200` with the same order; the delivery time shown by `GET /v1/orders/<id>` as the manager is still 10:05 (the second call does not overwrite it)
Traces: SC-18 (ORD-009 AC-5)
Check: fetch_url

**Scenario**: Driver A cannot deliver driver B's order
**Given**: Jonah's order J-1 is open and dated today; the tester is signed in as Priya
**When**: The tester sends `POST /v1/orders/<J-1 id>/deliver` as Priya
**Then**: The answer is `403 PERMISSION_DENIED`; `GET /v1/orders/<J-1 id>` as the manager still shows status `assigned`
Traces: SC-19 (ORD-009 AC-6)
Check: fetch_url

**Scenario**: A driver cannot edit the address of their own order
**Given**: Priya's order P-1 is open with the address "3 Quay Street"; the tester is signed in as Priya
**When**: The tester sends `PUT /v1/orders/<P-1 id>` with body `{"address":"9 Mill Road"}` as Priya
**Then**: The answer is `403 PERMISSION_DENIED`; the stored address of P-1 remains "3 Quay Street"
Traces: SC-20 (ORD-009 AC-7)
Check: fetch_url

**Scenario**: A driver's deliver request with a body is refused as malformed
**Given**: Priya's order P-1 is open and dated today; the tester is signed in as Priya
**When**: The tester sends `POST /v1/orders/<P-1 id>/deliver` as Priya with body `{"status":"delivered"}`
**Then**: The answer is `400 MALFORMED_REQUEST`; P-1 remains `assigned`
Traces: contract (POST /v1/orders/{id}/deliver)
Check: fetch_url

**Scenario**: Deliver with no session answers 401
**Given**: No session cookie is sent; Priya's order P-1 is open
**When**: The tester sends `POST /v1/orders/<P-1 id>/deliver` with no cookie
**Then**: The answer is `401 UNAUTHENTICATED`; P-1 remains `assigned`
Traces: SC-21 (ORD-009 AC-8)
Check: fetch_url

**Scenario**: The large "Mark delivered" button is at least 44 by 44 pixels at 390px
**Given**: The viewport is 390px wide; Priya has an open stop as the large card
**When**: Priya opens `/my-orders`
**Then**: The element `button[aria-label^="Mark delivered"]` inside the large card measures at least 44px wide and at least 44px high
Traces: SC-22 (ORD-009 AC-9)
Check: measure_styles

**Scenario**: Driver cannot deliver an order that has no driver
**Given**: Order N-1 is dated today and has no driver; the tester is signed in as Priya
**When**: The tester sends `POST /v1/orders/<N-1 id>/deliver` as Priya
**Then**: The answer is `403 PERMISSION_DENIED`; N-1 remains `waiting`
Traces: SC-23 (ORD-009 AC-10)
Check: fetch_url

**Scenario**: A delivery of a yesterday-dated order is shown on the manager's board on its next read
**Given**: The manager's Today board is read once showing "Delivered" count X; Priya has an open order dated 2026-12-30 with no driver change
**When**: Priya delivers that order through `POST /v1/orders/<id>/deliver`, and the manager's `GET /v1/board/today` is read again
**Then**: The board's "Delivered" count is X+1; the order is listed among the board's delivered orders with status `delivered`
Traces: SC-24 (ORD-009 AC-11)
Check: fetch_url

**Scenario**: An order dated yesterday and due 10:00, delivered today at 08:00, is delivered late
**Given**: The business's clock reads 2026-12-31T08:00:00+07:00; Priya has an open order dated 2026-12-30 due 10:00
**When**: The tester sends `POST /v1/orders/<id>/deliver` as Priya
**Then**: The answer is `200` with `status` `delivered` and `late` `overdue`
Traces: SC-25 (ORD-009 AC-12)
Check: fetch_url

**Scenario**: A manager's delivery records the assigned driver, not the manager
**Given**: The tester is signed in as the manager; Priya's open order P-1 is assigned to Priya
**When**: The manager sends `POST /v1/orders/<P-1 id>/deliver`
**Then**: The answer is `200` with `status` `delivered`; the record's delivering driver is Priya's account id, and the manager's account id is not recorded anywhere in the order
Traces: SC-26 (ORD-007 AC-7)
Check: fetch_url

### Undo (ORD-010)

**Scenario**: Undo returns a delivered stop to the open list and clears the delivery
**Given**: Priya has a delivered stop dated today, delivered at 10:30 and late; the figures read "Delivered — 1 so far today"
**When**: Priya presses "Undo" beside the stop
**Then**: The stop is listed as an open stop again; "Delivered — 0 so far today" is shown; the order reads status `assigned` with no delivery time and no late mark (`late` `ok` or `overdue` by the open rule only)
Traces: SC-27 (ORD-010 AC-1)
Check: interact_page

**Scenario**: Undo sent for another driver's delivered order answers 403
**Given**: Jonah's order J-1 is delivered; the tester is signed in as Priya
**When**: The tester sends `POST /v1/orders/<J-1 id>/undo-delivery` as Priya
**Then**: The answer is `403 PERMISSION_DENIED`; J-1 remains `delivered`
Traces: SC-28 (ORD-010 AC-2)
Check: fetch_url

### Pending, failure and loading on the phone (ORD-011)

**Scenario**: The pressed button shows "Saving…", is disabled and a second press sends nothing
**Given**: Priya has two open stops; the tester holds the server's answer to `POST /v1/orders/<id>/deliver` open
**When**: Priya presses "Mark delivered" on the large card, then presses it again while the answer is held
**Then**: The button reads "Saving…" and is disabled; exactly one deliver request has been sent; the stop is still in its place until the held answer arrives
Traces: SC-29 (ORD-011 AC-1)
Check: interact_page

**Scenario**: With the phone offline the press shows the not-saved message and the stop stays open
**Given**: The next deliver request from the page fails at the network level (the connection is aborted, as with a phone without signal); Priya has an open stop as the large card
**When**: Priya presses "Mark delivered"
**Then**: The text "Not saved. Check your signal and try again." is shown; the stop remains in the open list with its "Mark delivered" button; the button is enabled again
Traces: SC-30 (ORD-011 AC-2)
Check: interact_page

**Scenario**: After the connection returns, pressing again delivers the stop exactly once
**Given**: The previous case has happened: the stop shows the not-saved message and the button is enabled; the connection is restored
**When**: Priya presses "Mark delivered" again
**Then**: One deliver request succeeds; the stop moves under "Delivered today"; "Delivered — 1 so far today" is shown; the server holds one delivery for that order with one delivery time
Traces: SC-31 (ORD-011 AC-3)
Check: interact_page

**Scenario**: "No stops are assigned" is not shown while the first load is in flight
**Given**: Priya has two open stops; the tester holds the server's answer to `GET /v1/me/stops` open
**When**: Priya opens `/my-orders`
**Then**: The text "No stops are assigned to you yet" is not shown while the answer is held; after the held answer is released the two stops are shown
Traces: SC-32 (ORD-011 AC-4)
Check: interact_page

**Scenario**: Deliver for an order id that does not exist answers 404
**Given**: The tester is signed in as Priya; no order has the id `00000000-0000-0000-0000-000000000000`
**When**: The tester sends `POST /v1/orders/00000000-0000-0000-0000-000000000000/deliver` as Priya
**Then**: The answer is `404 NOT_FOUND`
Traces: SC-33 (ORD-009 failure table)
Check: fetch_url

**Scenario**: A manager reassigns the order while the driver's page is open; the driver's press is refused and the stop leaves the list
**Given**: Priya's page shows open order P-1 as the large card; the manager has reassigned P-1 to Jonah before Priya presses
**When**: Priya presses "Mark delivered" on P-1
**Then**: The text "Not saved. Check your signal and try again." is shown; the server answered 403 for the press; after the page is reloaded P-1 is no longer in Priya's list
Traces: SC-33 (ORD-009 failure table)
Check: interact_page

**Scenario**: A manager deleted the order while the driver's page is open; the press is refused
**Given**: Priya's page shows open order P-2 as the large card; the manager has deleted P-2 before Priya presses
**When**: Priya presses "Mark delivered" on P-2
**Then**: The text "Not saved. Check your signal and try again." is shown; the server answered 404 for the press; after the page is reloaded P-2 is no longer in Priya's list
Traces: SC-33 (ORD-009 failure table)
Check: interact_page

### Privacy (ORD-008 and the privacy rule)

**Scenario**: The driver list response carries no other driver's data
**Given**: Priya has order P-1 for customer "Harbour Cafe"; Jonah has order J-1 for customer "Quay Bakery" and driver name "Jonah Reyes"
**When**: The tester sends `GET /v1/me/stops` as Priya
**Then**: The body contains P-1's code and "Harbour Cafe" and does not contain "Jonah Reyes", J-1's code, "Quay Bakery" or Jonah's email address
Traces: SC-34 (ORD-008 AC-8, privacy rule)
Check: fetch_url

**Scenario**: The driver undoes their own delivery on the manager's terms is not needed; undo of a stop not theirs from the page is refused — PLACEHOLDER-REMOVED

## Not checked here

- **Real radio loss on a phone.** The offline case (SC-30) simulates the failed request with an aborted network call; a phone losing signal mid-press cannot be produced on the test machine.
- **1 Mbps response time for marking delivered** (SRS §6, one second on a cold cache). No instrument in this pipeline measures network throughput; not a case here.
- **Wording of the access notice** on `/my-orders` for a manager (SC-11). The approved design draws it; this file checks its presence and the absence of the stop list, not its exact words, because the story does not quote them.
- **Photo or signature proof, customer tracking, driver-manager chat, map, offline queueing**: deliberately not built (SRS §3). No case.
- **Manager's "Mark delivered" button on `/orders/:id`** (ORD-007): built and tested by the manager orders story; only its API call (SC-26) is checked here.
- **Board and Orders table screens** (SC-15, SC-24): the rendering of those screens belongs to the manager orders and Today board stories; here the delivered state is read on their page or their endpoint only.

## Criteria coverage

| Criterion | Cases |
|---|---|
| SC-1 | Driver sees only their own stops on a 390px phone |
| SC-2 | Earliest-limit stop is the large card |
| SC-3 | "3 stops left" / "1 stop left" |
| SC-4 | Late chip and card tag with "+12 min" |
| SC-5 | Manager's note in the card |
| SC-6 | No stops message |
| SC-7 | "All done for today" |
| SC-8 | Request carrying driverId=B returns only A's orders (400 for the parameter; list without it) |
| SC-9 | Earlier-dated open order ahead of today's |
| SC-10 | Another driver's order by id answers 404 |
| SC-11 | Manager on the driver page: access notice; manager on the driver list: 403 |
| SC-12 | Delivering yesterday-dated stop keeps it under "Delivered today" and moves the counts |
| SC-13 | Yesterday-delivered stop neither shown nor counted |
| SC-14 | Large-card press moves the stop and the count |
| SC-15 | Manager's orders show "Delivered" |
| SC-16 | 10:30 delivery against 10:00 limit is late |
| SC-17 | 10:05 delivery is on time |
| SC-18 | Second delivery keeps the first time |
| SC-19 | Driver cannot deliver another driver's order (403) |
| SC-20 | Driver cannot edit own order's address (403) |
| SC-21 | Deliver with no session (401) |
| SC-22 | Large button at least 44 × 44 px at 390px |
| SC-23 | Driver cannot deliver an order with no driver (403) |
| SC-24 | Board's Delivered count rises on its next read |
| SC-25 | Yesterday-dated order delivered at 08:00 today is late |
| SC-26 | Manager's deliver records the assigned driver |
| SC-27 | Undo clears the delivery and the late mark |
| SC-28 | Undo of another driver's order answers 403 |
| SC-29 | Pending state "Saving…", disabled, one request |
| SC-30 | Offline press shows the not-saved message and keeps the stop open |
| SC-31 | Retry after reconnect delivers exactly once |
| SC-32 | No "No stops" message while the first load is in flight |
| SC-33 | Non-existent id 404; reassigned or deleted order refused with the message |
| SC-34 | Driver list carries no other driver's data |

Contract cases added beyond the criteria: deliver with a body → 400 (`MALFORMED_REQUEST`); manager calling `/v1/me/stops` → 403; unknown parameter on `/v1/me/stops` → 400.

## Manual cases

None. Every case has an instrument: `fetch_url`, `render_url`, `measure_styles` or `interact_page`.
