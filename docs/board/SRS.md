# SRS — Today board and late rule

Module: `board`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers only the plan item "Today board with late orders flag and late rule": `/today` and `/settings`, and the one late rule every other module uses.

## 1. Purpose

The manager's home after sign-in: today's orders, which driver has which, what is late, and a few charts, on one screen. The manager also states, once, what "late" means for this business. If the board or the rule is wrong, the manager learns of a late delivery from the customer instead of from the board.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Manager | Role `manager` | Read the board, assign a waiting order, add an order, search orders, read and change the late rule |
| Driver | Role `driver` | Nothing here: `/today` and `/settings` show the access notice; the API answers 403 |
| Visitor | Not signed in | Read the late rule (`graceMinutes` only is quoted on the sign-in page); everything else 401 |

## 3. Scope

**In scope** — "Today board with late orders flag and late rule": the late rule and its computation, the today view and its figures, the board screen, assigning a waiting order from the board, and the Settings page.

**Out of scope**

- Order forms, the orders table and the assign rule itself — `orders` (ORD-003, ORD-005); the board calls that rule.
- Weekly totals and export — `reports`.
- Notifying a driver or the customer when an order turns late (SMS, push, email) — deliberately not built: it needs a messaging service the owner has not chosen, and the brief asks only for a flag.
- Live driver location, route planning — deliberately not built.
- The first-start demo sample clock — removed; the board uses the real time.

## 4. Functional requirements

### 4.1 Today board with late orders flag and late rule

**Requirement BOARD-001 — The late rule, decided by the server**

*As the* manager, *I want* one rule for what is late, applied the same everywhere, *so that* the board, the table, the driver's phone and the report agree.

Behaviour:

