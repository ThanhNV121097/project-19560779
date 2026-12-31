import { useState } from "react";
import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { useBoard } from "../lib/board";
import { saveCsv } from "../lib/download";
import { formatDate } from "../lib/format";
import { addDays, driverRows, figures, inWeek, onTimeRate, series, weekStart, workedDays, type DriverRow } from "../lib/orders";
import { useTableQuery } from "../lib/table";
import { usePageMeta } from "../seo";
import Avatar from "../components/Avatar";
import DataTable, { toCsv, type Column } from "../components/DataTable";
import DeepCard from "../components/DeepCard";
import Gauge from "../components/Gauge";
import Icon from "../components/Icon";
import LineChart from "../components/LineChart";
import NoticeChip from "../components/NoticeChip";
import TableFilters, { SearchBox } from "../components/TableFilters";
import { useIsMobile } from "../hooks/use-mobile";

const FIELDS = ["name", "total", "delivered", "late", "onTime"] as const;

/** The week in figures, driver by driver, and the file the manager takes away. */
export default function Report() {
  usePageMeta("pages.report.title", "pages.report.description");
  const { orders, accounts, rules, now } = useBoard();
  const words = useContent<Record<string, string>>("pages.report");
  const t = useTableQuery({ size: 20, sort: "-delivered" });
  const [done, setDone] = useState("");
  // A phone has no room for five columns; a tablet has.
  const phone = useIsMobile();
  const last = t.get("week") === "last";
  const start = addDays(weekStart(now.day), last ? -7 : 0);
  const week = orders.filter((o) => inWeek(o, start) && o.date <= now.day);
  const total = figures(week, rules, now);
  const onTime = onTimeRate(week);

  const all = driverRows(week, accounts, rules, now);
  const key = t.sort.replace(/^-/, "") as keyof DriverRow;
  const way = t.sort.startsWith("-") ? -1 : 1;
  const rows = all
    .filter((r) => r.name.toLowerCase().includes(t.q.toLowerCase()))
    .sort((a, b) => way * (typeof a[key] === "string" ? String(a[key]).localeCompare(String(b[key])) : Number(a[key]) - Number(b[key])));

  // The file holds every driver, whatever is typed in the search box, and a total.
  function exportWeek() {
    const loose = week.filter((o) => !o.driverId);
    const file = [
      ...all.map((r) => ({ name: r.name, total: r.total, delivered: r.delivered, late: r.late, onTime: r.onTime ?? "" })),
      ...(loose.length ? [{ name: words.noDriver, total: loose.length, delivered: 0, late: figures(loose, rules, now).late, onTime: "" }] : []),
      { name: words.all, total: total.total, delivered: total.delivered, late: total.late, onTime: onTime ?? "" },
    ];
    const name = `weekly-report-${start}`;
    saveCsv(name, toCsv(FIELDS.map((f) => ({ key: f, label: words[f] })), file));
    setDone(`${name}.csv ${words.downloaded}`);
  }

  const columns: Column<DriverRow>[] = [
    { key: "name", label: words.name, sortable: true, render: (r) => (
      <Link to={`/orders?driverId=${r.id}`} className="flex items-center gap-3 font-medium hover:text-accent">
        <Avatar name={r.name} />
        <span className="min-w-0">{r.name}</span>
      </Link>
    ) },
    { key: "total", label: words.total, sortable: true, align: "right", secondary: phone, render: (r) => r.total },
    { key: "delivered", label: words.delivered, sortable: true, align: "right", render: (r) => r.delivered },
    { key: "late", label: words.late, sortable: true, align: "right", render: (r) => r.late },
    { key: "onTime", label: words.onTime, sortable: true, align: "right", secondary: phone, render: (r) => (r.onTime === null ? "—" : `${r.onTime}%`) },
  ];

  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;
  const pill = (on: boolean) => `inline-flex items-center gap-2 rounded-full px-4 py-2 text-sm font-medium ${on ? "bg-accent text-accent-ink" : "text-ink-soft hover:text-ink"}`;

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <T k="pages.report.heading" as="h1" className="text-[length:var(--size-h1)] leading-tight" />
          <p className="mt-3 text-sm text-ink-soft">{formatDate(start, "medium")} {words.to} {formatDate(addDays(start, 6), "medium")}</p>
        </div>
        <div className="flex gap-1 rounded-full border border-line bg-surface p-1">
          {[false, true].map((back) => (
            <button key={String(back)} type="button" aria-pressed={last === back} onClick={() => { t.set("week", back ? "last" : ""); setDone(""); }} className={pill(last === back)}>
              <Icon name="date" size={15} />
              <T k={back ? "pages.report.lastWeek" : "pages.report.thisWeek"} />
            </button>
          ))}
        </div>
      </header>

      <div className="grid gap-3 sm:grid-cols-3">
        <NoticeChip tone="lilac" icon="orders" title={<T k="pages.report.total" />} line={<>{count(total.total)} <T k="pages.report.inWeek" /></>} />
        <NoticeChip tone="mint" icon="done" title={<T k="pages.report.delivered" />} line={<>{count(total.delivered)} <T k="pages.report.inWeek" /></>} />
        <NoticeChip tone="sun" icon="alert" title={<T k="pages.report.late" />} line={<>{count(total.late)} <T k="pages.report.inWeek" /></>} />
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
          <LineChart points={series(week, workedDays(week, now.day, 7), rules, now)} />
        </section>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
          <section className="flex flex-col items-center rounded bg-surface p-5 text-center shadow-soft">
            <Gauge value={onTime} label={words.onTime} className="w-36" />
            <p className="mt-1 font-display text-2xl font-semibold leading-none">{count(onTime ?? 0)}%</p>
            <T k="pages.report.onTime" as="p" className="mt-1 text-[length:var(--size-small)] text-ink-soft" />
          </section>
          <DeepCard title={<T k="pages.report.exportTitle" />} line={<T k="pages.report.exportLine" />}>
            <button type="button" data-testid="export-report" data-magnetic="" onClick={exportWeek}
              className="mt-4 inline-flex items-center gap-2 whitespace-nowrap rounded-full bg-surface px-5 py-2.5 text-sm font-semibold text-deep">
              <Icon name="download" size={16} />
              <T k="pages.report.export" />
            </button>
            {done && <p role="status" data-testid="export-done" className="mt-3 break-words text-[length:var(--size-small)]">{done}</p>}
          </DeepCard>
        </div>
      </div>

      <section className="mt-4 flex flex-col gap-3">
        <T k="pages.report.byDriver" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
        <TableFilters onClear={t.q ? () => t.setQ("") : undefined}>
          <SearchBox value={t.q} onChange={t.setQ} placeholder={words.search} />
        </TableFilters>
        <DataTable<DriverRow> columns={columns} rows={rows} rowKey={(r) => r.id} total={rows.length} page={1} pages={1} size={t.size}
          sort={t.sort} onSort={t.toggleSort} onPage={t.setPage} caption={words.byDriver} export={false} empty={words.empty} />
      </section>
    </div>
  );
}
