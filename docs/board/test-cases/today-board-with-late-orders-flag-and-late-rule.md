# Test cases — Today board with late orders flag and late rule

Module: `board` · Story: `docs/board/stories/today-board-with-late-orders-flag-and-late-rule.md` · Requirements: BOARD-001 … BOARD-005 (`docs/board/SRS.md`) · Contract: `docs/architecture/services.md` §2.3, §3.10, §3.11, §3.17, §3.23

Risk level: **high**. The late flag decides what the manager is told about every delivery, and the figures on the board must agree with the report. Every late-rule case is run against the server, and every page case against the rendered board.

## Fixture and conventions

- **F-settings**: the one `rules` record holds `graceMinutes` 10, `dayCutoff` `18:00`, `orderIntake` `Typed in by the manager` unless a case says otherwise. Business zone `Asia/Ho_Chi_Minh` (no `site.timeZone` set, site language `vi-VN` is not used except in SC-16).
- **F-accounts**: the manager signs in with `{{secret:MANAGER_EMAIL}}` and `{{secret:MANAGER_PASSWORD}}`. The driver Priya Nair is a driver account; if the seed lacks her, the tester creates her with `set_db_state` before the case. Seven driver accounts exist only where a case says so.
- **F-clock**: every case names the business clock it runs at. "Pinned at T" means the tester restarts the backend with the business clock set to T in the business zone, and the test date is 2026-12-31 (Thursday) unless the case says otherwise.
- **F-orders**: orders are created with `set_db_state` (or `POST /v1/orders` by the manager) using the fields the case lists. Codes are unique per case (`#1211`, `#1212`, …).
- Late-rule values are read from `GET /v1/orders/{id}` (fields `late`, `minutesPast`, `status`) and `GET /v1/board/today`. The page is read after sign-in in `interact_page`.

## Late rule (BOARD-001)

**Scenario**: Open order due 10:00 is not late at 10:10
**Given**: F-settings; F-clock pinned at 2026-12-31T10:10:00+07:00; an open order `#1201` dated 2026-12-31, `dueBy` 10:00, driver Priya Nair, not delivered
**When**: the manager reads `GET /v1/orders/{id}` for `#1201`
**Then**: the response is `200`; `late` is `ok`; `minutesPast` is `null`; `status` is `assigned`
Traces: SC-1 (BOARD-001 AC-1)
Check: fetch_url

**Scenario**: Open order due 10:00 is late at 10:11 with "+11 min" on the board
**Given**: F-settings; F-clock pinned at 2026-12-31T10:11:30+07:00; open order `#1202`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1202`; then the manager signs in and opens `/today`
**Then**: the API answers `late` `overdue` and `minutesPast` `11`; on `/today` the tag for `#1202` reads "Late" with the figure "+11 min" and `#1202` is listed under "Late now"
Traces: SC-2 (BOARD-001 AC-2)
Check: fetch_url for the API read; the page read is a second case under SC-2 below

