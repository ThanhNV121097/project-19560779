/**
 * A stand-in for the backend in the tests: the data layer asks the API for
 * every record, so a test that draws a screen answers its requests here —
 * paging, repeated and ranged filters, search and sort, and the three writes —
 * with a small sample team and board instead of a server.
 */
import { vi } from "vitest";

export function json(status: number, body?: unknown): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json; charset=utf-8" },
  });
}

type Handler = (url: URL, init: RequestInit) => Response | Promise<Response>;

/** Replaces fetch for the test; unstub with vi.unstubAllGlobals(). */
export function stubFetch(handler: Handler) {
  const fetchStub = vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) =>
    handler(new URL(String(input), "http://localhost"), init));
  vi.stubGlobal("fetch", fetchStub);
  return fetchStub;
}

type Rec = Record<string, unknown>;

const DRIVERS = ["sam-whitfield", "priya-nair", "jonah-reyes", "aisha-bello", "leo-marchetti", "nadia-kowalski", "ben-achterberg"];

const ACCOUNTS: Rec[] = [
  { id: "mira-okafor", name: "Mira Okafor", email: "mira@example.com", role: "manager" },
  ...DRIVERS.map((id) => {
    const name = id.split("-").map((w) => w[0].toUpperCase() + w.slice(1)).join(" ");
    return { id, name, email: `${id.split("-")[0]}@example.com`, role: "driver" };
  }),
].map((a) => ({ ...a, updated_at: "2026-12-20T09:00:00+00:00", _source: "assumed" }));

/** [code number, customer, address, items, due by, driver, status, late]. */
const TODAY: [number, string, string, string, string, string, string, string][] = [
  [1201, "Bluebird Florist", "88 Kingsway", "4 boxes, keep upright", "09:30", "sam-whitfield", "delivered", "ok"],
  [1202, "Greenfield Pharmacy", "5 Station Parade", "2 bags", "09:45", "priya-nair", "delivered", "ok"],
  [1203, "The Corner Bakery", "27 Orchard Road", "3 boxes", "10:00", "jonah-reyes", "delivered", "ok"],
  [1204, "Northgate Library", "63 Northgate", "2 boxes", "10:15", "aisha-bello", "delivered", "overdue"],
  [1205, "Harbour Print Co", "Unit 7, Foundry Yard", "1 envelope", "10:30", "leo-marchetti", "delivered", "ok"],
  [1206, "Orchard House Clinic", "2 Church Walk", "1 box, fragile", "11:00", "nadia-kowalski", "delivered", "ok"],
  [1207, "Parkside Nursery", "41 Park Avenue", "2 boxes", "11:15", "ben-achterberg", "delivered", "ok"],
  [1208, "Copperfield Books", "19 Bridge Street", "3 bags", "11:45", "sam-whitfield", "delivered", "ok"],
  [1209, "R. Delacroix", "Flat 2, 9 Quarry Hill", "1 parcel", "12:00", "priya-nair", "assigned", "overdue"],
  [1210, "Marlow Dental", "14 Harbour Street", "2 boxes", "12:45", "jonah-reyes", "assigned", "overdue"],
  [1211, "Kingsway Opticians", "92 Kingsway", "1 box, fragile", "13:00", "", "waiting", "overdue"],
  [1212, "J. Okonkwo", "8 Willow Close", "1 parcel", "13:30", "aisha-bello", "assigned", "ok"],
  [1213, "Brightwell Studios", "Unit 2, Foundry Yard", "3 boxes", "14:00", "leo-marchetti", "assigned", "ok"],
  [1214, "Ash & Oak Joinery", "11 Sawmill Lane", "2 boxes", "14:30", "", "waiting", "ok"],
  [1215, "S. Whitaker", "120 High Street", "1 envelope", "15:00", "nadia-kowalski", "assigned", "ok"],
  [1216, "The Allotment Shop", "33 Market Square", "4 bags", "15:30", "ben-achterberg", "assigned", "ok"],
  [1217, "Mill Lane Vets", "Unit 3, Mill Lane", "2 boxes", "16:00", "sam-whitfield", "assigned", "ok"],
  [1218, "L. Fernandez", "25 Juniper Court", "1 parcel", "17:00", "", "waiting", "ok"],
  [1219, "M. Tanaka", "7 Elm Row", "2 bags", "15:45", "priya-nair", "assigned", "ok"],
  [1220, "D. Novak", "4 Priory Gardens", "1 box", "16:30", "priya-nair", "assigned", "ok"],
];

function sampleOrders(): Rec[] {
  const history: Rec[] = [];
  for (let day = 21; day <= 30; day += 1) {
    for (let k = 0; k < 4; k += 1) {
      const n = history.length;
      history.push({
        id: `ord-${1121 + n}`, code: `#${1121 + n}`, customer: "The Corner Bakery", address: "27 Orchard Road",
        items: "2 boxes", date: `2026-12-${day}`, dueBy: `${9 + k}:00`.padStart(5, "0"), driverId: DRIVERS[n % 7],
        status: "delivered", late: n % 5 === 3 ? "overdue" : "ok", updated_at: `2026-12-${day}T17:00:00+00:00`,
      });
    }
  }
  const today = TODAY.map(([code, customer, address, items, dueBy, driverId, status, late]) => ({
    id: `ord-${code}`, code: `#${code}`, customer, address, items, date: "2026-12-31", dueBy, driverId, status, late,
    updated_at: "2026-12-31T08:10:00+00:00",
    ...(code === 1209 ? { notes: "Ring the side bell; the front one is broken." } : {}),
  }));
  return [...history, ...today].map((o) => ({ ...o, _source: "assumed" }));
}

