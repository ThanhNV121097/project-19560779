# SRS — Site as designed

Module: `site`
Design: [View the approved design](http://localhost:9400)
Design system: `design/design-system.md`

> Covers only the plan item "The site as designed". Behaviour that needs a backend belongs to `auth`, `data`, `orders`, `board` and `reports`.

## 1. Purpose

The public face and the frame of Runsheet: the home page, the two account pages' frame, the page for an address that does not exist, and the two shells (public header/footer, and the manager's board menu) that every other page sits in. A visitor who is not signed in learns in one screen what the board does and where to sign in; a signed-in person gets to their own area in one click.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in | Open the home page, the sign-in and sign-up pages, and the not-found page |
| Manager | Signed-in account with role manager | Everything a visitor may do, plus see the live board preview and team count on the home page, and use the manager's menu |
| Driver | Signed-in account with role driver | Everything a visitor may do; the home page's main button takes them to their stops |

## 3. Scope

**In scope** — the plan item "The site as designed":

- Home page, public header and footer, mobile menu, the manager's board menu and shell, not-found page, access notice, and the visual rules in `design/design-system.md`.

**Out of scope**

- Sign-up, sign-in, roles and the access check — belong to the `auth` module.
- Real records behind the home page's team count and board preview — served by the `data` module.
- Contact form, call and Zalo buttons — deliberately not built: the brief gives no contact details and asks for no way to be reached. The floating dock renders nothing while `contact.phone` and `contact.zalo` are empty, and that is the required behaviour.
- Customer-facing tracking, maps, photo or signature proof, driver chat — deliberately not built (the owner left them out).
- Any feature that needs a third-party key — none is in the brief; nothing is drawn as "Coming soon".

## 4. Functional requirements

### 4.1 The site as designed

**Requirement SITE-001 — Home page for a visitor**

*As a* visitor, *I want to* see what Runsheet is and where to sign in, *so that* I can get to my account in one click.

Behaviour:

1. The page shows the headline "Every stop, on one board.", the line "Today's orders, who has each one, and what is running late." and three ticked points: "Each driver sees only their own stops", "Late orders flagged in yellow", "Weekly totals you can export".
2. A visitor sees two buttons: "Sign in" (to the sign-in page) and "Create account" (to the sign-up page).
3. Beside the text a picture of the board is drawn, tagged "Example", with made-up figures (late, delivered, waiting orders, a line chart "Deliveries", a bar chart "This week", a gauge "On time this week", "Orders today", a search field "Search orders" and a card "Give the waiting orders a driver"). It is a picture only: nothing in it can be pressed, and it reads as a single image with the description "An example of the manager's board with made-up figures: late, delivered and waiting orders, a line chart and a gauge".
4. Below, the section "How a day runs" shows three steps in order: "The manager puts orders in", "Drivers see their own list", "One tap when it is done", each with its one-line explanation as written in the content file.
5. The words and the four palette colours are editable by the owner in the Studio; none is fixed in code.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A visitor, not signed in | Opens `/` | The headline, the line and the three points of item 1 are shown |
| AC-2 | A visitor, not signed in | Opens `/` | "Sign in" leads to `/sign-in` and "Create account" leads to `/sign-up` |
| AC-3 | A visitor, not signed in | Opens `/` | The board picture is shown with the tag "Example" and with the figures from the content file, never from the database |
| AC-4 | A visitor, not signed in | Opens `/` | "How a day runs" lists the three steps with their titles and lines, in order |
| AC-5 | Any visitor | Tabs through the board picture | Nothing in it takes focus |
| AC-6 | The owner has changed the headline in the Studio | A visitor opens `/` | The changed headline is shown |

**Requirement SITE-002 — Home page for a signed-in person**

*As a* signed-in manager or driver, *I want to* reach my own area from the home page, *so that* I do not hunt for it.

Behaviour:

1. Instead of the two visitor buttons one button "Open your board" is shown. It leads a manager to `/today` and a driver to `/my-orders`.
2. For a manager only, a card under the buttons shows the number of people on the team, counted from the accounts, as "N people on the team" and "M manager(s), K driver(s)" (singular "manager" / "driver" when the count is 1). A driver sees no such card.
3. For a manager only, the board picture shows the team's real figures for today (late now, delivered, waiting, total, the day-by-day line, this week's bars and the on-time gauge) and carries no "Example" tag; anyone else sees the example.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in manager | Opens `/` | The button "Open your board" leads to `/today` |
| AC-2 | A signed-in driver | Opens `/` | The button "Open your board" leads to `/my-orders` |
| AC-3 | A manager and an accounts table of 1 manager and 7 drivers | Opens `/` | The card reads "8 people on the team" and "1 manager, 7 drivers" |
| AC-4 | A signed-in driver | Opens `/` | No team card is shown |
| AC-5 | A manager and today's orders in the database | Opens `/` | The picture's late, delivered, waiting and total figures equal those on `/today` |
| AC-6 | A driver | Opens `/` | The picture is the example and carries the tag "Example" |

**Requirement SITE-003 — Frames: public header and footer, board menu, access notice, not-found page**

