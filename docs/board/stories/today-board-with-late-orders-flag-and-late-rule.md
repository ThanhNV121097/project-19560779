# Story — Today board with late orders flag and late rule

Module: `board` · Requirements: BOARD-001 … BOARD-005 (`docs/board/SRS.md`)

## User story

As the **manager**, I want a Today board that shows today's orders, who has which, what is late and a few charts, and a Settings page where I state what "late" means, so that I hear about a late delivery from the board and not from the customer.

## In scope

- One server-side late rule (`graceMinutes`, `dayCutoff`, business-zone clock at minute precision, injectable clock) used by every read that returns an order: orders list, one order, today view, driver's list. The flag (`overdue` / `ok`) and "minutes past" are in each order; `delivered_late` is stored at delivery and never rewritten.
- The manager-only today view endpoint: day's orders with driver name, status and flag; figures; per-driver counts; line-chart and bar-chart series; this week's on-time rate.
- `/today` screen: heading and date, search, "New order" button (opens the ORD-003 dialog), three chips, charts, gauge, cards, "Late now" and "Waiting for a driver" queues, "Who has what" cards, 60-second and on-focus refresh.
- Assigning a waiting order from the board through the ORD-005 assign rule; the bottom note that clears itself after 4 seconds (the TL follow-up on the never-clearing toast).
- `/settings` screen and the manager-only write of the one settings record (`graceMinutes` 0–240, `dayCutoff` `HH:MM`, `orderIntake` ≤ 80), with 401/403/422 behaviour.
- Removing the browser-side late logic: the OrderKeeper save loop and the 13:20 sample clock / "assumed" marking for real data. The browser never decides late.
- The "Delivered late" tag not cut off at 390px on `/today`.

## Out of scope

- Order forms, orders table, order create/edit/delete endpoints, the assign rule itself and the delivered stamp: `orders` story (ORD-003, ORD-005). This story calls the assign rule and only adds the late flag to order reads. The "Delivered late" cut-off inside the Orders table is fixed in the orders story.
- Weekly report, charts of the report page and export: `reports` (this story only shares the rate figure).
- Notifying drivers or customers when an order turns late (needs a messaging service the owner has not chosen).
- Live driver location, route planning, photo/signature proof.
- A "time zone" field on Settings (it comes from `site.timeZone`/country/default).
- An error screen for a failed today read (the last data stays on screen).
- Sign-in, roles and the access notice component themselves (`auth`); this story only uses them.
- Driver's own screen (`driver view` story) beyond the shared flag it receives.

## UI scope

Screens: `/today` (default, queue empty lines, "Every order has a driver", "No stops today", bottom note, new-order dialog) and `/settings` (default, field errors, "Saved."). Uses the approved lilac board shell for `/today` and the neutral dashboard scope for `/settings`; components: NoticeChip, OrderQueue, StatusTag, Avatar, charts, Select, Dialog, toast (`role="status"`). Responsive from 390px with no horizontal page scroll; driver cards one column on a phone, up to four across wide.

## Acceptance criteria

Fixture unless stated: grace 10, cut-off 18:00, today 31 Dec, business zone as BOARD-001.1.

### Late rule (BOARD-001)

- SC-1 [BOARD-001 AC-1]: An open order due 10:00 is not late at 10:10.
- SC-2 [BOARD-001 AC-2]: The same order at 10:11 is late and carries "+11 min".
- SC-3 [BOARD-001 AC-3]: An open order with no time is not late at 17:59.
- SC-4 [BOARD-001 AC-4]: The same order at 18:01 is late.
- SC-5 [BOARD-001 AC-5]: An open order dated yesterday is late at 08:00.
- SC-6 [BOARD-001 AC-6]: An open order dated tomorrow is never late.
- SC-7 [BOARD-001 AC-7]: An order due 10:00 delivered at 10:30 reads as not late and is recorded delivered late.
- SC-8 [BOARD-001 AC-8]: An order due 10:00 delivered at 10:05 is not late and not delivered late.
- SC-9 [BOARD-001 AC-9]: Raising grace from 10 to 20 makes an open order due 10:00 (now 10:15) not late on the next read.
- SC-10 [BOARD-001 AC-10]: A delivered-late order stays "delivered late" after grace is raised.
- SC-11 [BOARD-001 AC-11]: With the browser clock two hours wrong, the flags equal those of the server clock.
- SC-12 [BOARD-001 AC-12]: Server clock pinned at 10:10:59 → order due 10:00 not late.
- SC-13 [BOARD-001 AC-13]: Pinned at 10:11:00 → late, "+11 min".
- SC-14 [BOARD-001 AC-14]: No-time order dated today at 18:05 is late, "+5 min".
- SC-15 [BOARD-001 AC-15]: An open order dated yesterday is late with no "+N min" figure.
- SC-16 [BOARD-001 AC-16]: With no `site.timeZone` and language `vi-VN`, days are cut in `Asia/Ho_Chi_Minh`; an order delivered 17:30 UTC on 30 Dec has delivery day 31 Dec.
- SC-17 [BOARD-001 AC-2]: The orders list, one order and the today view carry the same flag for the same order (one implementation).

