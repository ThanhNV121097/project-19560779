# Test cases — Weekly report: totals, charts and export

Module: `reports` · Function: Weekly report: totals, charts and export
Requirements: REP-001, REP-002, REP-003 (`docs/reports/SRS.md`)
Story: `docs/reports/stories/weekly-report-totals-charts-and-export.md` (SC-1 to SC-36)

**Risk level: high.** The figures drive the manager's weekly review, the CSV is a second copy of them, and the read is manager-only. Every story criterion has at least one case; failure, default-week and permission paths have their own cases.

## Setup conventions

- **Clock.** Unless a case says otherwise: Given the business's clock reads 2026-12-30T10:00:00+07:00 (Wednesday). This week is Mon 28 Dec 2026 to Sun 3 Jan 2027, stopping at today. Last week is Mon 21 Dec 2026 to Sun 27 Dec 2026.
- **Records.** The tester creates drivers, orders and the late setting with `set_db_state` (or the POST routes). Names used in cases are created by the tester with exactly the names given; no seeded name is assumed.
- **Late.** An open order is late at the set clock when the BOARD-001 rule says so. A delivered order is late when it was delivered after its delivery-by time (`delivered_late`, stored at delivery). Cases name the late state, not the rule.
- **Sessions.** Manager = a signed-in manager account. Driver = a signed-in driver account. Visitor = no session.
- **Restore.** Any case that calls `set_db_available` with `false` puts it back to `true` before it ends.

## Backend — `GET /v1/reports/weekly?week=this|last`

**Scenario**: Weekly totals and on-time rate for this week
**Given**: The clock reads 2026-12-30T10:00:00+07:00. Ten orders dated 28, 29 and 30 Dec 2026: eight delivered, two of the delivered ones late; two open orders that are not late. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. Totals: orders 10, delivered 8, late 2. On-time rate 75.
Traces: SC-1 (REP-001 AC-1)
Check: fetch_url

**Scenario**: An order dated after today is not counted in this week
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One order dated 31 Dec 2026, no other orders. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. Orders 0, delivered 0, late 0. The per-day series is empty; the 31 Dec order appears nowhere in the answer.
Traces: SC-2 (REP-001 AC-2)
Check: fetch_url

**Scenario**: A week of 150 orders is counted in full
**Given**: 150 orders dated between 21 and 27 Dec 2026. A manager session.
**When**: `GET /v1/reports/weekly?week=last`
**Then**: 200. Totals orders 150 (not 100).
Traces: SC-3 (REP-001 AC-3)
Check: fetch_url

**Scenario**: An order dated Sunday 27 Dec belongs to last week, not this week
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One order dated Sunday 27 Dec 2026, delivered on time that day. A manager session.
**When**: `GET /v1/reports/weekly?week=last`, then `GET /v1/reports/weekly?week=this`
**Then**: The `last` answer has orders 1 and delivered 1. The `this` answer has orders 0 and delivered 0.
Traces: SC-4 (REP-001 AC-4)
Check: fetch_url

**Scenario**: A week with no orders returns zeros, no rate and an empty series
**Given**: No orders exist. Two driver accounts exist with the names "Priya Nair" and "Minh Tran". A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. Orders 0, delivered 0, late 0. The on-time rate is absent or null, not 0. The per-day series is an empty array. The by-driver rows contain one row per driver account, each with total 0, delivered 0, late 0 and no rate. Any no-driver row has total 0. No error envelope.
Traces: SC-5 (REP-001 AC-5)
Check: fetch_url

**Scenario**: Orders with no driver appear in the no-driver row
**Given**: The clock reads 2026-12-30T10:00:00+07:00. Three orders dated 29 Dec 2026 with no driver assigned, none delivered, none late. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. The no-driver row has total 3 and delivered 0.
Traces: SC-6 (REP-001 AC-6)
Check: fetch_url

**Scenario**: A driver session is refused the weekly read
**Given**: Orders exist for this week. A driver session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 403. The body is the error envelope only; it holds no totals, rows or series.
Traces: SC-7 (REP-001 AC-7)
Check: fetch_url

**Scenario**: No session is refused the weekly read
**Given**: Orders exist for this week. No session cookie or token is sent.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 401. The body holds no totals, rows or series.
Traces: SC-8 (REP-001 AC-8)
Check: fetch_url

**Scenario**: A week value other than this or last is rejected and names the field
**Given**: A manager session.
**When**: `GET /v1/reports/weekly?week=next`
**Then**: 422 with the contract's malformed-request code. The error names the field `week`. No totals are returned.
Traces: SC-9 (REP-001 AC-9); contract (malformed request rule)
Check: fetch_url

