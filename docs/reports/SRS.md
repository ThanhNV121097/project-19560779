# SRS — Weekly report

Module: `reports`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers only the plan item "Weekly report: totals, charts and export": the manager's `/report` page and its CSV.

## 1. Purpose

At the end of the week the manager wants to know how the team did: how many orders, how many delivered, how many late, and who did what, and to take that away as a spreadsheet. The report answers the brief's "weekly totals in charts" and "export a weekly report". Without it the manager counts by hand.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Manager | Role `manager` | Open the report, switch this week and last week, search drivers, sort the table, export |
| Driver | Role `driver` | Nothing: the page shows the access notice and the API answers 403 |
| Visitor | Not signed in | Nothing: access notice; the API answers 401 |

## 3. Scope

**In scope** — "Weekly report: totals, charts and export": the weekly figures read, the screen at `/report`, and the weekly CSV.

**Out of scope**

- The late rule itself — `board` (BOARD-001); this module only uses it.
- Pay statements, per-driver pay, any figure "used for pay" — deliberately not built; the brief's open question about what the report shows is answered as: orders, delivered, late, on-time rate, per driver.
- Weeks other than this week and last week, custom date ranges, a monthly report — not in the design; not built.
- The Today board's own charts — `board`.
- A printed or PDF report, an emailed report — deliberately not built (email needs a service the owner has not chosen).

## 4. Functional requirements

### 4.1 Weekly report: totals, charts and export

**Requirement REP-001 — The weekly figures, counted by the database**

*As the* manager, *I want* accurate weekly numbers however many orders there are, *so that* I can trust them.

Behaviour:

1. A manager-only read takes `this` or `last` week (default `this`) and returns for that week (Monday to Sunday; this week stops at today, so an order dated after today is not counted):
   - totals: orders, delivered, late;
   - the on-time rate: of the delivered orders of the week, the percentage not delivered late, rounded to a whole number; none delivered gives no rate;
   - the per-day series: for each day of the week that has orders, how many were delivered and how many late;
   - the by-driver table: one row per driver account with total, delivered, late and on-time %, including drivers with nothing that week (zeros);
   - one more row for the orders with no driver (total, late, delivered 0).
2. "Late" is the same figure as on the Today board: open orders that are late now plus orders delivered late (BOARD-001). It is never recomputed differently here.
3. The key is the **order date**: an order belongs to the week and to the day of its `date` field, not of the day it was delivered. This is the same key the Today board uses for its line chart, bar chart and "On time this week" gauge (BOARD-002.7); only the Today board's "delivered today" figures use the delivery day. The per-day series counts, for each order date, that date's orders that are delivered and that date's orders that are late. Weeks, "today" and days are cut in the business time zone (BOARD-001.1).
4. The counts are made by the database over every order of the week. A week with 150 orders returns 150, not the first page of 100.
5. A week with no orders returns zeros, no rate, an empty series and a row of zeros for each driver. It is a normal answer, not an error.
6. 401 with no session, 403 for a driver; a week value other than `this` or `last` answers 422 naming `week`.

**Acceptance criteria** (today is Wednesday 30 Dec 2026)

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 10 orders dated 28–30 Dec, 8 delivered (2 of them late), 2 open and not late | The `this` week is read | orders 10, delivered 8, late 2; on-time rate 75 |
| AC-2 | An order dated 31 Dec (after today) | `this` is read | It is not counted |
| AC-3 | 150 orders in last week | `last` is read | orders 150 |
| AC-4 | An order dated Sunday 27 Dec | `this` and `last` are read | It is in `last` and not in `this` |
| AC-5 | A week with no orders | It is read | Totals 0, no rate, empty series, a row of zeros per driver, status 200 |
| AC-6 | 3 orders with no driver | Read | The no-driver row has total 3 |
| AC-7 | A driver session | Read | 403 |
| AC-8 | No session | Read | 401 |
| AC-9 | `week=next` | Read | 422 naming `week` |
| AC-10 | An open order that is late today | `this` is read | It is in the late total |
| AC-11 | Driver with 4 orders, 3 delivered (1 of those late), 1 open and not late | Read | Row: total 4, delivered 3, late 1, on-time 67 |
| AC-12 | An order dated Sunday 27 Dec and delivered on time on Monday 28 Dec | `last` and `this` are read | It is in `last` (delivered 1, on the Sunday point of the series) and not in `this`, though the Today board counted it "delivered today" on the Monday |
| AC-13 | The same orders | `this` is read, and the Today view is read | The on-time rate and the per-day delivered and late counts are identical on both |

