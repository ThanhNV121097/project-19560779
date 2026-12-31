/** What the board works out from the orders: status, lateness, the day's and the week's figures. */
export type Status = "waiting" | "assigned" | "delivered";

export interface Order {
  id: string;
  code: string;
  customer: string;
  address: string;
  items?: string;
  notes?: string;
  date: string;
  dueBy?: string;
  driverId?: string;
  /** Read-only, from the server: the driver's name. */
  driverName?: string | null;
  status?: Status;
  late?: "overdue" | "ok";
  /** Read-only, from the server: minutes past the deliver-by time of an open late order of today. */
  minutesPast?: number | null;
  updated_at?: string;
  _source?: "owner" | "assumed" | `web:${string}`;
}

export interface Account {
  id: string;
  name: string;
  email: string;
  role: "manager" | "driver";
}

export interface Rules {
  graceMinutes: number;
  dayCutoff: string;
}

export interface Clock {
  day: string;
  time: string;
}

export const DEFAULT_RULES: Rules = { graceMinutes: 10, dayCutoff: "18:00" };

export function toMinutes(time: string | undefined): number {
  const m = /^(\d{1,2}):(\d{2})$/.exec((time ?? "").trim());
  return m ? Number(m[1]) * 60 + Number(m[2]) : NaN;
}

/** The minute of its day after which an open order is late. */
export function deadline(o: Order, rules: Rules): number {
  const due = toMinutes(o.dueBy);
  if (!Number.isNaN(due)) return due + (Number(rules.graceMinutes) || 0);
  return toMinutes(rules.dayCutoff) || toMinutes(DEFAULT_RULES.dayCutoff);
}

export function statusOf(o: Order): Status {
  if (o.status === "delivered") return "delivered";
  return o.driverId ? "assigned" : "waiting";
}

/** A delivered order keeps how it arrived; an open one is late once its time has passed. */
export function isLate(o: Order, rules: Rules, now: Clock): boolean {
  if (o.status === "delivered") return o.late === "overdue";
  if (!o.date || o.date > now.day) return false;
  if (o.date < now.day) return true;
  return toMinutes(now.time) > deadline(o, rules);
}

/** Minutes past the deliver-by time, for an open late order of today; 0 otherwise. */
export function minutesOver(o: Order, rules: Rules, now: Clock): number {
  if (o.status === "delivered" || o.date !== now.day || !isLate(o, rules, now)) return 0;
  const due = toMinutes(o.dueBy);
  return toMinutes(now.time) - (Number.isNaN(due) ? deadline(o, rules) : due);
}

function flag(o: Order, rules: Rules, now: Clock): Order["late"] {
  return isLate(o, rules, now) ? "overdue" : "ok";
}

/** The order with its status and late flag brought up to date, or null when they already are. */
export function normalise(o: Order, rules: Rules, now: Clock): Order | null {
  const status = statusOf(o);
  const late = flag({ ...o, status }, rules, now);
  return status === o.status && late === o.late ? null : { ...o, status, late };
}

export function assign(o: Order, driverId: string, rules: Rules, now: Clock): Order {
  const next: Order = { ...o, driverId, status: driverId ? "assigned" : "waiting" };
  return { ...next, late: flag(next, rules, now) };
}

export function deliver(o: Order, rules: Rules, now: Clock): Order {
  return { ...o, status: "delivered", late: flag(o, rules, now) };
}

export function undoDeliver(o: Order, rules: Rules, now: Clock): Order {
  return assign({ ...o, status: "assigned" }, o.driverId ?? "", rules, now);
}

/** Earliest deadline first: the order a driver should be thinking about. */
export function byDeadline(rules: Rules) {
  return (a: Order, b: Order) => a.date.localeCompare(b.date) || deadline(a, rules) - deadline(b, rules);
}

export interface Figures {
  total: number;
  delivered: number;
  open: number;
  waiting: number;
  /** Open orders past their time. */
  lateNow: number;
  /** Everything that was or is late, delivered or not. */
  late: number;
}

export function figures(orders: readonly Order[], rules: Rules, now: Clock): Figures {
  const open = orders.filter((o) => statusOf(o) !== "delivered");
  const lateNow = open.filter((o) => isLate(o, rules, now)).length;
  return {
    total: orders.length,
    delivered: orders.length - open.length,
    open: open.length,
    waiting: open.filter((o) => !o.driverId).length,
    lateNow,
    late: lateNow + orders.filter((o) => o.status === "delivered" && o.late === "overdue").length,
  };
}

/** Share of delivered orders that arrived on time, 0–100; null when nothing is delivered. */
export function onTimeRate(orders: readonly Order[]): number | null {
  const done = orders.filter((o) => o.status === "delivered");
  if (done.length === 0) return null;
  return Math.round((100 * done.filter((o) => o.late !== "overdue").length) / done.length);
}

export function addDays(day: string, n: number): string {
  const d = new Date(`${day}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

/** The Monday of the week `day` is in. */
export function weekStart(day: string): string {
  const weekday = (new Date(`${day}T00:00:00Z`).getUTCDay() + 6) % 7;
  return addDays(day, -weekday);
}

export function inWeek(o: Order, start: string): boolean {
  return o.date >= start && o.date <= addDays(start, 6);
}

/** The last `count` days up to `until` that had orders, oldest first. */
export function workedDays(orders: readonly Order[], until: string, count: number): string[] {
  return [...new Set(orders.map((o) => o.date))].filter((d) => d && d <= until).sort().slice(-count);
}

export interface DayPoint {
  day: string;
  delivered: number;
  late: number;
}

export function series(orders: readonly Order[], days: readonly string[], rules: Rules, now: Clock): DayPoint[] {
  return days.map((day) => {
    const f = figures(orders.filter((o) => o.date === day), rules, now);
    return { day, delivered: f.delivered, late: f.late };
  });
}

export interface DriverRow extends Figures {
  id: string;
  name: string;
  onTime: number | null;
}

export function driverRows(orders: readonly Order[], accounts: readonly Account[], rules: Rules, now: Clock): DriverRow[] {
  return accounts
    .filter((a) => a.role === "driver")
    .map((a) => {
      const own = orders.filter((o) => o.driverId === a.id);
      return { id: a.id, name: a.name, onTime: onTimeRate(own), ...figures(own, rules, now) };
    });
}

/** The day the sample records were written for: the newest date among those marked as samples. */
export function sampleDay(orders: readonly Order[]): string {
  return orders.reduce((max, o) => (o._source === "assumed" && o.date > max ? o.date : max), "");
}