**Scenario**: An open order that is late now is in the late total
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One open order dated 30 Dec 2026 with driver "Priya Nair", not delivered, which the BOARD-001 rule marks late at that clock. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. Orders 1, delivered 0, late 1. Priya Nair's row shows late 1.
Traces: SC-10 (REP-001 AC-10)
Check: fetch_url

**Scenario**: A driver row shows total, delivered, late and on-time percentage
**Given**: The clock reads 2026-12-30T10:00:00+07:00. Driver "Priya Nair" has four orders dated 28 to 30 Dec 2026: three delivered, one of those late; one open and not late. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 200. The row for Priya Nair reads total 4, delivered 3, late 1, on-time 67.
Traces: SC-11 (REP-001 AC-11)
Check: fetch_url

**Scenario**: An order dated Sunday 27 Dec and delivered on Monday 28 Dec counts by its order date
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One order with date 27 Dec 2026, driver "Minh Tran", delivered on Monday 28 Dec 2026 on time. A manager session.
**When**: `GET /v1/reports/weekly?week=last`, then `GET /v1/reports/weekly?week=this`
**Then**: The `last` answer has delivered 1 at the Sunday point of the per-day series, and Minh Tran's row has delivered 1. The `this` answer has orders 0 and delivered 0.
Traces: SC-12 (REP-001 AC-12)
Check: fetch_url

**Scenario**: The weekly read and the Today view agree on the same orders
**Given**: The ten orders of the first backend case (28 to 30 Dec 2026; eight delivered, two of them late; two open and not late). The clock reads 2026-12-30T10:00:00+07:00. A manager session.
**When**: `GET /v1/reports/weekly?week=this`, then `GET /v1/board/today`
**Then**: The on-time rate is 75 in both answers. The per-day delivered and late counts for each order date are identical in both answers, as are the "On time this week" figure and the line and bar chart values of the Today view.
Traces: SC-13 (REP-001 AC-13)
Check: fetch_url

**Scenario**: The weekly read with no week parameter is this week
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One order dated 29 Dec 2026 and one dated 20 Dec 2026. A manager session.
**When**: `GET /v1/reports/weekly` with no `week` parameter, then `GET /v1/reports/weekly?week=this`
**Then**: Both answers are 200 and identical: orders 1. The 20 Dec order is absent.
Traces: REP-001 behaviour 1 (default `this`)
Check: fetch_url

**Scenario**: The database refuses connections and the read is refused with 503
**Given**: `set_db_available` is set to `false` so the database refuses connections while the backend keeps running. A manager session.
**When**: `GET /v1/reports/weekly?week=this`
**Then**: 503 with the contract's UNAVAILABLE code. The body holds no totals and no zero figures. After `set_db_available` is set back to `true`, the same request returns 200.
Traces: REP-001 Upstream failure row; contract (503 is a refused dependency)
Check: fetch_url

**Scenario**: The weekly read answers within 500 ms with 10,000 orders
**Given**: 10,000 orders are in the database, spread over the last two weeks, with drivers assigned. A manager session.
**When**: `GET /v1/reports/weekly?week=this` is called three times in sequence; the tester times each call.
**Then**: Each answer is 200 and arrives within 500 ms. Three samples approximate the p95 target only; a load run is needed for a true p95 (see Not checked here).
Traces: SC-36 (REP-001 non-functional)
Check: fetch_url

## Screen — `/report`

**Scenario**: A manager sees every part of the report page
**Given**: A manager is signed in. This week has the ten orders of the first backend case (28 to 30 Dec 2026; eight delivered, two late; two open and not late) with at least two drivers.
**When**: The manager opens `/report`.
**Then**: The page shows the heading "Weekly report", the range "28 Dec 2026 to 3 Jan 2027", a switch whose "This week" button is pressed, the three chips, the line chart "Delivered and late, by day" with its legend (Delivered, Late), the gauge "On time", the export card "Take the week with you" with the button "Export report", and the section "By driver" with the search field "Search drivers" and the columns Driver, Orders, Delivered, Late and On time.
Traces: SC-14 (REP-002 AC-1)
Check: interact_page

**Scenario**: Pressing Last week moves every figure to last week and puts the choice in the address
**Given**: This week has 10 orders. Last week (21 to 27 Dec 2026) has 6 orders. A manager is on `/report`, with "This week" pressed.
**When**: The manager presses "Last week".
**Then**: The address holds `week=last`. "Last week" is pressed and "This week" is not. The chips read "Orders — 6 in the week". The range reads "21 Dec 2026 to 27 Dec 2026". The chart and the table show last week's figures.
Traces: SC-15 (REP-002 AC-2)
Check: interact_page