1. The rule comes from the one settings record: `graceMinutes` (whole minutes) and `dayCutoff` (a time, `HH:MM`). "Now" is the server's clock in the business's time zone: `site.timeZone` in the site's `content.json` when it is set, otherwise the time zone of the country of the site language (`vi-VN` gives Vietnam), otherwise `Asia/Ho_Chi_Minh`. It is not a field of the Settings page. Every day boundary (today, the week, the delivery day) is cut in this zone. The server reads the time through one injectable clock, so a test can pin "now". The browser's clock decides nothing and no browser rewrites a record to set the flag. Times are compared at **minute precision**: "now" and a delivery time are cut to whole minutes first (10:10:59 counts as 10:10), so an order due 10:00 with 10 grace minutes turns late when the clock reads 10:11:00.
2. Two terms are used everywhere. An order's **limit** is its `dueBy` plus `graceMinutes` (for an order with no deliver-by time, the `dayCutoff` with no grace added). Its **minutes past** is now minus its `dueBy` (minus `dayCutoff` for an order with no time), with the grace not subtracted. An order with a deliver-by time (`dueBy`) is **late** when it is not delivered and now is later than its limit on its delivery date. At exactly the limit minute it is not yet late.
3. An order with no deliver-by time is late when it is not delivered and now is later than its limit, the `dayCutoff`, on its delivery date.
4. Any order not delivered whose delivery date is before today is late.
5. An order whose delivery date is after today is never late.
6. A delivered order is never counted as late now. It is recorded as **delivered late** when its delivery time was later than its limit (rules 2 and 3) on its delivery date (or its delivery date was before the day it was delivered), and keeps that record; changing the rule later does not rewrite old deliveries.
7. Every order the server returns (the orders list, one order, the today view, the driver's list) carries the flag: open orders `overdue` or `ok`; delivered orders `overdue` only if delivered late. The Orders table shows it (ORD-001).
8. For an open late order dated today, the server also gives its minutes past (rule 2: counted from the deliver-by time, or from the cut-off when it has none), shown as "+N min" on the tag; an open late order dated earlier than today gets no figure. So an order due 10:00 with grace 10 is late at 10:11 with "+11 min", and an order with no time at 18:05 with cut-off 18:00 shows "+5 min".
9. Changing the grace minutes or the cut-off changes which orders are shown late on the next read, with no delay and no job to run.

**Acceptance criteria** (grace 10, cut-off 18:00, today 31 Dec)

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Open order due 10:00, now 10:10 | Read | Not late |
| AC-2 | The same, now 10:11 | Read | Late, "+11 min" |
| AC-3 | Open order with no time, now 17:59 | Read | Not late |
| AC-4 | The same, now 18:01 | Read | Late |
| AC-5 | Open order dated yesterday, now 08:00 | Read | Late |
| AC-6 | Open order dated tomorrow, any time | Read | Not late |
| AC-7 | Order due 10:00, delivered at 10:30 | Read at 11:00 | Not late; recorded delivered late |
| AC-8 | Order due 10:00, delivered at 10:05 | Read afterwards | Not late, not delivered late |
| AC-9 | An open order due 10:00, now 10:15 | Grace is raised from 10 to 20 | It is no longer late on the next read |
| AC-10 | A late delivered order | Grace is raised afterwards | It stays "delivered late" |
| AC-11 | A browser whose clock is two hours wrong | The board is read | The flags are those of the server's clock |
| AC-12 | Open order due 10:00, grace 10, server clock pinned at 10:10:59 | Read | Not late (compared as 10:10) |
| AC-13 | The same, clock pinned at 10:11:00 | Read | Late, "+11 min" |
| AC-14 | Open order with no time, cut-off 18:00, now 18:05, dated today | Read | Late, "+5 min" |
| AC-15 | Open order dated yesterday | Read | Late, with no "+N min" figure |
| AC-16 | No `site.timeZone` set and the site language `vi-VN` | The day boundary is computed | It is cut in `Asia/Ho_Chi_Minh`; an order delivered at 17:30 UTC on 30 Dec (00:30 on 31 Dec local) has the delivery day 31 Dec |

**Requirement BOARD-002 — The today view: orders, figures, charts**

*As the* manager, *I want* one read that gives the whole board, *so that* every figure on the screen agrees.

Behaviour:

1. A manager-only read returns the day's orders, each with the order's fields, the driver's name, status and late flag. They are, explicitly: the **open** orders dated today or earlier, and the **delivered** orders that are dated today or were delivered today (the delivery day, item 7). So an order dated yesterday that a driver delivers this morning stays in the list as delivered; an order dated yesterday and delivered yesterday is not in it.
2. It returns the figures the board shows, over exactly those orders: total, delivered (the delivered orders of item 1, which is what "Delivered — N so far today" counts, so it rises when an earlier-dated stop is delivered today), open, assigned (open with a driver), no driver (open without), late now (open and late).
3. It returns per-driver counts for every driver account, drivers with no stops included: open, delivered, and the driver's stops, open ones first in order of their limit, then delivered ones.
4. It returns the series for the line chart "last working days": for each of the last nine days up to today that had orders, counted by order date (item 7): how many of that date's orders are delivered and how many are late (open late plus delivered late); and for the bar chart "this week": the same for the days from Monday of the current week to today that had orders, at most seven. Orders dated after today are not counted in either chart.
5. It returns the on-time rate of this week: of the delivered orders dated from Monday of this week to today (order date, item 7), the percentage not delivered late, rounded to a whole number; none delivered gives no rate (the gauge is empty and the figure reads 0%). It is the same number as the weekly report's rate for `this` (REP-001).
6. 401 with no session, 403 for a driver.
7. **The two keys, stated once and used by the board, the driver's phone and the report.** (a) The *delivery day* is the calendar day, in the business time zone, of the order's recorded delivery time. It decides only the "today" delivered figures: the Delivered chip, the "Delivered today" card, the driver's "Delivered today" list and chip, and the delivered members of item 1. (b) The *order date* is the order's `date` field. It decides everything grouped by day or week: both charts, the "On time this week" gauge and the whole weekly report. So an order dated Sunday and delivered on Monday counts on Monday as "delivered today", and counts in last week's totals, not this week's.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 5 orders today, 2 delivered, 2 assigned, 1 with no driver, 1 of the assigned late | The today view is read | total 5, delivered 2, open 3, assigned 2, no driver 1, late now 1 |
| AC-2 | An undelivered order from yesterday | Read | It is in the list and counted late |
| AC-3 | An order dated yesterday and delivered yesterday | Read today | It is not in the list |
| AC-3a | An open order dated yesterday | A driver delivers it today and the view is read | It stays in the list as delivered; delivered rises by 1, open drops by 1, total is unchanged, and it is not counted late now |
| AC-3b | An order dated Sunday 27 Dec, delivered on time on Monday 28 Dec | The view is read on Monday | It is in the list and in the Delivered figure; it is in neither the bar chart nor the weekly gauge, and last week's report counts it |
| AC-3c | An open order dated tomorrow | Read | It is not in the list and not in any chart |
| AC-4 | 7 drivers, one with no stops | Read | 7 per-driver entries, the idle one with 0 open and 0 delivered |
| AC-5 | Orders on 12 different days | Read | The line chart series has the last 9 days with orders |
| AC-6 | 8 delivered orders dated this week, 2 of them delivered late | Read | On-time rate 75, equal to the report's rate for `this` |
| AC-7 | Nothing delivered this week | Read | No rate; the gauge reads 0% |
| AC-8 | A driver session | Read | 403 |
| AC-9 | No session | Read | 401 |

**Requirement BOARD-003 — The Today screen**

*As the* manager, *I want to* see the day at a glance, *so that* I can act on what is late or waiting.

Behaviour:

1. `/today` (in the board shell with its menu) shows the heading "Today" with today's long date, a search field "Search orders" (submitting it opens `/orders` with that text as the search) and a "New order" button, which opens the new-order dialog of ORD-003.
2. Three chips: "Late — N past their time" (singular: "1 past its time"; pressing scrolls to "Late now"), "Delivered — N so far today" (links to `/orders?status=delivered&deliveredOn=<today>`, the orders delivered today whatever their date) and "No driver — N still waiting" (links to the orders with no driver).
3. A line chart "Delivered and late, last working days" with a legend (Delivered, Late); a card "Give the waiting orders a driver" with "N orders have no driver yet." ("1 order has no driver yet.") and the button "Assign now", which scrolls to the waiting queue — when none is waiting the card reads "Every order has a driver" and "Nothing is waiting for a driver." with no button; a bar chart "This week"; a gauge "On time this week" with its percentage; a card "Orders today" with the total, "N still to deliver" and a ring of delivered over total; and a card "Delivered today" with "delivered / total" and a progress bar.
4. A queue "Late now" with a count badge and, per order, code, customer, address, the driver's name and the status tag; empty: "Nothing is running late." A queue "Waiting for a driver" with a count badge and, per order, code, customer, address, "Due HH:MM" or "Any time today" and a selector "Give to…" listing every driver as "Name · N open".
5. Section "Who has what" with a link "All orders": one card per driver (the avatar, the name, "N open, M delivered", a link to that driver's orders for today), listing the driver's stops with code and customer (a link to the order), "by HH:MM" or "Any time" (an earlier-dated order is prefixed with its short date), and a tag when delivered or late; a driver with no stops shows "No stops today". Cards are one column on a phone and up to four across on a wide screen.
6. The figures on the screen are exactly those of BOARD-002, and the tag text is "Late", "Delivered late", "Delivered", "Assigned" or "No driver". The "Delivered late" chip is never cut off at 390px wide.
7. The screen asks the server again every 60 seconds and when the window regains focus, so an order turns late, and a delivery the driver has just made appears, without a reload.
8. A driver or a visitor opening `/today` sees the access notice and no board data.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A manager signs in | The page loads | They land on `/today` and see the heading, the date, the three chips, the charts, both queues and the driver cards |
| AC-2 | 2 late open orders | The page loads | The chip reads "2 past their time" and "Late now" lists both with their drivers |
| AC-3 | 1 late open order | The page loads | The chip reads "1 past its time" |
| AC-4 | The late chip | It is pressed | The page scrolls to "Late now" |
| AC-5 | The "Delivered" chip, with an order dated yesterday delivered today | It is pressed | `/orders` opens with status Delivered and delivered-on today, and lists that order as well as those dated today |
| AC-6 | No order is waiting | The page loads | "Every order has a driver" and "Nothing is waiting for a driver." show, with no "Assign now" |
| AC-7 | A driver delivers an order | One minute passes | The delivered chip and the driver's card show it without a reload |
| AC-8 | An order due 10:00 and grace 10 | The clock passes 10:10 | Within a minute it moves to "Late now" |
| AC-9 | A driver with no stops | The page loads | Their card reads "No stops today" |
| AC-10 | A delivered-late order | The page is shown at 390px | The "Delivered late" tag is whole and not cut off |
| AC-11 | "1109" typed in search | Submitted | `/orders` opens with the search "1109" |
| AC-12 | A driver | Opens `/today` | The access notice for managers shows |
| AC-13 | All today's orders delivered, none open | The page loads | Late 0, "Nothing is running late.", "Nothing is waiting for a driver." |

**Requirement BOARD-004 — Assign a waiting order from the board**

*As the* manager, *I want to* pick a driver for a waiting order right on the board, *so that* I do not leave the page.

Behaviour:

1. Choosing a driver in "Give to…" assigns that order using the same rule as the Orders page (ORD-005): its status becomes "Assigned", it leaves "Waiting for a driver", and it appears on that driver's card.
2. A note "<code> is now with <driver name>" appears at the bottom of the screen and disappears by itself after 4 seconds; "<code> added to the board" after adding an order behaves the same way.
3. If the save is refused or fails, the order stays in the waiting queue and the message of the refusal is shown in the same note place.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Waiting order #1211 | "Priya Nair" is chosen | The note "#1211 is now with Priya Nair" shows, #1211 leaves the queue, Priya's card lists it, status "Assigned" |
| AC-2 | The note is shown | 4 seconds pass | It disappears without being touched |
| AC-3 | The save is refused | A driver is chosen | The order stays in the queue and the refusal message shows |
| AC-4 | The selector | It is opened | Every driver is listed with their count of open stops |
| AC-5 | An order added through "New order" | The dialog closes | "<code> added to the board" shows and goes by itself |

**Requirement BOARD-005 — Settings: the late rule**

*As the* manager, *I want to* state when an order counts as late, *so that* the flag matches how we work.

Behaviour:

1. `/settings` (management layout, title "Settings", button "Save changes") has a panel "When an order is late" with the note "A stop turns yellow once this time has passed." and fields "Minutes of grace after the deliver-by time" (whole number 0 to 240) and "Cut-off for an order with no time" (a time), and a panel "Orders" with the field "Where orders come from" (at most 80 characters, hint "A note for the team. Orders are still typed in on the board.").
2. The page starts with the stored values. A required field emptied shows "<Label> is needed"; nothing is saved. A grace outside 0–240 or not a whole number, and a cut-off that is not a time, are refused (422 naming the field).
3. "Save changes" saves, shows "Saved.", and the board, the table, the report and the driver's phone use the new rule on their next read.
4. Writing the rule is manager-only: 401 with no session, 403 for a driver. The rule cannot be added to or deleted.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A manager | Opens `/settings` | Both panels, three fields with the stored values (10, 18:00, "Typed in by the manager") and "Save changes" show |
| AC-2 | Grace changed to 20 and saved | The page is reloaded | 20 is shown and "Saved." appeared |
| AC-3 | Grace emptied | Saved | "<Label> is needed" and nothing saved |
| AC-4 | Grace 241 sent directly | The request is made | 422 naming `graceMinutes` |
| AC-5 | Cut-off "25:00" sent directly | The request is made | 422 naming `dayCutoff` |
| AC-6 | A driver session | A change is sent | 403; no session: 401 |
| AC-7 | Order text longer than 80 in "Where orders come from" | Saved | 422 naming `orderIntake` |
| AC-8 | A driver | Opens `/settings` | The access notice for managers shows |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Settings values out of range | Inline "<Label> is needed" or 422 naming the field |
| Boundary | Now exactly at limit; grace 0 and 240 | Not late at the limit; both bounds accepted |
| Not permitted | Driver or visitor on `/today`, `/settings`, today view | Access notice; 403 / 401 |
| Empty | No orders today | Chips show 0, both queues show their empty lines, every driver card reads "No stops today", charts draw with no points |
| Upstream failure | The today read fails | The screen keeps the last data and does not show a wrong zero. The design draws no error screen; wording is an open question |
| Conflict | A driver delivers an order the manager is assigning | Last write wins; the next read shows the truth |

**Data touched** — reads `orders` (all fields), `accounts` (driver names), `settings` (rule). Writes `settings` (graceMinutes whole minutes 0–240, dayCutoff `HH:MM`, orderIntake ≤80). The server keeps the delivered-late mark on delivered orders.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Today (`/today`) | Board with chips, charts, queues, "Who has what" | BOARD-002, BOARD-003, BOARD-004 | default; a queue's empty line; "Every order has a driver"; "No stops today"; the bottom note; new-order dialog |
| Settings (`/settings`) | Management settings page | BOARD-005 | default; field errors; saved ("Saved.") |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The today view answers within 500 ms at p95 with 10,000 orders in the database; the late flag is computed in the read, so a rule change shows on the next read |
| Correctness | One implementation of the late rule serves the today view, the orders list, the driver list and the report |
| Responsive | `/today` works from 390px wide with no horizontal page scroll; driver cards one column on a phone |
| Accessibility | The bottom note is announced as a status; every chip and control reachable by keyboard; focus visible |
| Freshness | The board reflects a change made elsewhere within 60 seconds |

## 7. Dependencies and assumptions

- **Depends on:** `data` (orders, accounts, settings), `auth` (manager role), `orders` (assign rule, delivered stamp).
- **Assumption (accepted for the owner):** an order is late only strictly after its limit; an order dated tomorrow is never late; a delivered-late record is kept when the rule later changes; the board refreshes every 60 seconds.
- **Assumption:** the brief's open question "what makes an order late" is answered as the owner's design shows: a deliver-by time plus grace minutes, or a day cut-off for an order with no time.

| Open question | Proposed default | Who decides |
|---|---|---|
| Which time zone is "now"? | `site.timeZone` in `content.json`, else the country of the site language, else `Asia/Ho_Chi_Minh` (BOARD-001.1); not a Settings page field | Stakeholder |
| What does the board show when the server cannot be reached? | The last data stays on screen; nothing new is drawn | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Today board with late orders flag and late rule | BOARD-001, BOARD-002, BOARD-003, BOARD-004, BOARD-005 | `test-cases/today-board-with-late-orders-flag-and-late-rule.md` |
