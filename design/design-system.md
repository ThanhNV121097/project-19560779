# Design System — Runsheet

> Source of truth: the approved design in `code/frontend/src`. Every value below is extracted from it.
> Values live in `src/theme.css`; this document names them by token. A hex shown here is what the token reads today — the owner may change the four palette colours and the words (`src/content.json`, by content key) in the Studio, so always build with the token, never the hex.

Last updated: 2026-12-31

## 1. Foundations

Two scopes exist. The **lilac scope** (`:root`) styles the front page, sign-in/sign-up, the manager board (`/today`, `/report`) and the driver screen (`/my-orders`). The **dashboard scope** (`[data-dashboard]`, neutral slate and blue, tighter radius) styles `/orders`, `/orders/:id`, `/team`, `/settings`. The dashboard scope overrides colour, radius, shadow and `--wash` only; the typeface is never overridden.

Components use Tailwind utilities that name tokens (`bg-ground`, `text-ink-soft`, `border-line`, `rounded-chip`). No raw hex, no arbitrary-value classes, no palette colours from outside the theme.

### 1.1 Color

| Token | Lilac value | Dashboard value | Used for |
|---|---|---|---|
| `--ground` | `#FBFBFD` | `#F8FAFC` | Page background |
| `--surface` | `#FFFFFF` | `#FFFFFF` | Cards, panels, sidebar, inputs |
| `--ink` | `#1D1B3A` | `#0F172A` | Body text, headings |
| `--ink-soft` | `#5F5C80` | `#64748B` | Secondary text, inactive nav, captions |
| `--accent` | `#6857F6` | `#2563EB` | Primary action fill, focus border, link hover |
| `--accent-ink` | `#FFFFFF` | `#FFFFFF` | Text/icon on accent |
| `--accent-soft` | `#E9E8FB` | (inherits) | Lilac chip fill, active nav pill, focus ring, count pill |
| `--circle` | `#D9D5FC` | (inherits) | Giant circle behind the board; one avatar tone |
| `--deep` | `#2C18B8` | (inherits) | Indigo promo card; text on `accent-soft` (active nav, count pill) |
| `--deep-ink` | `#FFFFFF` | (inherits) | Text on `--deep` |
| `--sun` / `--sun-soft` | `#F4C430` / `#FCEFC3` | (inherits) | Late flag, second chart line |
| `--mint` / `--mint-soft` | `#1B8A58` / `#D8F3E6` | (inherits) | Delivered |
| `--needle` | `#EE7A52` | (inherits) | Gauge needle |
| `--danger` / `--danger-ink` | `#B42318` / `#FFFFFF` | `#DC2626` / `#FFFFFF` | Errors, destructive action |
| `--wash` | 6% ink mixed into surface | `#F1F5F9` | Waiting tag, table header, hover fill |
| `--line` | `#E7E5F5` | `#E2E8F0` | Dividers, card and table borders |
| `--field-line` | `rgba(29,27,58,.5)` | `#CBD5E1` | Input and select border (utility `border-field`) |
| `--product-ground` / `--product-ground-ink` | `#F2F1FA` / `#55527A` | (inherits) | Picture tile ground and ink |
| `--picture-ground` / `--picture-ink` | `--surface` / `--ink-soft` | `#F1F5F9` / `#64748B` | Picture placeholder tile |

Status meaning is fixed: late = `sun-soft`, delivered = `mint-soft`, assigned = `accent-soft`, waiting = `wash`. Status is always a word plus an icon, never colour alone.

#### Contrast audit (lilac scope, computed from the values above)

| Foreground | Background | Ratio | Passes |
|---|---|---|---|
| `ink` | `ground` | ~16:1 | AA |
| `ink` | `surface` | ~16.5:1 | AA |
| `ink-soft` | `surface` | ~6.3:1 | AA |
| `ink-soft` | `ground` | ~6.0:1 | AA |
| `accent-ink` | `accent` | ~4.9:1 | AA |
| `deep-ink` | `deep` | ~10.9:1 | AA |
| `deep` | `accent-soft` | ~8.9:1 | AA |
| `ink` | `accent-soft` | ~13.5:1 | AA |
| `ink` | `sun-soft` | ~14:1 | AA |
| `ink` | `mint-soft` | ~14:1 | AA |
| `danger` | `surface` | ~6.6:1 | AA |
| `accent-ink` | `mint` (icon disc) | ~4.4:1 | AA Large / graphics only |
| `accent` (dashboard) | `surface` | ~5.2:1 | AA |