**Scenario**: An address with week=last opens last week, and Back returns to the previous choice
**Given**: This week has 10 orders and last week has 6. A manager.
**When**: The manager opens `/report?week=last` fresh and sees "Last week" pressed with "Orders — 6 in the week". The manager presses "This week", then presses the browser Back.
**Then**: After the fresh open, the figures are last week's. After "This week" is pressed the address holds `week=this` (or no week value) and the chips read "Orders — 10 in the week". After Back the address holds `week=last`, "Last week" is pressed and the chips read 6 again.
Traces: SC-16 (REP-002 AC-3)
Check: interact_page

**Scenario**: The Delivered and Late chips show the week's counts
**Given**: This week has five delivered orders, one of which was delivered late. A manager.
**When**: The manager opens `/report`.
**Then**: The chip reads "Delivered — 5 in the week" and the chip reads "Late — 1 in the week".
Traces: SC-17 (REP-002 AC-4)
Check: render_url

**Scenario**: An open order that is late now is shown in the Late chip
**Given**: The clock reads 2026-12-30T10:00:00+07:00. One open order dated 30 Dec 2026 with driver "Priya Nair", not delivered, which the BOARD-001 rule marks late at that clock. A manager.
**When**: The manager opens `/report`.
**Then**: The chip reads "Late — 1 in the week" and Priya Nair's row shows 1 in the Late column.
Traces: SC-10 (REP-001 AC-10; REP-002 behaviour 3)
Check: render_url

**Scenario**: An empty week shows zeros, a 0% gauge and dashes, with no error
**Given**: No orders exist in this week. A manager.
**When**: The manager opens `/report`.
**Then**: The chips read "Orders — 0 in the week", "Delivered — 0 in the week" and "Late — 0 in the week". The gauge reads "0%". Every driver row shows zeros and "—" in its On time cell. The text "Could not load the report." does not appear.
Traces: SC-18 (REP-002 AC-5)
Check: render_url

**Scenario**: The Late heading sorts ascending, then descending, and the table starts sorted by Delivered
**Given**: This week has drivers "Priya Nair" (late 2), "Minh Tran" (late 0) and "Khoa Le" (late 1). A manager is on `/report`.
**When**: The manager reads the row order, then presses the "Late" heading once, then once more.
**Then**: Before any press the rows are sorted by Delivered, highest first. After the first press the rows are sorted by Late ascending (Minh Tran, Khoa Le, Priya Nair) and the Late heading exposes ascending sort state. After the second press the rows are sorted by Late descending and the heading exposes descending sort state.
Traces: SC-19 (REP-002 AC-6)
Check: interact_page

**Scenario**: A search with no match shows the no-match line and leaves the chips unchanged
**Given**: This week has figures and seven driver rows. A manager is on `/report` and the chip "Orders" value is recorded.
**When**: The manager types "zzz" in "Search drivers".
**Then**: The table reads "No driver matches that name." The three chips read the same values as before the typing.
Traces: SC-20 (REP-002 AC-7)
Check: interact_page

**Scenario**: A search filters the rows by name, ignoring letter case
**Given**: This week has driver rows "Priya Nair", "Minh Tran" and "Khoa Le". A manager is on `/report`.
**When**: The manager types "pri" in "Search drivers".
**Then**: Only the row "Priya Nair" is shown. "Minh Tran" and "Khoa Le" are not shown.
Traces: SC-21 (REP-002 AC-8)
Check: interact_page

**Scenario**: Pressing a driver's name opens that driver's orders
**Given**: This week has a driver row "Priya Nair". A manager is on `/report`.
**When**: The manager presses the name "Priya Nair" in the Driver column.
**Then**: The address path is `/orders` with the query `driver=<Priya Nair's id>`. The orders page shows the filter for Priya Nair.
Traces: SC-22 (REP-002 AC-9)
Check: interact_page

**Scenario**: At 390px the Orders and On time columns move to the secondary view
**Given**: The viewport is 390px wide. This week has driver rows. A manager is signed in.
**When**: The manager opens `/report`.
**Then**: The column headings Driver, Delivered and Late are visible. The column headings Orders and On time are not visible in the table. The page's scroll width equals the viewport width, so there is no horizontal page scroll.
Traces: SC-23 (REP-002 AC-10)
Check: measure_styles