### Today view (BOARD-002)

- SC-18 [BOARD-002 AC-1]: With 5 orders (2 delivered, 2 assigned, 1 no driver, 1 assigned late) the view returns total 5, delivered 2, open 3, assigned 2, no driver 1, late now 1.
- SC-19 [BOARD-002 AC-2]: An undelivered order from yesterday is listed and counted late.
- SC-20 [BOARD-002 AC-3]: An order dated and delivered yesterday is not listed.
- SC-21 [BOARD-002 AC-3a]: An open order dated yesterday, delivered today, stays listed as delivered; delivered +1, open −1, total unchanged, not late.
- SC-22 [BOARD-002 AC-3b]: An order dated Sunday and delivered on time Monday is in Monday's list and Delivered figure, in neither the bar chart nor the weekly gauge.
- SC-23 [BOARD-002 AC-3c]: An open order dated tomorrow is in no list, figure or chart.
- SC-24 [BOARD-002 AC-4]: 7 drivers give 7 per-driver entries; the idle one shows 0 open, 0 delivered.
- SC-25 [BOARD-002 AC-5]: Orders on 12 different days give a line series of the last 9 days with orders.
- SC-26 [BOARD-002 AC-6]: 8 delivered orders this week, 2 delivered late, gives on-time rate 75, equal to the report's rate for `this`.
- SC-27 [BOARD-002 AC-7]: Nothing delivered this week gives no rate; the gauge reads 0%.
- SC-28 [BOARD-002 AC-8, AC-9]: A driver session gets 403; no session gets 401.

### Today screen and assigning (BOARD-003, BOARD-004)

- SC-29 [BOARD-003 AC-1]: A manager signing in lands on `/today` and sees heading, date, three chips, charts, both queues and driver cards.
- SC-30 [BOARD-003 AC-2, AC-3]: Two late open orders read "2 past their time" and both are in "Late now" with drivers; one reads "1 past its time".
- SC-31 [BOARD-003 AC-4]: Pressing the late chip scrolls to "Late now".
- SC-32 [BOARD-003 AC-5]: The Delivered chip opens `/orders` with status Delivered and delivered-on today, listing an order dated yesterday and delivered today.
- SC-33 [BOARD-003 AC-6, AC-13]: With none waiting: "Every order has a driver", "Nothing is waiting for a driver.", no "Assign now"; with all delivered also "Nothing is running late.".
- SC-34 [BOARD-003 AC-7, AC-8]: A driver's delivery, and an order passing its limit, show on the board within a minute with no reload.
- SC-35 [BOARD-003 AC-9]: A driver with no stops shows "No stops today".
- SC-36 [BOARD-003 AC-10]: At 390px a "Delivered late" tag is whole and the page has no horizontal scroll.
- SC-37 [BOARD-003 AC-11]: Submitting "1109" in search opens `/orders` with search "1109".
- SC-38 [BOARD-003 AC-12, BOARD-005 AC-8]: A driver opening `/today` or `/settings` sees the access notice and no data.
- SC-39 [BOARD-004 AC-1, AC-4]: The "Give to…" selector lists every driver as "Name · N open"; choosing "Priya Nair" for #1211 shows "#1211 is now with Priya Nair", removes it from the queue, lists it on Priya's card as "Assigned".
- SC-40 [BOARD-004 AC-2, AC-3, AC-5]: The note disappears after 4 seconds; a refused save keeps the order queued and shows the refusal; "<code> added to the board" shows after New order and clears itself.

### Settings (BOARD-005)

- SC-41 [BOARD-005 AC-1, AC-2]: `/settings` shows both panels, the stored values (10, 18:00, "Typed in by the manager") and "Save changes"; saving 20 shows "Saved." and 20 after reload.
- SC-42 [BOARD-005 AC-3]: An emptied required field shows "<Label> is needed" and nothing is saved.
- SC-43 [BOARD-005 AC-4, AC-5, AC-7]: Grace 241, cut-off "25:00" and an `orderIntake` over 80 characters get 422 naming `graceMinutes`, `dayCutoff`, `orderIntake`; grace 0 and 240 are accepted.
- SC-44 [BOARD-005 AC-6]: A driver changing the rule gets 403, no session 401; the rule cannot be created or deleted.

## Dependencies

- Lands after `data` (orders, accounts, settings tables and generic reads), `auth` (manager role, access notice) and `orders` (assign rule, delivered stamp, New order dialog).
- No external account or key is needed.

## Assumptions

- Late only strictly after the limit; tomorrow's orders never late; delivered-late kept when the rule changes; refresh every 60 seconds.
- "What makes an order late" is the owner's design: deliver-by time plus grace, or a day cut-off for an order with no time.
- When the today read fails, the last data stays on screen with no new wording.
- The "ENDPOINTS" note in the plan item naming `orders` is read as: this story adds the flag to order reads and the today view; order create/edit/delete stay with the orders story, so nothing is built twice.
