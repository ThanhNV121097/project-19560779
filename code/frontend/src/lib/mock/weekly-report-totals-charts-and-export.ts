/** MOCK — deleted when GET /v1/reports/weekly lands. Answers in the shape of docs/architecture/services.md §3.24. */
import { toCsv } from "../../components/DataTable";
import { useBoard } from "../board";
import { saveCsv } from "../download";
import { addDays, figures, inWeek, onTimeRate, series, weekStart, workedDays } from "../orders";

export type Week = "this" | "last";

export interface WeeklyReport {
  week: Week;
  from: string;
  to: string;
  countedThrough: string;
  totals: { orders: number; delivered: number; late: number };
  onTimeRate: number | null;
  days: { date: string; delivered: number; late: number }[];
  drivers: { driverId: string; name: string; orders: number; delivered: number; late: number; onTimeRate: number | null }[];
  noDriver: { orders: number; delivered: number; late: number } | null;
}

export interface ReportLabels {
  name: string;
  orders: string;
  delivered: string;
  late: string;
  onTime: string;
  noDriver: string;
  all: string;
}

export function useWeeklyReport(week: Week): WeeklyReport | undefined {
  const { orders, accounts, rules, now, loading } = useBoard();
  if (loading) return undefined;
  const from = addDays(weekStart(now.day), week === "last" ? -7 : 0);
  const to = addDays(from, 6);
  const countedThrough = week === "last" ? to : now.day;
  const own = orders.filter((o) => inWeek(o, from) && o.date <= countedThrough);
  const total = figures(own, rules, now);
  const loose = own.filter((o) => !o.driverId);
  return {
    week,
    from,
    to,
    countedThrough,
    totals: { orders: total.total, delivered: total.delivered, late: total.late },
    onTimeRate: onTimeRate(own),
    days: series(own, workedDays(own, countedThrough, 7), rules, now).map((p) => ({ date: p.day, delivered: p.delivered, late: p.late })),
    drivers: accounts
      .filter((a) => a.role === "driver")
      .sort((a, b) => a.name.localeCompare(b.name))
      .map((a) => {
        const mine = own.filter((o) => o.driverId === a.id);
        const f = figures(mine, rules, now);
        return { driverId: a.id, name: a.name, orders: f.total, delivered: f.delivered, late: f.late, onTimeRate: onTimeRate(mine) };
      }),
    noDriver: loose.length ? { orders: loose.length, delivered: 0, late: figures(loose, rules, now).late } : null,
  };
}

/** Downloads the whole week — every driver, the no-driver row and the total — and returns the file's name. */
export function exportWeekly(report: WeeklyReport, labels: ReportLabels): string {
  const rows = [
    ...report.drivers.map((d) => ({ name: d.name, orders: d.orders, delivered: d.delivered, late: d.late, onTime: d.onTimeRate ?? "" })),
    ...(report.noDriver ? [{ name: labels.noDriver, ...report.noDriver, onTime: "" }] : []),
    { name: labels.all, ...report.totals, onTime: report.onTimeRate ?? "" },
  ];
  const columns = (["name", "orders", "delivered", "late", "onTime"] as const).map((key) => ({ key, label: labels[key] }));
  const file = `weekly-report-${report.from}`;
  saveCsv(file, toCsv(columns, rows));
  return `${file}.csv`;
}
