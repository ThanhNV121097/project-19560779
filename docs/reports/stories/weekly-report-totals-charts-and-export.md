# Story — Weekly report: totals, charts and export

Module: `reports` · Requirements: REP-001, REP-002, REP-003 (`docs/reports/SRS.md`)

## User story

As the **manager**, I want to open a weekly report with totals, a chart, an on-time gauge and a per-driver table, and download it as a CSV, so that I can see how the team did and keep or share it without counting by hand.

## In scope

- Manager-only read `GET /v1/reports/weekly?week=this|last` (default `this`): totals, on-time rate, per-day series, per-driver rows, "No driver" row; counted by the database by order `date`, Monday to Sunday, this week stopping at today, in the business time zone.
- `/report` screen (`Report.tsx`): heading and date range, This/Last week switch kept in the address (`week=last`), three chips, line chart, gauge, export card, "By driver" table with search and sortable columns, access notice for non-managers.
- "Export report" CSV `weekly-report-<Monday>.csv` built from the same figures; confirmation line under the button.
- Late figure = the Today board's rule (BOARD-001), reused and never recomputed.
- Replaces the mock in `src/lib/board.ts` weekly figures with the server answer through `src/lib/reports.ts`.

## Out of scope

- The late rule itself and the Today board's charts (`board`).
- Pay statements or any figure used for pay; weeks other than this and last; custom ranges; monthly report.
- PDF, printed or emailed reports (email needs a service the owner has not chosen).
- Proof of delivery, photos, signatures; customer tracking.
- A designed error state for a failed read (assumption below).

## UI scope

One screen, `/report`, in the board shell (lilac scope). States: default (this week), last week, table no-match, export confirmation line, empty week (zeros, "0%", "—"), access notice (driver or visitor). 390px phone: no horizontal page scroll; Orders and On time columns move to the secondary view. Uses existing components: BoardShell, NoticeChip, LineChart, Gauge, DataTable, Avatar, AccessNotice. Tokens only.

## Acceptance criteria

Backend read
- SC-1 [REP-001 AC-1]: With 10 orders dated 28–30 Dec, 8 delivered (2 late) and 2 open not late, `this` returns orders 10, delivered 8, late 2, on-time rate 75.
- SC-2 [REP-001 AC-2]: An order dated after today is not counted in `this`.
- SC-3 [REP-001 AC-3]: 150 orders in last week return orders 150 for `last`.
- SC-4 [REP-001 AC-4]: An order dated Sunday 27 Dec is in `last` and not in `this`.
- SC-5 [REP-001 AC-5]: A week with no orders returns 200 with zeros, no rate, an empty series and a zero row for every driver.
- SC-6 [REP-001 AC-6]: 3 orders with no driver give a "No driver" row with total 3 and delivered 0.
- SC-7 [REP-001 AC-7]: A driver session gets 403 and no data.
- SC-8 [REP-001 AC-8]: No session gets 401.
- SC-9 [REP-001 AC-9]: `week=next` gets 422 naming `week`.
- SC-10 [REP-001 AC-10]: An open order that is late now is in the late total.
- SC-11 [REP-001 AC-11]: A driver with 4 orders, 3 delivered (1 late), 1 open not late shows total 4, delivered 3, late 1, on-time 67.
- SC-12 [REP-001 AC-12]: An order dated Sunday 27 Dec and delivered on time Monday 28 Dec counts in `last` (delivered 1, Sunday point) and not in `this`.
- SC-13 [REP-001 AC-13]: On-time rate and per-day delivered/late counts for `this` equal those on the Today view for the same orders.

Screen
- SC-14 [REP-002 AC-1]: A manager at `/report` sees the heading "Weekly report", the date range, the switch with "This week" pressed, three chips, line chart, gauge, export card and table.
- SC-15 [REP-002 AC-2]: Pressing "Last week" changes chips, date range, chart and table together and puts `week=last` in the address.
- SC-16 [REP-002 AC-3]: Opening an address with `week=last` shows "Last week" pressed and last week's figures; Back returns to the previous choice.
- SC-17 [REP-002 AC-4]: A week with 5 delivered and 1 late delivered shows Delivered chip 5 and Late chip 1.
- SC-18 [REP-002 AC-5]: An empty week shows chips 0, gauge "0%", zero rows with "—" and no error.
- SC-19 [REP-002 AC-6]: Pressing the "Late" heading twice sorts ascending then descending; the table starts sorted by Delivered, highest first; headings expose sort state.
- SC-20 [REP-002 AC-7]: Typing "zzz" shows "No driver matches that name." and leaves chips unchanged.
- SC-21 [REP-002 AC-8]: Typing "pri" shows only drivers whose name contains "pri".
- SC-22 [REP-002 AC-9]: Pressing a driver name opens `/orders` filtered to that driver.
- SC-23 [REP-002 AC-10]: At 390px, Driver, Delivered and Late show; Orders and On time are in the secondary view.
- SC-24 [REP-002 AC-11]: A driver or visitor opening `/report` sees the access notice and no figures.
- SC-25 [REP-002 AC-12]: With 150 orders this week the Orders chip reads 150.
- SC-26 [REP-002 AC-13]: Orders with no driver add a last row "No driver" with their count.

Export
- SC-27 [REP-003 AC-1]: "Export report" downloads `weekly-report-<Monday>.csv` and "<file> downloaded" shows under the button.
- SC-28 [REP-003 AC-2]: The file has heading Driver, Orders, Delivered, Late, On time, one row per driver (7 for 7 drivers), and "All drivers" last; no "No driver" row when every order has a driver.
- SC-29 [REP-003 AC-3]: With driverless orders a "No driver" row precedes "All drivers".
- SC-30 [REP-003 AC-4, AC-5]: The file keeps every driver row whatever is typed in search or how the table is sorted.
- SC-31 [REP-003 AC-6]: With screen figures 10, 8, 2, 75 the "All drivers" row reads 10, 8, 2, 75, and each driver row equals the table row.
- SC-32 [REP-003 AC-7]: With "Last week" chosen the file is named for last week's Monday and holds last week's numbers.
- SC-33 [REP-003 AC-8]: A driver named `=cmd` is written with a leading `'` so it is not executed; values with commas, quotes or line breaks are quoted; the file is UTF-8 with BOM.
- SC-34 [REP-003 AC-9]: A driver with no delivery has an empty On time cell.
- SC-35 [REP-003 AC-10]: A driver calling the weekly read gets 403 and no file data.

Non-functional
- SC-36 [REP-001 NFR]: The read answers within 500 ms p95 with 10,000 orders; counts are SQL aggregates, not a Go count over a page.

## Dependencies

- Depends on stories: "Site data from the database" (orders, accounts tables), "Account sign-up, sign-in and manager/driver roles" (manager role, 401/403), "Manager orders: add, edit and assign to drivers" (orders and delivered stamp), "Today board with late orders flag and late rule" (late rule, BOARD-001).
- No external account or key.

## Assumptions

- Week starts Monday; this week ends at today; keyed on order `date`.
- Report holds orders, delivered, late, on-time % per driver, a "No driver" row and a total; nothing for pay.
- If the read fails, figures already on screen stay and no zeros are drawn; a plain inline "Could not load the report." line appears (the design draws none).
- Driver name link goes to `/orders?driver=<id>`.
