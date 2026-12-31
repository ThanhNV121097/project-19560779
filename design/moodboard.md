# Runsheet: moodboard

**Template (chosen by the owner):** Lilac Dashboard, `design/template.jpg`. It is the direction; this file says how one delivery team of eight sits in it.

**Name:** the owner gave none. *Runsheet* is the trade's word for a driver's list of stops.

## References

| Site | Technique taken | Adapted here |
|---|---|---|
| https://www.shipora.com/ | Order table with status chips; assign panel that lists a driver with their open stops | The assign list on the board shows each driver's open stops |
| https://www.shipday.com/ | Unassigned order to driver in one choice | One select per waiting order, on the board |
| https://zippykind.com/ | Drivers have their own login and see only their stops; one tap at the door | `/my-orders` shows only that driver's stops, one button each |
| https://dribbble.com/search/delivery-driver-app | "3 stops left" headline, progress shown, next stop largest | The driver's first screen, with progress as one ring |
| https://dribbble.com/search/login-page | Split screen: form one side, a piece of the product on a colour field the other | Sign-in and sign-up, with the giant circle as the field |
| https://dribbble.com/search/delivery-dashboard | Figures first, one chart wide, the thing waiting called out | The board and the weekly report |

## How the business sits in the template

| Template device | Carries |
|---|---|
| PASTEL NOTIFICATION CHIP | Late (yellow), Delivered (mint), No driver (lilac), with live counts |
| WAVY LINE CHART | Delivered (indigo) and late (yellow) per day |
| GAUGE DIAL | Share of this week's deliveries that were on time |
| INDIGO PROMO CARD | The one job waiting: orders with no driver. On the driver's phone, the next stop |
| GIANT CIRCLE BACKDROP | Behind the board preview on `/`, and behind the side panel on sign-in and sign-up. The preview shows the team's figures to the signed-in manager only; anyone else sees a day marked "Example" |
| Balance + bar chart column | Delivered this week, per day (the team shows no money) |
| Task totals | Orders today (donut) and delivered today (progress bar) |

**What the template cannot make:** the tilted, cropped, overlapping cards are flat and aligned; one circle, not layers. Avatars are initials discs: stock faces would be a false claim about named drivers.

## Look

- Palette, unchanged from the template: ground `#FBFBFD`, surface `#FFFFFF`, ink `#1D1B3A`, soft ink `#5F5C80` (the template's `#6D6A8C`, darkened to pass contrast on the pastels), accent `#6857F6`, line `#E7E5F5`, accent wash `#E9E8FB`, circle `#D9D5FC`, deep indigo `#2C18B8`, yellow `#F4C430`.
- Faces: Poppins 600 for headings, Poppins 400 for text. Scale 40 / 28 / 20 / 15 / 13 (small text raised from 12 so it stays readable). Cards 20px, inputs 10px, buttons and chips full pills.
- **Where the template stops:** the record screens (`/orders`, `/orders/:id`, `/team`, `/settings`) are the management area and use the scaffold's `DashboardLayout` with its own neutral palette, which a design does not restyle. The screens the picture shows (front page, board, report, driver phone) are lilac.

## Motion (lively)

Load: the headline's words rise, then the chart lines wipe in from the left and the gauge needle swings to its value. That needle swing is the one thing nothing else does. Chips tilt under the pointer, the main button leans to it, figures count up, the circle drifts a few percent. Reduced motion: everything stands still and complete.

## THE PAGES NOBODY DREW

`/sign-in`
Who arrives: one of the eight, to get to their own screen.
First screen: the form card on the left; the giant circle on the right is the largest thing.
The look: GIANT CIRCLE BACKDROP holding the panel; PASTEL NOTIFICATION CHIP naming what the board flags (no live figures before sign-in); INDIGO PROMO CARD.
From what I looked at: https://dribbble.com/search/login-page (form left, product on a colour field right); https://zippykind.com/ (each driver has a login and sees only their stops).

`/sign-up`
Who arrives: a new driver.
First screen: three fields and one button; the indigo card says what happens next.
The look: GIANT CIRCLE BACKDROP, INDIGO PROMO CARD, PASTEL NOTIFICATION CHIP.
From what I looked at: https://dribbble.com/search/login-page (same split, so the two doors match); https://zippykind.com/ (the manager stays in charge of who is who).

`/today`
Who arrives: the manager, to see what needs doing now.
First screen: three chips, then the line chart, largest.
The look: all five devices except the circle.
From what I looked at: https://dribbble.com/search/delivery-dashboard (figures, then one wide chart); https://www.shipday.com/ (assign from the board); https://www.shipora.com/ (late and unassigned called out).

`/orders`
Who arrives: the manager, to find, add or change an order.
First screen: search, filters and the table.
The look: management area (neutral palette); status and late as words with marks.
From what I looked at: https://www.shipora.com/ (columns: customer, address, time, status).

`/orders/:id`
Who arrives: the manager, to reassign or close one order.
First screen: the order's fields and its delivery state.
The look: management area.
From what I looked at: https://www.shipora.com/ (driver block inside the order's details).

`/report`
Who arrives: the manager, at the end of a week.
First screen: three chips, the week's chart largest, export on the indigo card at its right.
The look: PASTEL NOTIFICATION CHIP, WAVY LINE CHART, GAUGE DIAL, INDIGO PROMO CARD.
From what I looked at: https://dribbble.com/search/delivery-dashboard (totals above the chart, table under); https://zippykind.com/ (per-driver figures).

`/team`
Who arrives: the manager, to check who is a driver.
First screen: the eight accounts in a table.
The look: management area.
From what I looked at: https://zippykind.com/ (the manager owns driver logins).

`/settings`
Who arrives: the manager, to set what counts as late.
First screen: one short form.
The look: management area.
From what I looked at: https://www.shipora.com/ (lateness named as an alert the team sets store by).

`/my-orders`
Who arrives: a driver on a phone, between two stops.
First screen: stops left, then the next stop in full with Mark delivered.
The look: INDIGO PROMO CARD as the next stop; PASTEL NOTIFICATION CHIP; the task-total donut as round progress.
From what I looked at: https://dribbble.com/search/delivery-driver-app (stops left, one big action); https://zippykind.com/ (one tap at the door).

## COMMITMENTS

1. `/` at 1440: brand, headline and three short bullets on the left; a white dashboard with a left menu on a giant lilac circle on the right.
2. Three pastel chips (yellow, mint, lilac) sit above a line chart with one indigo and one yellow curve.
3. A half-ring violet gauge with an orange needle that swings in on load.
4. A solid indigo card at the right of the dashboard, and as the driver's next stop.
5. Poppins semibold headings, 20px card corners, pill buttons, soft violet shadow.
6. Motion: headline words rise, chart lines wipe in, chips tilt, main button leans, figures count.
7. The driver's phone shows only their stops, with one Mark delivered button per stop.