**Scenario**: The "+11 min" figure is shown on the rendered board
**Given**: as the previous case (order `#1202`, clock pinned at 10:11:30)
**When**: the manager signs in through `/sign-in` and the board loads
**Then**: the visible text of the `#1202` row contains "Late" and "+11 min"; the text "+11 min" appears nowhere on a row whose order is not late
Traces: SC-2 (BOARD-001 AC-2)
Check: interact_page (sign in with the manager's secrets, wait for "Today", read the row for `#1202`)

**Scenario**: Open order with no time is not late at 17:59
**Given**: F-settings (cut-off 18:00); F-clock pinned at 2026-12-31T17:59:00+07:00; open order `#1203`, dated 2026-12-31, `dueBy` null, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1203`
**Then**: `late` is `ok`; `minutesPast` is `null`
Traces: SC-3 (BOARD-001 AC-3)
Check: fetch_url

**Scenario**: Open order with no time is late at 18:01
**Given**: F-settings (cut-off 18:00); F-clock pinned at 2026-12-31T18:01:00+07:00; open order `#1204`, dated 2026-12-31, `dueBy` null, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1204`
**Then**: `late` is `overdue`; `minutesPast` is `1`
Traces: SC-4 (BOARD-001 AC-4)
Check: fetch_url

**Scenario**: Open order dated yesterday is late at 08:00 and carries no minutes figure
**Given**: F-clock pinned at 2026-12-31T08:00:00+07:00; open order `#1205`, dated 2026-12-30, `dueBy` 09:00, driver Priya Nair, not delivered
**When**: the manager reads `GET /v1/orders/{id}` for `#1205`
**Then**: `late` is `overdue`; `minutesPast` is `null`
Traces: SC-5 (BOARD-001 AC-5), SC-15 (BOARD-001 AC-15)
Check: fetch_url

**Scenario**: Open order dated tomorrow is never late
**Given**: F-clock pinned at 2026-12-31T23:59:00+07:00; open order `#1206`, dated 2027-01-01, `dueBy` 00:30, driver Priya Nair, not delivered
**When**: the manager reads `GET /v1/orders/{id}` for `#1206`
**Then**: `late` is `ok`; `minutesPast` is `null`
Traces: SC-6 (BOARD-001 AC-6)
Check: fetch_url

**Scenario**: Order due 10:00 and delivered at 10:30 is recorded delivered late and is not counted late now
**Given**: F-clock pinned at 2026-12-31T10:30:00+07:00; open order `#1207`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair
**When**: Priya Nair marks `#1207` delivered through `POST /v1/orders/{id}/deliver`; then the clock is read at 11:00 (the tester pins the clock to 2026-12-31T11:00:00+07:00 and the manager reads `GET /v1/orders/{id}` and `GET /v1/board/today`)
**Then**: the order reads `status` `delivered`; `late` is `overdue` (the delivered-late mark, stored at delivery); `minutesPast` is `null`; in `GET /v1/board/today` `figures.lateNow` does not count `#1207`
Traces: SC-7 (BOARD-001 AC-7)
Check: fetch_url

**Scenario**: Order due 10:00 and delivered at 10:05 is neither late nor delivered late
**Given**: F-clock pinned at 2026-12-31T10:05:00+07:00; open order `#1208`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair
**When**: Priya Nair marks `#1208` delivered through `POST /v1/orders/{id}/deliver`; then the manager reads `GET /v1/orders/{id}` for `#1208`
**Then**: `status` is `delivered`; `late` is `ok`; `minutesPast` is `null`
Traces: SC-8 (BOARD-001 AC-8)
Check: fetch_url

**Scenario**: Raising grace from 10 to 20 clears a borderline late flag on the next read
**Given**: F-clock pinned at 2026-12-31T10:15:00+07:00; open order `#1209`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair; F-settings grace 10
**When**: the manager reads `GET /v1/orders/{id}` for `#1209` (before); then sends `PUT /v1/settings/rules` with `{"graceMinutes": 20}`; then reads `GET /v1/orders/{id}` for `#1209` again (after)
**Then**: before: `late` is `overdue`; the `PUT` answers `200` with `graceMinutes` 20; after: `late` is `ok` and `minutesPast` is `null`, with no job run in between
Traces: SC-9 (BOARD-001 AC-9)
Check: fetch_url

**Scenario**: A delivered-late order stays delivered late after grace is raised
**Given**: an order `#1210`, dated 2026-12-31, `dueBy` 10:00, delivered at 10:30 (recorded delivered late under grace 10); F-clock pinned at 2026-12-31T11:00:00+07:00
**When**: the manager reads `GET /v1/orders/{id}` for `#1210`; then sends `PUT /v1/settings/rules` with `{"graceMinutes": 60}`; then reads `GET /v1/orders/{id}` again
**Then**: before and after: `status` is `delivered` and `late` is `overdue`; the stored mark is not rewritten by the rule change
Traces: SC-10 (BOARD-001 AC-10)
Check: fetch_url

**Scenario**: The board shows the server's flags when the browser clock is two hours wrong
**Given**: order `#1211`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair; F-clock pinned at 2026-12-31T10:11:30+07:00 (server); the browser clock is set two hours ahead of the server (12:11:30 local)
**When**: the manager signs in and `/today` loads
**Then**: `#1211` is shown as late with "+11 min" (the server's flag), and the figure in "Late now" equals the `lateNow` of `GET /v1/board/today` read at the same moment
Traces: SC-11 (BOARD-001 AC-11)
Check: interact_page (if the instrument cannot move the browser's clock, this case is UNVERIFIED and says so)

**Scenario**: Order due 10:00 at grace 10 is not late when the server clock reads 10:10:59
**Given**: F-settings grace 10; F-clock pinned at 2026-12-31T10:10:59+07:00; open order `#1212`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1212`
**Then**: `late` is `ok` and `minutesPast` is `null` (compared as 10:10)
Traces: SC-12 (BOARD-001 AC-12)
Check: fetch_url

**Scenario**: The same order is late with "+11 min" when the server clock reads 10:11:00
**Given**: F-settings grace 10; F-clock pinned at 2026-12-31T10:11:00+07:00; open order `#1212`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1212`
**Then**: `late` is `overdue` and `minutesPast` is `11`
Traces: SC-13 (BOARD-001 AC-13)
Check: fetch_url

**Scenario**: No-time order dated today at 18:05 is late with "+5 min"
**Given**: F-settings cut-off 18:00; F-clock pinned at 2026-12-31T18:05:00+07:00; open order `#1213`, dated 2026-12-31, `dueBy` null, driver Priya Nair
**When**: the manager reads `GET /v1/orders/{id}` for `#1213`
**Then**: `late` is `overdue` and `minutesPast` is `5`
Traces: SC-14 (BOARD-001 AC-14)
Check: fetch_url

**Scenario**: The same flag and minutes come from the orders list, one order and the today view
**Given**: F-clock pinned at 2026-12-31T10:11:30+07:00; open order `#1202` as in SC-2 (due 10:00, late)
**When**: the manager reads `GET /v1/orders`, `GET /v1/orders/{id}` for `#1202` and `GET /v1/board/today`
**Then**: all three carry `#1202` with `late` `overdue` and `minutesPast` `11`; the three values are identical
Traces: SC-17 (BOARD-001 AC-2)
Check: fetch_url

**Scenario**: With no `site.timeZone` and language vi-VN, the day is cut in Asia/Ho_Chi_Minh
**Given**: `site.timeZone` is not set in `content.json`; the site language is `vi-VN`; the business clock is pinned at 2026-12-31T00:30:00+07:00 (2026-12-30T17:30:00Z); order `#1214`, dated 2026-12-30, `dueBy` 17:00, driver Priya Nair, not yet delivered
**When**: Priya Nair marks `#1214` delivered through `POST /v1/orders/{id}/deliver` at that moment; then the manager reads `GET /v1/board/today`
**Then**: the delivery is recorded on 2026-12-31 local (the delivery day), so `#1214` is in `orders` with `status` `delivered` and counts in `figures.delivered`
Traces: SC-16 (BOARD-001 AC-16)
Check: fetch_url

## Today view (BOARD-002)

**Scenario**: The today view counts five orders into the board figures
**Given**: F-clock pinned at 2026-12-31T10:11:30+07:00; five orders dated 2026-12-31: `#1221` delivered (by Priya Nair, at 09:00), `#1222` delivered (by Priya Nair, at 09:30), `#1223` assigned to Priya Nair `dueBy` 09:00 (not late), `#1224` assigned to Priya Nair `dueBy` 10:00 (late), `#1225` open with no driver
**When**: the manager reads `GET /v1/board/today`
**Then**: `200`; `figures` is `{"total":5,"delivered":2,"open":3,"assigned":2,"noDriver":1,"lateNow":1}`; `orders` has five entries
Traces: SC-18 (BOARD-002 AC-1)
Check: fetch_url

**Scenario**: An undelivered order from yesterday is listed and counted late
**Given**: F-clock pinned at 2026-12-31T08:00:00+07:00; open order `#1226`, dated 2026-12-30, `dueBy` 09:00, driver Priya Nair, not delivered
**When**: the manager reads `GET /v1/board/today`
**Then**: `#1226` is in `orders` with `late` `overdue` and `minutesPast` `null`; `figures.lateNow` includes it
Traces: SC-19 (BOARD-002 AC-2)
Check: fetch_url

**Scenario**: An order dated yesterday and delivered yesterday is not in today's view
**Given**: F-clock pinned at 2026-12-31T08:00:00+07:00; order `#1227`, dated 2026-12-30, delivered at 2026-12-30T10:00:00+07:00 by Priya Nair
**When**: the manager reads `GET /v1/board/today`
**Then**: `#1227` is not in `orders`; no figure counts it
Traces: SC-20 (BOARD-002 AC-3)
Check: fetch_url

**Scenario**: An open order dated yesterday, delivered today, stays listed as delivered and is not counted late now
**Given**: F-clock pinned at 2026-12-31T08:00:00+07:00; open order `#1228`, dated 2026-12-30, `dueBy` 09:00, driver Priya Nair; `GET /v1/board/today` read first (before)
**When**: the clock is pinned at 2026-12-31T09:30:00+07:00; Priya Nair marks `#1228` delivered through `POST /v1/orders/{id}/deliver`; then `GET /v1/board/today` is read (after)
**Then**: before and after: `total` is unchanged; after: `figures.delivered` is one more, `figures.open` is one fewer; `#1228` is in `orders` with `status` `delivered`; `#1228` is not counted in `figures.lateNow`
Traces: SC-21 (BOARD-002 AC-3a)
Check: fetch_url

**Scenario**: A Sunday order delivered on time Monday counts in Monday's Delivered figure and in neither the bar chart nor the weekly gauge
**Given**: F-clock pinned at 2026-12-28T10:00:00+07:00 (Monday; `weekStart` is 2026-12-28); order `#1229`, dated 2026-12-27 (Sunday), `dueBy` 09:00, driver Priya Nair, delivered at 2026-12-28T09:30:00+07:00 (on time)
**When**: the manager reads `GET /v1/board/today`
**Then**: `#1229` is in `orders` with `status` `delivered`; `figures.delivered` counts it; `weekChart` has no entry dated 2026-12-27; `onTimeRate` does not include `#1229` (it reads `null` when it is the only delivery of the week)
Traces: SC-22 (BOARD-002 AC-3b)
Check: fetch_url

**Scenario**: An open order dated tomorrow is in no list, figure or chart
**Given**: F-clock pinned at 2026-12-31T10:00:00+07:00; open order `#1230`, dated 2027-01-01, `dueBy` 09:00, no driver
**When**: the manager reads `GET /v1/board/today`
**Then**: `#1230` is not in `orders`; `figures.total` and `figures.noDriver` do not count it; no `lineChart` or `weekChart` entry is dated 2027-01-01 and no entry counts `#1230`
Traces: SC-23 (BOARD-002 AC-3c)
Check: fetch_url

**Scenario**: Seven drivers give seven per-driver entries, the idle one with zero counts
**Given**: seven driver accounts exist (Priya Nair and six others); Priya has two open stops dated 2026-12-31 and one delivered stop; the seventh driver has no stops
**When**: the manager reads `GET /v1/board/today`
**Then**: `drivers` has exactly seven entries; the seventh driver's entry has `open` 0, `delivered` 0 and `orderIds` `[]`; Priya's entry has `open` 2, `delivered` 1, with her open stops first
Traces: SC-24 (BOARD-002 AC-4)
Check: fetch_url

**Scenario**: Orders on twelve different days give the last nine days in the line series
**Given**: F-clock pinned at 2026-12-31T12:00:00+07:00; one order on each of twelve dates 2026-12-20 through 2026-12-31 (one per date, each delivered or open)
**When**: the manager reads `GET /v1/board/today`
**Then**: `lineChart` has exactly nine entries, dated 2026-12-23 through 2026-12-31 in that order (oldest first); no entry dated before 2026-12-23 appears
Traces: SC-25 (BOARD-002 AC-5)
Check: fetch_url

**Scenario**: On-time rate of eight delivered orders with two late is 75 and equals the report's rate
**Given**: F-clock pinned at 2026-12-31T12:00:00+07:00; eight orders dated this week (2026-12-28 to 2026-12-31), all delivered; two of them delivered after their limit (recorded delivered late), six on time
**When**: the manager reads `GET /v1/board/today` and then `GET /v1/reports/weekly?week=this`
**Then**: `onTimeRate` is `75`; the report's `onTimeRate` for `this` is `75`
Traces: SC-26 (BOARD-002 AC-6)
Check: fetch_url

**Scenario**: Nothing delivered this week gives no on-time rate in the API
**Given**: F-clock pinned at 2026-12-31T12:00:00+07:00; open orders dated 2026-12-28 to 2026-12-31 only, none delivered
**When**: the manager reads `GET /v1/board/today`
**Then**: `onTimeRate` is `null`
Traces: SC-27 (BOARD-002 AC-7)
Check: fetch_url

**Scenario**: The on-time gauge reads 0% when nothing was delivered this week
**Given**: the state of the previous case (no delivery this week); the manager is signed in
**When**: `/today` loads and the gauge "On time this week" is read
**Then**: the gauge shows the figure "0%" beside the label "On time this week"
Traces: SC-27 (BOARD-002 AC-7)
Check: interact_page

**Scenario**: A driver or a visitor is refused the today view
**Given**: a driver session (Priya Nair signed in) in one run; a request with no cookie in another
**When**: each requests `GET /v1/board/today`
**Then**: the driver's request answers `403` with `error.code` `PERMISSION_DENIED`; the cookieless request answers `401` with `error.code` `UNAUTHENTICATED`; both bodies follow the error envelope with `request_id` set and the `X-Request-Id` header echoed
Traces: SC-28 (BOARD-002 AC-8, AC-9)
Check: fetch_url

**Scenario**: The manager's today view has the contracted shape
**Given**: the manager is signed in; F-clock pinned at 2026-12-31T10:11:30+07:00; the orders of SC-18 exist
**When**: the manager reads `GET /v1/board/today`
**Then**: `200`; the body has keys `today` ("2026-12-31"), `weekStart`, `orders`, `figures`, `drivers`, `lineChart`, `weekChart`, `onTimeRate`; `figures` has keys `total`, `delivered`, `open`, `assigned`, `noDriver`, `lateNow`; each `drivers[]` entry has `id`, `name`, `open`, `delivered`, `orderIds`
Traces: contract (GET /v1/board/today)
Check: fetch_url

**Scenario**: The today view refuses an unknown query parameter
**Given**: the manager is signed in
**When**: the manager requests `GET /v1/board/today?day=2026-12-30`
**Then**: `400` with `error.code` `MALFORMED_REQUEST` and `details[0].code` `UNKNOWN_PARAMETER`, naming `day`; no board data is returned
Traces: contract (GET /v1/board/today)
Check: fetch_url

**Scenario**: No orders today: the figures are zero and the lists are empty
**Given**: F-clock pinned at 2026-12-31T08:00:00+07:00; no order dated today or undelivered from earlier exists
**When**: the manager reads `GET /v1/board/today`
**Then**: `figures` is all zero; `orders` is `[]`; each driver entry reads `open` 0 and `delivered` 0
Traces: SRS BOARD failure table, empty row (not an SC)
Check: fetch_url

## Today screen and assigning (BOARD-003, BOARD-004)

**Scenario**: A manager signing in lands on the Today screen with its parts
**Given**: the manager's account exists; the orders of SC-18 exist
**When**: the manager signs in on the sign-in page with `{{secret:MANAGER_EMAIL}}` and `{{secret:MANAGER_PASSWORD}}` and presses the sign-in button
**Then**: the page is `/today`; the heading "Today" and a long date show; the chips "Late — 1 past its time", "Delivered — 2 so far today" and "No driver — 1 still waiting" show; the texts "Delivered and late, last working days", "This week", "On time this week", "Orders today", "Delivered today", "Late now" and "Waiting for a driver" show; at least one driver card shows
Traces: SC-29 (BOARD-003 AC-1)
Check: interact_page

**Scenario**: Two late open orders read "2 past their time" and both are listed in Late now
**Given**: two open orders dated 2026-12-31 past their limit (`#1241` assigned to Priya Nair, `#1242` assigned to a second driver), clock pinned at 2026-12-31T10:20:00+07:00
**When**: the manager signs in and `/today` loads
**Then**: the chip reads "Late — 2 past their time"; under "Late now" both `#1241` and `#1242` are listed with their drivers' names and status tag "Late"
Traces: SC-30 (BOARD-003 AC-2)
Check: interact_page

**Scenario**: One late open order reads "1 past its time"
**Given**: one open order dated 2026-12-31 past its limit (`#1243`), clock pinned at 2026-12-31T10:20:00+07:00; no other late order
**When**: the manager signs in and `/today` loads
**Then**: the chip reads "Late — 1 past its time" (singular, no "its time" plural)
Traces: SC-30 (BOARD-003 AC-3)
Check: interact_page

**Scenario**: Pressing the late chip scrolls the page to "Late now"
**Given**: the manager is on `/today` with at least one late order listed under "Late now", the page scrolled to the top
**When**: the manager presses the chip "Late — 1 past its time" (or "Late — 2 past their time")
**Then**: the heading "Late now" is inside the visible viewport after the press
Traces: SC-31 (BOARD-003 AC-4)
Check: interact_page

**Scenario**: The Delivered chip opens the orders for today's delivery day
**Given**: order `#1251`, dated 2026-12-30, delivered today (2026-12-31) by Priya Nair; the manager is on `/today`
**When**: the manager presses the chip "Delivered — N so far today"
**Then**: the address changes to `/orders?status=delivered&deliveredOn=2026-12-31`; the Orders table shows status "Delivered" as the filter; `#1251` is listed among the rows
Traces: SC-32 (BOARD-003 AC-5)
Check: interact_page

**Scenario**: With no order waiting, the screen shows the all-assigned lines and no Assign button
**Given**: every open order has a driver; the manager is on `/today`
**When**: the page loads
**Then**: the card reads "Every order has a driver" with "Nothing is waiting for a driver." below it; no button "Assign now" is shown
Traces: SC-33 (BOARD-003 AC-6)
Check: interact_page

**Scenario**: With every order of the day delivered, Late is zero and the empty lines show
**Given**: every order dated 2026-12-31 is delivered and none is open; the manager is on `/today`
**When**: the page loads
**Then**: the chip reads "Late — 0 past their time"; "Late now" shows "Nothing is running late."; the waiting queue shows "Nothing is waiting for a driver."
Traces: SC-33 (BOARD-003 AC-13)
Check: interact_page

**Scenario**: A delivery appears on the board within a minute without a reload
**Given**: the manager is on `/today` showing order `#1261` as open with Priya Nair; Priya's delivered chip reads the count before the delivery
**When**: Priya Nair marks `#1261` delivered through `POST /v1/orders/{id}/deliver` in a second session; the manager's page is left untouched for 60 seconds
**Then**: without a reload the chip "Delivered — N so far today" has increased by one and `#1261` is shown in Priya's card as "Delivered"
Traces: SC-34 (BOARD-003 AC-7)
Check: interact_page

**Scenario**: An order passing its limit moves to Late now within a minute without a reload
**Given**: order `#1262`, dated 2026-12-31, `dueBy` 10:00, driver Priya Nair, open; the server's business clock is pinned at 2026-12-31T10:10:30+07:00, the manager is on `/today` and `#1262` is not in "Late now"
**When**: the clock passes 10:11 (the tester moves the pinned clock to 2026-12-31T10:11:05+07:00) and the manager's page is left untouched for 60 seconds
**Then**: without a reload `#1262` appears under "Late now" with the tag "Late"; the chip reads "Late — 1 past its time"
Traces: SC-34 (BOARD-003 AC-8)
Check: interact_page

**Scenario**: A driver with no stops reads "No stops today"
**Given**: driver account Priya Nair has no orders dated today or undelivered from earlier; the manager is on `/today`
**When**: the page loads
**Then**: Priya Nair's driver card reads "No stops today"
Traces: SC-35 (BOARD-003 AC-9)
Check: interact_page

**Scenario**: The "Delivered late" tag is whole at 390px wide and the page does not scroll sideways
**Given**: a delivered-late order `#1271` shown on `/today`; the viewport is 390px wide; the manager is signed in
**When**: the page loads
**Then**: the tag reading "Delivered late" is fully inside its container (its scroll width equals its client width and it is not clipped); the document's scroll width equals its client width (no horizontal page scroll)
Traces: SC-36 (BOARD-003 AC-10)
Check: measure_styles (selector: the "Delivered late" tag on `/today`, and the document)

**Scenario**: Submitting "1109" in search opens Orders with that search
**Given**: the manager is on `/today`
**When**: the manager types "1109" in the field "Search orders" and submits it
**Then**: the address changes to `/orders` with the search text "1109" (the query carries `1109`) and the field shows "1109"
Traces: SC-37 (BOARD-003 AC-11)
Check: interact_page

**Scenario**: A driver opening Today sees the access notice and no board data
**Given**: driver Priya Nair is signed in
**When**: Priya opens `/today`
**Then**: the page shows the access notice for managers; no chip, no "Late now" queue, no driver card and no figure is shown
Traces: SC-38 (BOARD-003 AC-12, BOARD-005 AC-8)
Check: interact_page

**Scenario**: A driver opening Settings sees the access notice and no rule fields
**Given**: driver Priya Nair is signed in
**When**: Priya opens `/settings`
**Then**: the page shows the access notice for managers; the fields "Minutes of grace after the deliver-by time" and "Cut-off for an order with no time" are not shown
Traces: SC-38 (BOARD-005 AC-8)
Check: interact_page

**Scenario**: The "Give to…" selector lists every driver with their open count
**Given**: the manager is on `/today`; waiting order `#1211` is in "Waiting for a driver"; seven driver accounts exist; Priya Nair has two open stops
**When**: the manager opens the "Give to…" selector of `#1211`
**Then**: the selector lists all seven drivers, each as "Name · N open"; Priya Nair appears as "Priya Nair · 2 open"
Traces: SC-39 (BOARD-004 AC-4)
Check: interact_page

**Scenario**: Choosing a driver for a waiting order assigns it and moves it to that driver's card
**Given**: the manager is on `/today`; waiting order `#1211` (dated 2026-12-31, no driver) is in "Waiting for a driver"
**When**: the manager opens "Give to…" for `#1211` and chooses "Priya Nair"
**Then**: the note "#1211 is now with Priya Nair" shows; `#1211` leaves "Waiting for a driver"; Priya Nair's card lists `#1211` with status "Assigned"; `GET /v1/orders/{id}` for `#1211` reads `status` `assigned` and `driverId` of Priya Nair
Traces: SC-39 (BOARD-004 AC-1)
Check: interact_page

**Scenario**: The assignment note clears itself after four seconds
**Given**: the note "#1211 is now with Priya Nair" is shown after the previous case
**When**: the manager does not touch the page for 4 seconds
**Then**: the note is no longer in the page; the note's container has the role `status`
Traces: SC-40 (BOARD-004 AC-2)
Check: interact_page

**Scenario**: A refused assignment keeps the order waiting and shows the refusal
**Given**: the manager is on `/today` with `#1215` in "Waiting for a driver"; after the page loaded, `#1215` is delivered by a driver (set_db_state), so the stored order is delivered and the page still shows it as waiting
**When**: the manager chooses "Priya Nair" in "Give to…" for `#1215`
**Then**: the refusal "A delivered order cannot be reassigned. Undo the delivery first." shows in the note place; `#1215` stays in "Waiting for a driver"; `PUT /v1/orders/{id}` for `#1215` answered `409` with `details[0].code` `DELIVERED_LOCKED`
Traces: SC-40 (BOARD-004 AC-3)
Check: interact_page

**Scenario**: A new order added from the board shows a note that clears itself
**Given**: the manager is on `/today`
**When**: the manager presses "New order", fills the dialog with customer "Harbour Cafe", address "3 Quay Street" and a valid code, and saves; the dialog closes
**Then**: the note "<code> added to the board" (the code of the new order) shows; after 4 seconds it is no longer in the page
Traces: SC-40 (BOARD-004 AC-5)
Check: interact_page

## Settings: the late rule (BOARD-005)

**Scenario**: Settings shows both panels with the stored values
**Given**: F-settings (grace 10, cut-off 18:00, orderIntake "Typed in by the manager"); the manager is signed in
**When**: the manager opens `/settings`
**Then**: the page title is "Settings"; the panel "When an order is late" shows the note "A stop turns yellow once this time has passed."; the field "Minutes of grace after the deliver-by time" holds 10; the field "Cut-off for an order with no time" holds 18:00; the panel "Orders" shows the field "Where orders come from" holding "Typed in by the manager"; the button "Save changes" shows
Traces: SC-41 (BOARD-005 AC-1)
Check: interact_page

**Scenario**: Saving grace 20 shows "Saved." and the value survives a reload
**Given**: the manager is on `/settings` with grace 10
**When**: the manager changes "Minutes of grace after the deliver-by time" to 20, presses "Save changes", and then reloads the page
**Then**: the text "Saved." appears after the save; after the reload the field "Minutes of grace after the deliver-by time" holds 20
Traces: SC-41 (BOARD-005 AC-2)
Check: interact_page

**Scenario**: An emptied required field shows "is needed" and nothing is saved
**Given**: the manager is on `/settings` with grace 10 stored
**When**: the manager empties "Minutes of grace after the deliver-by time" and presses "Save changes"; then the manager reloads the page
**Then**: the text "Minutes of grace after the deliver-by time is needed" shows beside the field; after the reload the field still holds 10 (nothing saved)
Traces: SC-42 (BOARD-005 AC-3)
Check: interact_page

**Scenario**: Grace 241 is refused with 422 naming graceMinutes
**Given**: the manager is signed in with a valid session
**When**: the manager sends `PUT /v1/settings/rules` with `{"graceMinutes": 241}`
**Then**: `422` with `error.code` `VALIDATION_FAILED` and `details` containing `{"field":"graceMinutes","code":"OUT_OF_RANGE"}`; the stored rule still reads graceMinutes 10
Traces: SC-43 (BOARD-005 AC-4)
Check: fetch_url

**Scenario**: A cut-off of "25:00" is refused with 422 naming dayCutoff
**Given**: the manager is signed in; stored `dayCutoff` 18:00
**When**: the manager sends `PUT /v1/settings/rules` with `{"dayCutoff": "25:00"}`
**Then**: `422` with `error.code` `VALIDATION_FAILED` and `details` containing `{"field":"dayCutoff","code":"INVALID_FORMAT"}`; the stored `dayCutoff` still reads 18:00
Traces: SC-43 (BOARD-005 AC-5)
Check: fetch_url

**Scenario**: Grace 5.5 is refused as not a whole number
**Given**: the manager is signed in
**When**: the manager sends `PUT /v1/settings/rules` with `{"graceMinutes": 5.5}`
**Then**: `422` with `details` containing `{"field":"graceMinutes","code":"NOT_A_WHOLE_NUMBER"}`; nothing is saved
Traces: contract (PUT /v1/settings/rules)
Check: fetch_url

**Scenario**: An order note of 81 characters is refused with 422 naming orderIntake
**Given**: the manager is signed in
**When**: the manager sends `PUT /v1/settings/rules` with `orderIntake` set to a string of 81 characters
**Then**: `422` with `details` containing `{"field":"orderIntake","code":"TOO_LONG"}`; nothing is saved
Traces: SC-43 (BOARD-005 AC-7)
Check: fetch_url

**Scenario**: Grace 0 and grace 240 are both accepted at their bounds
**Given**: the manager is signed in
**When**: the manager sends `PUT /v1/settings/rules` with `{"graceMinutes": 0}`, then with `{"graceMinutes": 240}`
**Then**: each answers `200` with the `Rules` body carrying the sent `graceMinutes`; the last stored value reads 240
Traces: SC-43 (BOARD-005 AC-4)
Check: fetch_url

**Scenario**: An unknown key in the rule write is refused, not ignored
**Given**: the manager is signed in
**When**: the manager sends `PUT /v1/settings/rules` with `{"graceMinutes": 15, "timeZone": "Asia/Tokyo"}`
**Then**: `422` with `details` containing `{"field":"timeZone","code":"UNKNOWN_FIELD"}`; the stored `graceMinutes` is unchanged
Traces: contract (PUT /v1/settings/rules)
Check: fetch_url

**Scenario**: A driver or a visitor cannot change the rule; the rule cannot be created or deleted
**Given**: a driver session (Priya Nair signed in) in one run; a request with no cookie in another
**When**: the driver sends `PUT /v1/settings/rules` with `{"graceMinutes": 30}`; the cookieless request sends the same; then the manager sends `POST /v1/settings` and `DELETE /v1/settings/rules`
**Then**: the driver's request answers `403` `PERMISSION_DENIED`; the cookieless request answers `401` `UNAUTHENTICATED`; `POST /v1/settings` and `DELETE /v1/settings/rules` answer `405` `METHOD_NOT_ALLOWED` with the header `Allow: GET, PUT`; the stored `graceMinutes` is still 10
Traces: SC-44 (BOARD-005 AC-6)
Check: fetch_url

**Scenario**: A visitor can read the rule's grace minutes
**Given**: no session cookie
**When**: a visitor requests `GET /v1/settings/rules`
**Then**: `200` with the `Rules` body: `id` `rules`, `graceMinutes` (10), `dayCutoff` (`18:00`), `orderIntake`, `updated_at`
Traces: contract (GET /v1/settings/rules)
Check: fetch_url

## Failure, state and page behaviour (from the SRS failure table and BOARD-001.1)

**Scenario**: When the today read fails, the board keeps its last figures and shows no zero
**Given**: the manager is on `/today` with two late orders and a delivered count of 2 on screen; the database then refuses connections (set_db_available off) while the backend keeps running
**When**: the page's next 60-second refresh (or the window-focus refresh) asks for `GET /v1/board/today` and receives an error
**Then**: the request answers `503` `UNAVAILABLE`; the chip still reads "Late — 2 past their time" and "Delivered — 2 so far today"; no figure shows 0 where the last data had a value; nothing new is drawn
Traces: SRS BOARD-003 failure table (not an SC; the design shows no error screen)
Check: interact_page (the arrangement is set_db_available; the database is restored afterwards)

**Scenario**: Loading the board sends no write and the browser decides no flag
**Given**: the manager is signed in; the orders of SC-18 exist; the browser's network requests are recorded
**When**: `/today` loads and stays open for 60 seconds
**Then**: the recorded requests contain only `GET` requests (`/v1/board/today`, `/v1/auth/session` and the page's own reads); no `PUT`, `POST` or `DELETE` to `/v1/orders` or `/v1/settings` is sent; no request body carries a `late` or `minutesPast` value
Traces: BOARD-001.1 and story scope (the browser never rewrites a record; not an SC)
Check: interact_page

**Scenario**: The bottom note is announced as a status
**Given**: the manager is on `/today` and "Give to…" has just assigned `#1211` so the note shows
**When**: the note "#1211 is now with Priya Nair" is inspected
**Then**: the note element carries `role="status"`
Traces: SRS non-functional accessibility row (not an SC)
Check: interact_page

## Not checked here

- **Browser clock two hours wrong (SC-11)** is listed as a case but its `Check` depends on the instrument moving the browser's clock; if it cannot, the case is UNVERIFIED with that reason.
- **Last write wins when a driver delivers an order the manager is assigning** (SRS failure table): it needs two writes at the same instant, which no instrument here can time. The refusal path (`DELIVERED_LOCKED`) is covered in SC-40.
- **The board's p95 under 500 ms with 10,000 orders** (SRS non-functional performance): no load instrument is available to the tester for this story.
- **Refresh on window focus** (BOARD-003.7): the instrument cannot change window focus; only the 60-second refresh is covered (SC-34).
- **Weekly report totals and the report's own `onTimeRate` beyond the figure in SC-26**: owned by the `reports` story.
- **The sign-in page's quoting of `graceMinutes`**: owned by the `auth` story.

## Ambiguities found in the requirements (reported, not resolved)

1. **BOARD-001.2 and SRS AC-7 say a delivered-late order "is not late"** (not counted late now), while the contract (§2.7, Order `late`) says a delivered order carries `late` `overdue` when it was delivered late. This file follows the contract for the `late` field (SC-7, SC-21) and the SRS for the counts (`figures.lateNow` never counts a delivered order). The owner or TL should confirm.
2. **The time zone for "now"** is defined by `site.timeZone`, else the site language's country, else `Asia/Ho_Chi_Minh`; the contract says `BUSINESS_TIMEZONE`, default `Asia/Ho_Chi_Minh`. SC-16 follows the SRS (no `site.timeZone`, `vi-VN`). The precedence between `BUSINESS_TIMEZONE` and the site language is not stated; this file does not decide it.
3. **The failure wording of the today read** is an open question in the SRS; SC-failure case checks only that no zero shows.

## Coverage

Story criteria covered (each SC-n has at least one case whose `Traces:` names it):

| Criterion | Cases |
|---|---|
| SC-1 … SC-17 (late rule) | late-rule cases above (SC-2 has an API case and a page case; SC-5 also covers SC-15; SC-16 is the zone case) |
| SC-18 … SC-28 (today view and permissions) | today-view cases above (SC-27 has an API case and a gauge page case) |
| SC-29 … SC-40 (Today screen, assigning) | Today-screen and assigning cases above (SC-30 has two; SC-33 has two; SC-40 has three) |
| SC-41 … SC-44 (Settings) | Settings cases above (SC-41 has two; SC-43 has four; SC-44 has one) |

Contract cases (services.md): GET `/v1/board/today` success shape and unknown parameter; GET `/v1/settings/rules` visitor read; PUT `/v1/settings/rules` not-whole-number and unknown key; `POST`/`DELETE` on settings `405`.

Permission cases: driver and visitor on the today view (SC-28), on the rule write (SC-44), and on `/today` and `/settings` pages (SC-38). Boundary cases: grace 0 and 240, the 10:10:59 / 10:11:00 pair, 17:59 / 18:01, and the 80-character intake limit. Failure cases: a refused assignment (SC-40), a 422 for every out-of-range value (SC-43), and the failed today read (SRS table).

Automated (fetch_url or interact_page): every case above. Manual: none.
