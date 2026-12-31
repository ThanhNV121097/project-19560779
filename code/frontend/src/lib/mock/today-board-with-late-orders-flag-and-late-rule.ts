/**
 * Stands in for GET /v1/board/today and PUT /v1/orders/{id}. The server decides
 * `late` and `minutesPast`; this module hands them over fixed, as the API will.
 * Deleted in the backend step with src/lib/today.ts as its only importer.
 */
import type { BoardDriver, BoardOrder, TodayView } from "../today";

const TODAY = "2026-12-31";
const names: Record<string, string> = {
  "sam-whitfield": "Sam Whitfield",
  "priya-nair": "Priya Nair",
  "jonah-reyes": "Jonah Reyes",
  "aisha-bello": "Aisha Bello",
  "leo-marchetti": "Leo Marchetti",
  "nadia-kowalski": "Nadia Kowalski",
  "ben-achterberg": "Ben Achterberg",
};

type Seed = [id: string, code: string, customer: string, address: string, driverId: string | null, dueBy: string | null, status: BoardOrder["status"], late: BoardOrder["late"], minutesPast: number | null, date?: string];

const seeds: Seed[] = [
  ["ord-1198", "#1198", "Orchard House Clinic", "2 Church Walk", "ben-achterberg", "16:00", "assigned", "overdue", null, "2026-12-30"],
  ["ord-1204", "#1204", "Northgate Library", "63 Northgate", "aisha-bello", "10:15", "delivered", "overdue", null],
  ["ord-1205", "#1205", "Marlow Dental", "14 Harbour Street", "sam-whitfield", "09:30", "delivered", "ok", null],
  ["ord-1206", "#1206", "The Corner Bakery", "27 Orchard Road", "leo-marchetti", "11:00", "delivered", "ok", null],
  ["ord-1207", "#1207", "Bluebird Florist", "88 Kingsway", "ben-achterberg", "12:00", "delivered", "ok", null],
  ["ord-1208", "#1208", "Greenfield Pharmacy", "5 Station Parade", "nadia-kowalski", "15:00", "assigned", "ok", null],
  ["ord-1209", "#1209", "R. Delacroix", "Flat 2, 9 Quarry Hill", "priya-nair", "12:00", "assigned", "overdue", 80],
  ["ord-1210", "#1210", "Marlow Dental", "14 Harbour Street", "jonah-reyes", "12:45", "assigned", "overdue", 35],
  ["ord-1211", "#1211", "Kingsway Opticians", "92 Kingsway", null, "13:00", "waiting", "overdue", 20],
  ["ord-1212", "#1212", "Harbour Print Co", "Unit 7, Foundry Yard", null, null, "waiting", "ok", null],
  ["ord-1213", "#1213", "Mill Lane Vets", "Unit 3, Mill Lane", "sam-whitfield", "16:30", "assigned", "ok", null],
  ["ord-1214", "#1214", "Parkside Nursery", "41 Park Avenue", null, "17:00", "waiting", "ok", null],
  ["ord-1215", "#1215", "Copperfield Books", "19 Bridge Street", "priya-nair", "10:30", "delivered", "ok", null],
];

let orders: BoardOrder[] = seeds.map(([id, code, customer, address, driverId, dueBy, status, late, minutesPast, date]) => (
  { id, code, customer, address, driverId, driverName: driverId ? names[driverId] : null, dueBy, date: date ?? TODAY, status, late, minutesPast }
));

function drivers(): BoardDriver[] {
  return Object.entries(names).map(([id, name]) => {
    const own = orders.filter((o) => o.driverId === id).sort((a, b) => Number(a.status === "delivered") - Number(b.status === "delivered") || (a.dueBy ?? "99").localeCompare(b.dueBy ?? "99"));
    return { id, name, open: own.filter((o) => o.status !== "delivered").length, delivered: own.filter((o) => o.status === "delivered").length, orderIds: own.map((o) => o.id) };
  });
}

function view(): TodayView {
  const open = orders.filter((o) => o.status !== "delivered");
  return {
    today: TODAY,
    weekStart: "2026-12-28",
    orders,
    figures: {
      total: orders.length,
      delivered: orders.length - open.length,
      open: open.length,
      assigned: open.filter((o) => o.driverId).length,
      noDriver: open.filter((o) => !o.driverId).length,
      lateNow: open.filter((o) => o.late === "overdue").length,
    },
    drivers: drivers(),
    lineChart: [
      ["2026-12-21", 6, 1], ["2026-12-22", 7, 0], ["2026-12-23", 8, 2], ["2026-12-24", 9, 3], ["2026-12-28", 7, 1],
      ["2026-12-29", 8, 2], ["2026-12-30", 6, 1], [TODAY, 4, 4],
    ].map(([date, delivered, late]) => ({ date: String(date), delivered: Number(delivered), late: Number(late) })),
    weekChart: [["2026-12-28", 7, 1], ["2026-12-29", 8, 2], ["2026-12-30", 6, 1], [TODAY, 4, 4]]
      .map(([date, delivered, late]) => ({ date: String(date), delivered: Number(delivered), late: Number(late) })),
    onTimeRate: 75,
  };
}

export async function fetchToday(): Promise<TodayView> {
  return view();
}

/** An order with no matching driver is refused, as the server refuses a driver that does not exist. */
export async function assignOrder(id: string, driverId: string): Promise<TodayView> {
  if (!names[driverId] || !orders.some((o) => o.id === id)) throw new Error("refused");
  orders = orders.map((o) => (o.id === id ? { ...o, driverId, driverName: names[driverId], status: "assigned" } : o));
  return view();
}