### 1.2 Spacing

Tailwind's spacing scale is the `--space-*` scale (`p-4` = `--space-4`).

| Token | Value |
|---|---|
| `--space-1` | 4px |
| `--space-2` | 8px |
| `--space-3` | 12px |
| `--space-4` | 16px |
| `--space-6` | 24px |
| `--space-8` | 32px |
| `--space-12` | 48px |
| `--space-16` | 64px |

Layout tokens: `--page` 1200px (utility `max-w-page`), `--gutter` clamp(20px, 5vw, 64px), `--header-h` 64px, `--dock-space` 88px plus the safe-area inset (bottom clearance below 1024px while ContactDock floats).

### 1.3 Typography

- Display: `--font-display` Poppins. Body: `--font-body` Poppins. One face for both; no mono face is defined.

| Token | Value | Used for |
|---|---|---|
| `--size-h1` | clamp(2.25rem, 3.2vw, 2.5rem) | Page title (h1) |
| `--size-h2` | clamp(1.5rem, 2.2vw, 1.75rem) | Section title (h2) |
| `--size-h3` | 1.25rem | Card/queue title |
| `--size-body` | 0.9375rem (15px) | Body, set on the app root |
| `--size-small` | 0.8125rem (13px) | Captions, tags, helper and error text |

Other sizes in use: `text-sm` for labels, rows and nav; `text-base` for text inputs; 0.6875rem for the compact NoticeChip line.

| Token | Value | Used for |
|---|---|---|
| `--weight-display` | 600 | Headings (Tailwind preflight resets headings to inherit, so apply this token explicitly) |
| body weight | 400 | Running text |
| medium (`font-medium`) | 500 | Labels, nav, tags |
| semibold (`font-semibold`) | 600 | Row titles, names, chip titles |
| `--tracking-display` | 0em | Headings (no tightening) |

Numbers that line up (counts, minutes, codes, table cells) use `tabular-nums`. Heading levels are used in order.

### 1.4 Radius, border, shadow, motion

| Token | Lilac | Dashboard | Used for |
|---|---|---|---|
| `--radius` | 20px | 6px | Cards, panels, dialogs |
| `--radius-sm` | 10px | 4px | Inputs |
| `--radius-chip` | 14px | (inherits) | NoticeChip |
| `--radius-pill` | 999px | (inherits) | Tags, nav pills, avatars, buttons on the board and driver screens |
| `--shadow-sm` | 0 2px 12px lilac 8% | 0 1px 2px slate 6% | Resting cards |
| `--shadow-md` | 0 12px 32px lilac 14% | 0 4px 12px -6px slate 18% | Floating layers |

Border: 1px `--line` for surfaces, 1px `--field-line` for form controls.
Motion: `--duration-fast` 120ms, `--duration-base` 220ms, `--ease-out` cubic-bezier(0.2, 0.7, 0.2, 1). The owner chose "lively" motion, supplied by the single `<Motion />` element in `App.tsx`; cards and chips carry `data-tilt`. Movement is removed under `prefers-reduced-motion: reduce`.

### 1.5 Layout and breakpoints

| Name | Min width | Behaviour |
|---|---|---|
| `sm` | 640px | Auth card padding grows from `p-6` to `p-8`; dialogs reach `max-w-lg` |
| `md` | 768px | The `use-mobile` hook switches the dashboard sidebar to its sheet below this width |
| `lg` | 1024px | BoardShell shows the 14.5rem left menu and hides the top header and menu button; DataTable shows `secondary` columns; ContactDock hides |

Content width is capped at `max-w-page`; board content has `px-5` (`lg:px-8`) and `py-6`. The driver screen is designed for a phone width (390px).

Z-index scale (values in use):

| Layer | Value |
|---|---|
| Base / in-flow raised content | 0, `z-10` |
| Sticky dashboard header | `z-10` |
| Select list, public header | `z-20` |
| Toast ("assigned" note) | `z-30` |
| Dialogs, sheets, dropdown menus, tooltips, ContactDock, motion progress bar | `z-50` |
| Mobile menu | `z-[60]` |

## 2. Components

### 2.1 Button (`ui/button.tsx`)