**Scenario**: A driver opening the report sees the manager access notice and no figures
**Given**: A driver is signed in. This week has orders.
**When**: The driver opens `/report`.
**Then**: The access notice for managers is shown. No chip, chart, gauge, export button or table row is shown.
Traces: SC-24 (REP-002 AC-11; REP-002 behaviour 9)
Check: render_url

**Scenario**: A visitor opening the report sees the access notice and no figures
**Given**: No session.
**When**: The visitor opens `/report`.
**Then**: The access notice is shown. No chip, chart, gauge, export button or table row is shown.
Traces: SC-24 (REP-002 behaviour 9)
Check: render_url

**Scenario**: 150 orders this week show 150 on the Orders chip
**Given**: This week has 150 orders. A manager.
**When**: The manager opens `/report`.
**Then**: The chip reads "Orders — 150 in the week".
Traces: SC-25 (REP-002 AC-12)
Check: render_url

**Scenario**: Orders with no driver add a last row "No driver" with their count
**Given**: This week has three orders with no driver and orders for "Priya Nair" and "Minh Tran". A manager.
**When**: The manager opens `/report` and reads the table's last row.
**Then**: The last row is labelled "No driver" and its Orders value is 3.
Traces: SC-26 (REP-002 AC-13)
Check: interact_page

**Scenario**: A failed read keeps the figures already on screen and shows the inline line
**Given**: The manager has `/report` open with this week loaded (Orders 10). Then `set_db_available` is set to `false`.
**When**: The manager presses "Last week".
**Then**: The inline line "Could not load the report." appears. The chips still read "Orders — 10 in the week" and do not read 0. Then `set_db_available` is set back to `true`.
Traces: REP-001 Upstream failure row; story Assumptions (inline line)
Check: interact_page

## Export — CSV

**Scenario**: Export report downloads the named file and shows the confirmation line
**Given**: This week (Monday 28 Dec 2026) has seven drivers. A manager is on `/report`.
**When**: The manager presses "Export report".
**Then**: A download named `weekly-report-2026-12-28.csv` starts. The line "weekly-report-2026-12-28.csv downloaded" shows under the button.
Traces: SC-27 (REP-003 AC-1)
Check: interact_page

**Scenario**: The file has the heading row, one row per driver and a closing All drivers row
**Given**: This week has seven drivers, and every order has a driver. A manager is on `/report`.
**When**: The manager presses "Export report" and the downloaded file is read.
**Then**: The first line is `Driver,Orders,Delivered,Late,On time`. Seven driver rows follow, one per driver. The last row starts with `All drivers`. No row is labelled "No driver".
Traces: SC-28 (REP-003 AC-2)
Check: interact_page

**Scenario**: The No driver row comes before All drivers
**Given**: This week has seven drivers and two orders with no driver. A manager is on `/report`.
**When**: The manager presses "Export report" and the downloaded file is read.
**Then**: The rows are: the heading row, seven driver rows, a row starting `No driver`, and last a row starting `All drivers`.
Traces: SC-29 (REP-003 AC-3)
Check: interact_page

**Scenario**: Searching and sorting do not change what the file holds
**Given**: This week has seven drivers. A manager is on `/report`.
**When**: The manager types "pri" in "Search drivers" and presses the "Late" heading twice, so the table shows only Priya Nair, sorted by Late descending. The manager then presses "Export report" and reads the file.
**Then**: The downloaded file holds all seven driver rows and the All drivers row, whatever the search and sort were.
Traces: SC-30 (REP-003 AC-4, AC-5)
Check: interact_page

**Scenario**: The All drivers row equals the screen figures
**Given**: This week has orders 10, delivered 8, late 2, on-time 75 and at least two drivers (the ten-order set of the first screen case). A manager is on `/report`.
**When**: The manager reads the chips, the gauge and each driver row of the table, then presses "Export report" and reads the file.
**Then**: The All drivers row reads 10,8,2,75. Each driver row in the file equals that driver's row in the table on screen.
Traces: SC-31 (REP-003 AC-6)
Check: interact_page

**Scenario**: With Last week chosen the file is named for last week's Monday and holds last week's figures
**Given**: Last week (21 to 27 Dec 2026) has 6 orders. A manager is on `/report` and presses "Last week".
**When**: The manager presses "Export report" and reads the file.
**Then**: The download is named `weekly-report-2026-12-21.csv`. The line "weekly-report-2026-12-21.csv downloaded" shows. The All drivers row reads 6 orders, matching the Orders chip.
Traces: SC-32 (REP-003 AC-7)
Check: interact_page

