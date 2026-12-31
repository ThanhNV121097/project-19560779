/**
 * The Report screen's one way to the server: GET /v1/reports/weekly. The server
 * counts the week and decides what is late; the file is built here from the
 * same answer, so it equals the screen by construction.
 */
import { useEffect, useState } from "react";
import { toCsv } from "../components/DataTable";
import { saveCsv } from "./download";
import { request } from "./site-data-from-the-database";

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

interface Loaded {
  byWeek: Partial<Record<Week, WeeklyReport>>;
  latest?: WeeklyReport;
  failedWeek?: Week;
}

/**
 * The report of `week`, read on mount and whenever the week changes; a slower answer for the
 * other week is cancelled. `report` is undefined while the week loads. When a read fails the
 * figures already on screen stay (nothing is zeroed) and `failed` is true.
 */
export function useWeeklyReport(week: Week): { report: WeeklyReport | undefined; failed: boolean } {
  const [state, setState] = useState<Loaded>({ byWeek: {} });

  useEffect(() => {
    const controller = new AbortController();
    request<WeeklyReport>("GET", `reports/weekly?week=${week}`, { signal: controller.signal })
      .then((report) => setState((s) => ({ byWeek: { ...s.byWeek, [week]: report }, latest: report })))
      .catch(() => {
        if (!controller.signal.aborted) setState((s) => ({ ...s, failedWeek: week }));
      });
    return () => controller.abort();
  }, [week]);

  const failed = state.failedWeek === week && !state.byWeek[week];
  return { report: state.byWeek[week] ?? (failed ? state.latest : undefined), failed };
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