**Requirement REP-002 — The report screen**

*As the* manager, *I want to* see the week in figures and charts, *so that* I can read it at a glance.

Behaviour:

1. `/report` (board shell) shows the heading "Weekly report" and under it the week's first and last day ("28 Dec 2026 to 3 Jan 2027"), and a switch of two buttons "This week" and "Last week"; the chosen one is marked pressed. The choice is kept in the address, so a shared link or Back returns to it.
2. Switching reloads every figure, the chart and the table together for the other week.
3. Three chips: "Orders — N in the week", "Delivered — N in the week", "Late — N in the week".
4. A line chart "Delivered and late, by day" with a legend (Delivered, Late), over the days of the week that have orders.
5. A gauge "On time" with the percentage and the line "On time"; with no rate it shows empty and "0%".
6. An export card "Take the week with you" — "One row a driver, as a spreadsheet file." — with the button "Export report" (see REP-004).
7. A section "By driver" with a search field "Search drivers" and a table with columns Driver (avatar and name, a link to that driver's orders), Orders, Delivered, Late, On time (a percentage, or "—" when nothing was delivered). Every column sorts ascending or descending when its heading is pressed; it starts sorted by Delivered, highest first. On a phone the Orders and On time columns move to the row's secondary view. The row for orders with no driver, labelled "No driver", is shown last when the week has such orders.
8. Typing in the search filters the rows by name; when none matches the table reads "No driver matches that name." Searching does not change the chips, the chart, the gauge or the file.
9. A driver or a visitor opening `/report` sees the access notice and no figures.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A manager | Opens `/report` | The heading, the date range, the switch with "This week" pressed, three chips, chart, gauge, export card and table show |
| AC-2 | This week has 10 orders, last week 6 | "Last week" is pressed | The chips read 6 and the date range, chart and table change with them, and the address holds `week=last` |
| AC-3 | The address with `week=last` | It is opened fresh | "Last week" is pressed and last week's figures show |
| AC-4 | A week with 5 delivered, 1 late delivered | Read | Delivered chip 5, Late chip 1 |
| AC-5 | No orders in the week | The page loads | Chips read 0, the gauge 0%, every driver row shows zeros and "—", and no error is shown |
| AC-6 | The table | The "Late" heading is pressed twice | Rows sort by late ascending, then descending |
| AC-7 | The table | "zzz" is typed in the search | "No driver matches that name." shows; the chips are unchanged |
| AC-8 | The table | "pri" is typed | Only drivers whose name contains "pri" show |
| AC-9 | A driver name | It is pressed | `/orders` opens filtered to that driver |
| AC-10 | A 390px phone | The table is read | Driver, Delivered and Late are visible; Orders and On time are in the secondary view |
| AC-11 | A driver | Opens `/report` | The access notice for managers shows |
| AC-12 | 150 orders this week | The page loads | The Orders chip reads 150 |
| AC-13 | Orders with no driver in the week | The page loads | A last row "No driver" shows their count |

**Requirement REP-003 — Export the weekly report as CSV**

*As the* manager, *I want to* download the week as a spreadsheet, *so that* I can keep or share it.

Behaviour:

1. "Export report" downloads `weekly-report-<Monday's date>.csv` (e.g. `weekly-report-2026-12-28.csv`) for the week on screen and shows under the button "weekly-report-2026-12-28.csv downloaded".
2. The file has the heading row Driver, Orders, Delivered, Late, On time, then one row for every driver (those with nothing that week included), then a row "No driver" when the week has orders without a driver, then a last row "All drivers" with the week's totals.
3. The file always holds every driver whatever is typed in the search box or how the table is sorted.
4. The numbers are those of the screen: the "All drivers" row equals the three chips and the gauge, and each driver row equals that row of the table. "On time" is a whole-number percentage without the sign, empty when nothing was delivered.
5. The file opens correctly in a spreadsheet: UTF-8 with a byte-order mark; values with commas, quotes or line breaks quoted; a value starting with `=`, `+`, `-` or `@` neutralised.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | This week, 7 drivers | "Export report" | `weekly-report-<Monday>.csv` downloads and the line "<file> downloaded" shows |
| AC-2 | The same | The file is read | The heading row, 7 driver rows and the "All drivers" row; no "No driver" row when every order has a driver |
| AC-3 | Orders without a driver | The file is read | A "No driver" row precedes "All drivers" |
| AC-4 | "pri" typed in the search | Export | The file still has all 7 driver rows |
| AC-5 | The table sorted by Late | Export | All drivers present |
| AC-6 | The screen shows Orders 10, Delivered 8, Late 2, On time 75 | The file is read | The "All drivers" row is 10, 8, 2, 75 |
| AC-7 | "Last week" is chosen | Export | The file is named for last week's Monday and holds last week's numbers |
| AC-8 | A driver whose name is `=cmd` | The file is opened | The cell is not executed |
| AC-9 | A driver with no delivery | The file is read | Their On time cell is empty |
| AC-10 | A driver session | The weekly read is called | 403, no file data |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Driver / visitor | Access notice on the page; 403 / 401 on the read |
| Invalid input | `week` not `this` or `last` | 422 naming `week` |
| Empty | Week without orders | Zeros and no rate; not an error; the table still lists every driver |
| Boundary | Sunday night and Monday morning | An order belongs to the week of its date field, Monday to Sunday |
| Boundary | More than 100 orders in the week | Counted in full |
| Upstream failure | The read fails | The figures already on screen stay and no wrong zeros are drawn; the design draws no error state, so wording is an open question |

**Data touched** — reads `orders` (date, driverId, status, late flag), `accounts` (driver names), `settings` (late rule, through BOARD-001). Writes nothing; the CSV is built from the same figures the screen reads.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Weekly report (`/report`) | Report page: switch, chips, chart, gauge, export card, "By driver" table | REP-001, REP-002, REP-003 | default (this week); last week; table no-match ("No driver matches that name."); export confirmation line |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The weekly read answers within 500 ms at p95 with 10,000 orders in the database |
| Correctness | Counts are aggregated by the database; the late figure equals the Today board's for the same orders |
| Responsive | `/report` works from 390px wide with no horizontal page scroll |
| Accessibility | The week switch exposes pressed state; table headings are real column headings with sort state; focus visible |
| Localisation | Dates shown as "28 Dec 2026"; file names use ISO dates `YYYY-MM-DD` |

## 7. Dependencies and assumptions

- **Depends on:** `board` (late rule, BOARD-001), `orders` (delivered stamp), `data` (storage), `auth` (manager role).
- **Assumption (accepted for the owner):** the week starts on Monday; "late" in the report counts open orders that are late now as well as those delivered late; the report holds orders, delivered, late and on-time rate per driver and nothing used for pay; this week stops at today.

| Open question | Proposed default | Who decides |
|---|---|---|
| What must the weekly report show (per-driver totals, late counts, anything used for pay)? | Orders, delivered, late and on-time % per driver, plus a "No driver" row and a total; nothing for pay | Stakeholder |
| What does the page show when the read fails? | The last figures stay on screen | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Weekly report: totals, charts and export | REP-001, REP-002, REP-003 | `test-cases/weekly-report-totals-charts-and-export.md` |