**Scenario**: A driver named with a leading equals sign is written neutralised
**Given**: One driver named `=cmd` has an order this week. A manager is on `/report`.
**When**: The manager presses "Export report" and reads the file's row for that driver.
**Then**: The Driver cell's raw text begins with a single apostrophe followed by `=cmd`, so a spreadsheet shows it as text and does not run it as a formula.
Traces: SC-33 (REP-003 AC-8)
Check: interact_page

**Scenario**: Commas, quotes and line breaks are quoted and the file starts with a byte-order mark
**Given**: One driver named `Ann "AL" Lee, Jr` and one named `Nguyễn Thị Hoa` both have orders this week. A manager is on `/report`.
**When**: The manager presses "Export report" and reads the file's first bytes and the two driver rows.
**Then**: The first three bytes are EF BB BF (UTF-8 byte-order mark). The row for `Ann "AL" Lee, Jr` has its Driver cell in double quotes with the inner quotes doubled. The name `Nguyễn Thị Hoa` is written in UTF-8 and reads back unchanged.
Traces: SC-33 (REP-003 AC-8; REP-003 behaviour 5)
Check: interact_page

**Scenario**: A driver with no delivery has an empty On time cell in the file and a dash on screen
**Given**: Driver "Minh Tran" has two orders this week, none delivered. A manager is on `/report`.
**When**: The manager reads Minh Tran's row in the table, then presses "Export report" and reads that row in the file.
**Then**: The table shows "—" in the On time cell. The file row for Minh Tran is `Minh Tran,2,0,0,` with nothing after the last comma.
Traces: SC-34 (REP-003 AC-9)
Check: interact_page

**Scenario**: A driver calling the weekly read for last week is refused and gets no file data
**Given**: Orders exist for last week. A driver session.
**When**: `GET /v1/reports/weekly?week=last`
**Then**: 403. The body holds no totals, rows or series, so no export file can be built from it.
Traces: SC-35 (REP-003 AC-10)
Check: fetch_url

## Automated and interaction coverage

- `fetch_url`: every case in the Backend section and the driver-403 export case.
- `render_url`: the page's visible text cases (chips, empty week, 150-order chip, access notices).
- `interact_page`: every case where the manager presses, types, switches the week, sorts or downloads, and every file read.
- `measure_styles`: the 390px column visibility and the no-horizontal-scroll reading.
- `manual`: none. Every criterion is observable with an instrument this task lists.

## Not checked here

- **SC-36, the SQL-aggregate shape.** That counts are SQL aggregates and not a Go count over a page is a property of the code, not of any response. Only the timed read above is observed. Reviewer checks the query in the backend review.
- **SC-36, a true p95.** Three timed calls are a sample, not a p95. A load run against 10,000 orders is needed to confirm the percentile; no instrument in this task runs one.
- **Driver-side proof and delivered stamp.** Writing `delivered_late` at the moment of delivery is the `orders` story's case, not this one; the report reads it and the cases here set it through `set_db_state`.
- **The Today board's own figures** beyond the comparison in the Today-view backend case — `board` story.

## Ambiguities found in the requirements

1. **Failure wording.** The SRS says the design draws no error state, while the story assumes the inline line "Could not load the report." appears. The case above follows the story. Stakeholder to confirm the wording.
2. **Driver link target.** The SRS says `/orders` filtered to the driver; the story says `/orders?driver=<id>`. The case follows the story's address.
3. **No-driver row in the read with zero such orders.** The SRS says the read has one more row for orders with no driver, and the screen shows it only when such orders exist. The backend case therefore accepts a no-driver row with total 0 and does not require one.
4. **Search case sensitivity.** The SRS says "contains 'pri'" without saying whether letter case matters. The case assumes case-insensitive matching; stakeholder to confirm.
5. **Null versus absent rate.** The SRS says "no rate" for an empty week. The case accepts the rate as absent or null, but not 0.

## Coverage check against the story (SC-1 to SC-36)

Each criterion appears in at least one case's `Traces:` line:

- SC-1 to SC-13 — the Backend section, in the order of the story's list.
- SC-14 to SC-26 — the Screen section (page, last week, Back, chips, late chip, empty week, sort, no-match search, filter, driver link, 390px, driver notice, visitor notice, 150-order chip, no-driver row).
- SC-27 to SC-35 — export cases (download, heading row, No driver row, search and sort, screen equality, last week, `=` neutralising, quoting and BOM, empty On time cell, driver 403).
- SC-36 — the timed backend case.
- Extra cases with no criterion of their own: the default-week read (REP-001 behaviour 1), the 503 read with the database refused (REP-001 upstream failure), and the failed read on screen (REP-001 upstream failure; story assumption).

Total cases: 42 (16 backend, 16 screen, 10 export including the driver 403 read).
