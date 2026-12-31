import { useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { formatDate } from "../lib/format";
import { exportWeekly, useWeeklyReport, type Week, type WeeklyReport } from "../lib/mock/weekly-report-totals-charts-and-export";
import { useTableQuery } from "../lib/table";
import { usePageMeta } from "../seo";
import Avatar from "../components/Avatar";
import DataTable, { type Column } from "../components/DataTable";
import DeepCard from "../components/DeepCard";
import Gauge from "../components/Gauge";
import Icon from "../components/Icon";
import LineChart from "../components/LineChart";
import NoticeChip from "../components/NoticeChip";
import TableFilters, { SearchBox } from "../components/TableFilters";
import { useIsMobile } from "../hooks/use-mobile";

interface Row {
  id: string;
  name: string;
  orders: number;
  delivered: number;
  late: number;
  onTimeRate: number | null;
}

const NONE = "no-driver";

function rowsOf(report: WeeklyReport, noDriverName: string, q: string, sort: string): Row[] {
  const key = sort.replace(/^-/, "") as keyof Row;
  const way = sort.startsWith("-") ? -1 : 1;
  const value = (r: Row) => r[key] ?? -1;
  const drivers = report.drivers
    .map((d) => ({ id: d.driverId, name: d.name, orders: d.orders, delivered: d.delivered, late: d.late, onTimeRate: d.onTimeRate }))
    .filter((r) => r.name.toLowerCase().includes(q.toLowerCase()))
    .sort((a, b) => way * (typeof value(a) === "string" ? String(value(a)).localeCompare(String(value(b))) : Number(value(a)) - Number(value(b))));
  const loose = report.noDriver;
  // The orders nobody has are always the last row, whatever the order.
  return loose && noDriverName.toLowerCase().includes(q.toLowerCase())
    ? [...drivers, { id: NONE, name: noDriverName, orders: loose.orders, delivered: loose.delivered, late: loose.late, onTimeRate: null }]
    : drivers;
}

/** The week in figures, driver by driver, and the file the manager takes away. */
export default function Report({ initial }: { initial?: WeeklyReport }) {
  usePageMeta("pages.report.title", "pages.report.description");
  const words = useContent<Record<string, string>>("pages.report");
  const t = useTableQuery({ size: 20, sort: "-delivered" });
  const [done, setDone] = useState("");
  // A phone has no room for five columns; a tablet has.
  const phone = useIsMobile();
  const [params, setParams] = useSearchParams();
  const week: Week = params.get("week") === "last" ? "last" : "this";
  const live = useWeeklyReport(week);
  const report = live ?? (initial?.week === week ? initial : undefined);
  const rows = report ? rowsOf(report, words.noDriver, t.q, t.sort) : [];

  function exportWeek() {
    if (!report) return;
    const labels = { name: words.name, orders: words.total, delivered: words.delivered, late: words.late, onTime: words.onTime, noDriver: words.noDriver, all: words.all };
    setDone(`${exportWeekly(report, labels)} ${words.downloaded}`);
  }

  // A pushed entry, not a replaced one, so Back returns to the week chosen before.
  function choose(next: Week) {
    const query = new URLSearchParams(params);
    if (next === "last") query.set("week", "last");
    else query.delete("week");
    setParams(query);
    setDone("");
  }

  const columns: Column<Row>[] = [
    { key: "name", label: words.name, sortable: true, render: (r) => (
      <span className="flex items-center gap-3 font-medium">
        <Avatar name={r.name} />
        {r.id === NONE ? <span className="min-w-0">{r.name}</span> : <Link to={`/orders?driverId=${r.id}`} className="min-w-0 hover:text-accent">{r.name}</Link>}
      </span>
    ) },
    { key: "orders", label: words.total, sortable: true, align: "right", secondary: phone, render: (r) => r.orders },
    { key: "delivered", label: words.delivered, sortable: true, align: "right", render: (r) => r.delivered },
    { key: "late", label: words.late, sortable: true, align: "right", render: (r) => r.late },
    { key: "onTimeRate", label: words.onTime, sortable: true, align: "right", secondary: phone, render: (r) => (r.onTimeRate === null ? "—" : `${r.onTimeRate}%`) },
  ];

  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;
  const pill = (on: boolean) => `inline-flex items-center gap-2 rounded-full px-4 py-2 text-sm font-medium focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${on ? "bg-accent text-accent-ink" : "text-ink-soft hover:text-ink"}`;

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <T k="pages.report.heading" as="h1" className="text-[length:var(--size-h1)] leading-tight" />
          {report && <p className="mt-3 text-sm text-ink-soft">{formatDate(report.from, "medium")} {words.to} {formatDate(report.to, "medium")}</p>}
        </div>
        <div className="flex gap-1 rounded-full border border-line bg-surface p-1">
          {(["this", "last"] as const).map((w) => (
            <button key={w} type="button" aria-pressed={week === w} onClick={() => choose(w)} className={pill(week === w)}>
              <Icon name="date" size={15} />
              <T k={w === "last" ? "pages.report.lastWeek" : "pages.report.thisWeek"} />
            </button>
          ))}
        </div>
      </header>

      {report && (
        <>
          <div className="grid gap-3 sm:grid-cols-3">
            <NoticeChip tone="lilac" icon="orders" title={<T k="pages.report.total" />} line={<>{count(report.totals.orders)} <T k="pages.report.inWeek" /></>} />
            <NoticeChip tone="mint" icon="done" title={<T k="pages.report.delivered" />} line={<>{count(report.totals.delivered)} <T k="pages.report.inWeek" /></>} />
            <NoticeChip tone="sun" icon="alert" title={<T k="pages.report.late" />} line={<>{count(report.totals.late)} <T k="pages.report.inWeek" /></>} />
          </div>

          <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_17rem]">
            <section className="rounded bg-surface p-5 shadow-soft">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                <T k="pages.report.chart" as="h2" className="text-base font-semibold leading-tight" />
                <span className="flex gap-4 text-[length:var(--size-small)] text-ink-soft">
                  <span className="flex items-center gap-1.5"><i className="size-2.5 rounded-sm bg-accent" /><T k="chart.delivered" /></span>
                  <span className="flex items-center gap-1.5"><i className="size-2.5 rounded-sm bg-sun" /><T k="chart.late" /></span>
                </span>
              </div>
              <LineChart points={report.days.map((d) => ({ day: d.date, delivered: d.delivered, late: d.late }))} />
            </section>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
              <section className="flex flex-col items-center rounded bg-surface p-5 text-center shadow-soft">
                <Gauge value={report.onTimeRate} label={words.onTime} className="w-36" />
                <p className="mt-1 font-display text-2xl font-semibold leading-none">{count(report.onTimeRate ?? 0)}%</p>
                <T k="pages.report.onTime" as="p" className="mt-1 text-[length:var(--size-small)] text-ink-soft" />
              </section>
              <DeepCard title={<T k="pages.report.exportTitle" />} line={<T k="pages.report.exportLine" />}>
                <button type="button" data-testid="export-report" data-magnetic="" onClick={exportWeek}
                  className="mt-4 inline-flex items-center gap-2 whitespace-nowrap rounded-full bg-surface px-5 py-2.5 text-sm font-semibold text-deep focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-surface">
                  <Icon name="download" size={16} />
                  <T k="pages.report.export" />
                </button>
                {done && <p role="status" data-testid="export-done" className="mt-3 break-words text-[length:var(--size-small)]">{done}</p>}
              </DeepCard>
            </div>
          </div>
        </>
      )}

      <section className="mt-4 flex flex-col gap-3">
        <T k="pages.report.byDriver" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
        <TableFilters onClear={t.q ? () => t.setQ("") : undefined}>
          <SearchBox value={t.q} onChange={t.setQ} placeholder={words.search} />
        </TableFilters>
        <DataTable<Row> columns={columns} rows={rows} rowKey={(r) => r.id} total={rows.length} page={1} pages={1} size={t.size}
          sort={t.sort} onSort={t.toggleSort} onPage={t.setPage} caption={words.byDriver} export={false} loading={!report} empty={words.empty} />
      </section>
    </div>
  );
}