**Purpose** — every action. Not for navigation between pages (use a link).
**Anatomy** — `[icon?] [label]`. Variants in use: default (accent fill), outline, ghost, destructive (`danger` fill); sizes `sm` and `icon-sm`. Auth and board calls to action use the pill shape (`rounded-full`, `bg-accent text-accent-ink`).

| State | Visual change | Tokens |
|---|---|---|
| Default | Filled or outlined per variant | `accent`, `accent-ink`, `line` |
| Hover | Ghost/outline gain a fill; destructive darkens to 90% | `wash`, `danger` |
| Focus (keyboard) | Border `accent` plus a 3px ring at 50% accent | `accent` |
| Disabled | 50% opacity, no pointer events | — |

**Accessibility** — icon-only buttons carry `aria-label`; the current page button carries `aria-current="page"`.

### 2.2 TextField (`TextField.tsx`)

**Purpose** — a labelled text, email or password field in the sign-in and sign-up forms.
**Anatomy** — `[label] [input] [error?]`; the error is an alert icon plus `--size-small` text in `danger`, tied to the input with `aria-describedby`.

| State | Visual change | Tokens |
|---|---|---|
| Default | 1px field border on `surface`, radius `sm` | `field-line`, `surface` |
| Focus | Border `accent`, 2px ring `accent-soft` | `accent`, `accent-soft` |
| Error | Border `danger`, error line below, `aria-invalid` | `danger` |

### 2.3 Select (`Select.tsx`)

**Purpose** — every choice from a list; never a bare `<select>`.
**Anatomy** — combobox button (label, chevron) and a listbox below it, or above when there is no room.

| State | Visual change | Tokens |
|---|---|---|
| Default | Field-border button; placeholder in `ink-soft` | `field-line`, `surface` |
| Open | Listbox with border and shadow; active option `accent` fill | `accent`, `accent-ink` |

**Accessibility** — arrows, Home, End, Enter, Escape, Tab and type-ahead work; `aria-expanded`, `aria-controls`.

### 2.4 StatusTag and OrderBadge

**Purpose** — an order's state as a word plus an icon. StatusTag is the full form (late adds "+N minutes" unless `brief`); OrderBadge is the management-table form and defers to StatusTag when late.
**Anatomy** — `[icon 13px] [word] [+N min?]`, pill, `px-2.5 py-1`, `--size-small`, medium weight, `ink` text, no wrap.

| Variant | Fill | Icon |
|---|---|---|
| Waiting | `wash` | account |
| Assigned | `accent-soft` | shipping |
| Delivered | `mint-soft` | done |
| Late / Delivered late | `sun-soft` | alert |

States: default only. Words come from content keys `status.*`.

### 2.5 NoticeChip

**Purpose** — a pastel chip with a round icon, bold title and a grey count line; used for late/assigned/delivered summaries. Renders as a link (`to`), a button (`onClick`) or a plain block.
**Variants** — `sun`, `mint`, `lilac` (box `*-soft`, icon disc `sun`/`mint`/`accent`). `compact` shrinks the disc to 24px and the line to 0.6875rem.

| State | Visual change | Tokens |
|---|---|---|
| Default | Soft fill, radius `chip`; tilts under the Motion layer | `*-soft`, `ink`, `ink-soft` |

### 2.6 Avatar

**Purpose** — a person as initials (no stock faces). Sizes `sm` 24px, `md` 32px, `lg` 44px. Tone is chosen from `accent-soft`, `sun-soft`, `mint-soft`, `circle` by a hash of the name. Decorative (`aria-hidden`). State: default.

### 2.7 OrderQueue

**Purpose** — a short list of orders needing action, with the action at each row's end.
**Anatomy** — `surface` card, h2 title with a count pill (`accent-soft`/`deep`), a divided list (code, customer, address; `aside` slot), or an empty line in `ink-soft`.

| State | Visual change |
|---|---|
| Default | Rows with `line` dividers; row title turns `accent` on hover |
| Empty | One sentence saying what would appear here |

### 2.8 DataTable (`DataTable.tsx`, with `ui/table`)

**Purpose** — every list in the management area: sort, page, export.
**Anatomy** — bordered card holding a table (header row on `wash`), a footer with range text, "Rows per page" Select, Export button and numbered pager. Cells wrap at two lines; `secondary` columns appear from `lg`.

