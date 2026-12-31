# Brief coverage

Every line of the owner's form, quoted as the brief writes it, and the requirements that meet it.

## WHAT IT MUST DO

| Brief line | Requirement ids |
|---|---|
| sign-up and sign-in, with each user's own account | AUTH-001, AUTH-002, AUTH-003, AUTH-004, DATA-004 |
| a dashboard: figures and charts at a glance | BOARD-002, BOARD-003, REP-001, REP-002, SITE-002 |
| tables of records to search, filter, add to, edit and export | ORD-001, ORD-002, ORD-003, ORD-004, ORD-006, DATA-002, AUTH-005, REP-002, REP-003 |
| Driver view of own orders (in the owner's words) | ORD-008, ORD-011, DATA-004 |
| Assign orders to drivers (in the owner's words) | ORD-005, ORD-003, ORD-004, BOARD-004 |
| Mark order delivered (in the owner's words) | ORD-009, ORD-010, ORD-007, ORD-011 |
| Late orders flag (in the owner's words) | BOARD-001, BOARD-002, BOARD-003, BOARD-005, ORD-001 |
| Manager and driver roles (in the owner's words) | AUTH-004, AUTH-005, AUTH-001, SITE-003, DATA-003 |

## WHAT THE FEATURES NEED

The brief has no line under this heading: none of the chosen features calls a service that needs the owner's key or account. Nothing is marked AFTER LAUNCH.

## HOW CUSTOMERS GET IN TOUCH

The brief has no line under this heading. The product is an internal tool; it has no message form, phone number or Zalo link, and the floating call/Zalo dock renders nothing while those details are empty (SITE-003, AC-11).

## Offered to the owner and left out

Not built, as the owner decided, and not treated as gaps: a manager-only admin area to create driver logins and see availability; photo or signature proof with a recorded delivery audit; a way for a driver to call or message the manager.

The owner's brief questions are answered in the SRS files as decisions with defaults: what makes an order late (BOARD-001), where orders come from (ORD module scope), what the weekly report shows (REP-001), signal and proof (ORD §7).