*As a* visitor or signed-in person, *I want to* find my way around, *so that* I always see where I am and how to leave.

Behaviour:

1. Public pages (`/`, `/sign-in`, `/sign-up`, unknown addresses) share a header with the logo (a link to `/`), the links "Sign in" and "Create account", and a menu button below 1024px that opens a full-screen menu with the same two links and closes with "Close menu"; the footer reads "Runsheet, the delivery board for one team."
2. The manager's pages `/today` and `/report` sit in a left menu titled "Delivery board" with the heading "Main menu" and five links in this order: Today, Orders, Weekly report, Team, Settings. The current page is marked. Below 1024px the menu is behind the menu button. At the foot are the person's avatar, name, role label (Manager) and a "Sign out" button; signing out returns to `/`.
3. The manager's other pages (`/orders`, `/orders/:id`, `/team`, `/settings`) sit in the neutral management layout with the same five links in the same order, a title bar and the signed-in person's name and role.
4. A person who opens a page that is not theirs sees the access notice instead of the page: a lock, a title and a line, and one button. For a manager-only page: "This page is for the manager" / "Drivers see their own orders only."; for the driver page: "This page is for drivers" / "Sign in with a driver account to see its orders.". The button reads "Sign in" (to `/sign-in`) for someone not signed in, "Go to the board" (to `/today`) for a manager and "Go to my orders" (to `/my-orders`) for a driver.
5. An address the site does not have shows "This page is not here", "The address may be mistyped, or the page has moved. Everything else is where it was." and a link "Back to the home page", inside the public header and footer.
6. The driver's page `/my-orders` has its own light header (logo, avatar, name from 640px up, "Sign out" icon button) and no menu.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A visitor on a 1280px screen | Opens `/` | The header shows the logo, "Sign in" and "Create account"; the footer shows the footer line |
| AC-2 | A visitor on a 390px screen | Taps the menu button | A menu opens with the same two links and a "Close menu" button |
| AC-3 | A manager | Opens `/today` | The menu lists Today, Orders, Weekly report, Team, Settings in that order, with Today marked as current |
| AC-4 | A manager | Presses "Sign out" in the menu | The session ends and `/` is shown |
| AC-5 | A manager | Opens `/orders` | The same five links are listed in the same order |
| AC-6 | A driver | Opens `/today` | The access notice "This page is for the manager" is shown with the button "Go to my orders" |
| AC-7 | A visitor, not signed in | Opens `/my-orders` | The access notice "This page is for drivers" is shown with the button "Sign in" |
| AC-8 | A manager | Opens `/my-orders` | The access notice "This page is for drivers" is shown with the button "Go to the board" |
| AC-9 | Anyone | Opens `/no-such-page` | "This page is not here" and the link "Back to the home page" are shown inside the public header and footer |
| AC-10 | A driver | Opens `/my-orders` | The light header shows the logo, the driver's name (at 640px and wider) and a sign-out button, and no menu |
| AC-11 | The contact fields in the content file are empty | Any visitor opens a page on a 390px screen | No call or Zalo button is shown |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | A person opens a page of the other role | The access notice of item 4; the page's content is not drawn |
| Not found | An address the site does not have | The not-found page of item 5 |
| Invalid input, loading, empty, error | — | Not applicable: the home page and the frames read no input and the approved design draws each of them in one state |

**Data touched** — none written. Reads: the signed-in person's name and role; the accounts' roles (team card); today's and this week's figures (live board picture, from `board`).

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Home (`/`) | Hero, board picture, "How a day runs" | SITE-001, SITE-002 | default |
| Public header, mobile menu, footer | Header and footer of public pages | SITE-003 | default; menu open and closed |
| Board shell (`/today`, `/report`) | Left menu, "Delivery board" | SITE-003 | default; menu open and closed below 1024px |
| Management layout (`/orders`, `/orders/:id`, `/team`, `/settings`) | Neutral dashboard layout | SITE-003 | default |
| Access notice | Lock card | SITE-003 | default (manager-page and driver-page wording) |
| Not found | "This page is not here" | SITE-003 | default |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Responsive | Every page in this module works from 320px wide with no horizontal page scroll |
| Accessibility | Keyboard reachable, visible focus, text contrast ≥ 4.5:1 against its background, menu button labelled "Open menu" / "Close menu" |
| Localisation | Copy is English; dates and numbers use the site locale in `content.json` |
| Editability | Every word shown comes from `content.json`, so the owner can change it in the Studio |

## 7. Dependencies and assumptions

- **Depends on:** `auth` for the session (role decides which button, card and picture), `data` and `board` for the real figures in the manager's board picture.
- **Assumption:** the product name "Runsheet" and the lilac palette are the approved design's; the "Delivery board" tagline under the logo in the menu is the design's.

| Open question | Proposed default | Who decides |
|---|---|---|
| Contact details (phone, Zalo) for the floating dock | None shown; the owner can fill them in the Studio | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| The site as designed | SITE-001, SITE-002, SITE-003 | `test-cases/the-site-as-designed.md` |