| State | Visual change |
|---|---|
| Default | Sortable headers show ↕, ▲ or ▼ with `aria-sort` |
| Loading | "Loading…" line in the empty region |
| Empty | Page-supplied sentence saying what would fill it, else "Nothing to show." |
| Page button current | Filled variant with `aria-current="page"` |
| Page button disabled | Previous/Next at the ends, 50% opacity |

### 2.9 BoardShell

**Purpose** — frame for `/today` and `/report`: left menu (brand, areas, signed-in person with sign-out) from `lg`; below that a 64px header with the menu toggle and a full-screen MobileMenu.
**Anatomy** — 14.5rem `surface` sidebar with right `line` border; nav items are pill links.

| State | Visual change |
|---|---|
| Nav item default | `ink-soft` text |
| Nav item hover | Text moves to `ink` |
| Nav item current | `accent-soft` fill, `deep` text, `aria-current="page"` |
| Mobile menu closed / open | Header button toggles a full-screen panel under the header |

### 2.10 AccessNotice

**Purpose** — what a signed-in or signed-out person sees on a screen that is not theirs: a lock icon on `sun-soft`, title and line by role (`access.manager.*`, `access.driver.*`) and one pill link to their own screen or to sign in. Full-screen on `accent-soft`. State: default.

### 2.11 Charts (BarChart, LineChart, Donut, Gauge, TodayCharts)

**Purpose** — weekly totals and today's figures. Series use `accent` first, `sun` second, with `mint` for delivered and `needle` for the gauge needle. State: default.

### 2.12 Dialog, toast and menus (`ui/dialog`, `ui/dropdown-menu`, `ui/tooltip`)

Dialog (used by NewOrderDialog): `surface` card, `rounded-lg`, `p-6`, 50% black backdrop, close button top-right with a focus ring. Toast: the "assigned" note is a fixed `ink` pill with `surface` text, `role="status"`. Tooltip: `ink` bubble with `surface` text. Menu items focus to `wash`.

## 3. Content and formatting

- Voice: short, working-tool language; every word lives in `src/content.json` and is addressed by key.
- Times are shown in 24-hour form (the sample clock is 13:20); counts and minutes are tabular numerals; export files are UTF-8 CSV with a BOM.
- Sentence case for buttons, headings and labels.
- Empty states say what is missing and what would fill it; field errors sit under the field with an alert icon.
- Today's orders are marked assumed until real data lands.

## 4. Known deviations

| Where | Deviation | Why it stands | Follow-up |
|---|---|---|---|
| Palette | Lilac/indigo `accent` (`#6857F6`) and `deep` (`#2C18B8`) is the purple-everything default in `ai-defaults.md` | The owner chose the Lilac Dashboard template; one flat accent, no gradients | None |
| Radius | Pills (`--radius-pill`) on nav items, tags and board buttons, with 20px cards | Chosen by the template; pills limited to tags, nav, avatars, buttons | None |
| Dashboard scope | `/orders`, `/team`, `/settings` use a neutral blue palette and 6px radius, unlike the lilac pages | Fixed by the scaffold (management area has one look) | None |
| Overlays | Backdrops use `bg-black/40` and `/50`, not a token | Scaffold's `ui` kit | Add a scrim token if the palette needs it |
| Z-index | `z-[60]` mobile menu above `z-50` layers; no named scale in code | Scaffold | None |
| Contrast | `accent-ink` on `mint` is ~4.4:1 | Used only for an icon disc (graphics need 3:1) | None |
| Focus | TextField focus is a border plus 2px `accent-soft` ring (low contrast); Select button draws no focus style | Scaffold components | Strengthen the ring and add a Select focus style |
| DataTable | "Export these N" writes raw ids and status, unlike "Export all" | Accepted by TL (followups.design_pr1) | Fix in the Orders story |
| Today | "Assigned" toast never clears | Accepted by TL | Fix in the Today story |
| Orders at 390px | The "Delivered late" tag is cut off in the table | Accepted by TL | Fix in the Orders story |
| Touch targets | Pager `icon-sm` buttons and the `size-6` compact chip disc are below 44px | Dense management table | Review in the Orders story |

## 5. Change log

| Date | Change | Design PR |
|---|---|---|
| 2026-12-31 | First version, from the design under owner review | #1 |