const fold = (v: unknown) => String(v ?? "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
const RESERVED = new Set(["page", "limit", "sort", "q", "search"]);

function matching(rows: Rec[], params: URLSearchParams): Rec[] {
  let out = rows;
  for (const key of new Set(params.keys())) {
    if (RESERVED.has(key)) continue;
    const values = params.getAll(key);
    if (key.endsWith("_from")) out = out.filter((r) => String(r[key.slice(0, -5)] ?? "") >= values[0]);
    else if (key.endsWith("_to")) out = out.filter((r) => String(r[key.slice(0, -3)] ?? "") <= values[0]);
    else out = out.filter((r) => values.includes(String(r[key] ?? "")));
  }
  const q = fold(params.get("q")).trim();
  if (!q) return out;
  const fields = params.get("search")?.split(",");
  return out.filter((r) =>
    (fields ?? Object.keys(r).filter((k) => typeof r[k] === "string")).some((f) => fold(r[f]).includes(q)));
}

function ordered(rows: Rec[], sort: string | null): Rec[] {
  if (!sort) return rows;
  const field = sort.replace(/^-/, "");
  const out = [...rows].sort((a, b) => String(a[field] ?? "").localeCompare(String(b[field] ?? ""), undefined, { numeric: true }));
  return sort.startsWith("-") ? out.reverse() : out;
}

const TODAY_DATE = "2026-12-31";

/** What GET /v1/board/today answers for the sample rows: the shape of the contract, the flag as the row has it. */
function todayView(db: Record<string, Rec[]>): Rec {
  const names = new Map(db.accounts.map((a) => [a.id, a.name]));
  const listed = db.orders
    .filter((o) => (o.status !== "delivered" && String(o.date) <= TODAY_DATE) || (o.status === "delivered" && o.date === TODAY_DATE))
    .map((o) => ({
      id: o.id, code: o.code, customer: o.customer, address: o.address, driverId: o.driverId || null,
      driverName: o.driverId ? names.get(o.driverId) ?? null : null, dueBy: o.dueBy ?? null, date: o.date,
      status: o.status, late: o.late, minutesPast: null,
    }));
  const open = listed.filter((o) => o.status !== "delivered");
  const days = new Map<string, { delivered: number; late: number }>();
  for (const o of db.orders.filter((r) => String(r.date) <= TODAY_DATE)) {
    const day = days.get(String(o.date)) ?? { delivered: 0, late: 0 };
    if (o.status === "delivered") day.delivered += 1;
    if (o.late === "overdue") day.late += 1;
    days.set(String(o.date), day);
  }
  const line = [...days.entries()].sort(([a], [b]) => a.localeCompare(b)).slice(-9).map(([date, v]) => ({ date, ...v }));
  return {
    today: TODAY_DATE,
    weekStart: "2026-12-28",
    orders: listed,
    figures: {
      total: listed.length, delivered: listed.length - open.length, open: open.length,
      assigned: open.filter((o) => o.driverId).length, noDriver: open.filter((o) => !o.driverId).length,
      lateNow: open.filter((o) => o.late === "overdue").length,
    },
    drivers: db.accounts.filter((a) => a.role === "driver").map((a) => {
      const own = listed.filter((o) => o.driverId === a.id).sort((x, y) => Number(x.status === "delivered") - Number(y.status === "delivered"));
      return {
        id: a.id, name: a.name, open: own.filter((o) => o.status !== "delivered").length,
        delivered: own.filter((o) => o.status === "delivered").length, orderIds: own.map((o) => o.id),
      };
    }),
    lineChart: line,
    weekChart: line.filter((d) => d.date >= "2026-12-28"),
    onTimeRate: 75,
  };
}

/** Answers /api/v1/<accounts|orders|settings> and /board/today from a fresh sample team and board. */
export function serveSampleBoard() {
  const db: Record<string, Rec[]> = {
    accounts: ACCOUNTS.map((a) => ({ ...a })),
    orders: sampleOrders(),
    settings: [{ id: "rules", graceMinutes: 10, dayCutoff: "18:00", orderIntake: "Typed in by the manager" }],
  };
  let added = 0;
  return stubFetch((url, init) => {
    const [name, id] = url.pathname.replace(/^\/api\/v1\//, "").split("/");
    if (name === "board") return json(200, todayView(db));
    const rows = db[name];
    if (!rows) return json(404, { error: { code: "NOT_FOUND", message: "Not found." } });
    const method = init.method ?? "GET";
    const at = rows.findIndex((r) => r.id === id);
    if (method === "GET" && id) return at < 0 ? json(404, { error: { code: "NOT_FOUND", message: "Not found." } }) : json(200, rows[at]);
    if (method === "GET") {
      const all = ordered(matching(rows, url.searchParams), url.searchParams.get("sort"));
      const limit = Math.min(Number(url.searchParams.get("limit") ?? 20), 100);
      const page = Number(url.searchParams.get("page") ?? 1);
      return json(200, { items: all.slice((page - 1) * limit, page * limit), total: all.length, page, limit });
    }
    const body = JSON.parse(String(init.body ?? "{}")) as Rec;
    if (method === "DELETE") {
      db[name] = rows.filter((r) => r.id !== id);
      return json(204);
    }
    const saved: Rec = { ...(at >= 0 ? rows[at] : { id: `${name}-new-${(added += 1)}` }), ...body, updated_at: "2026-12-31T12:00:00+00:00" };
    // The server decides the status: a driver given to an open order makes it assigned.
    if (name === "orders" && body.driverId && saved.status !== "delivered") saved.status = "assigned";
    db[name] = at >= 0 ? rows.map((r, i) => (i === at ? saved : r)) : [...rows, saved];
    return json(at >= 0 ? 200 : 201, saved);
  });
}
