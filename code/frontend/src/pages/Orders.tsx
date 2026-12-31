import { useState } from "react";
import { useContent } from "../editable";
import { useCollection, type Row } from "../data";
import { useBoard } from "../lib/board";
import { saveCsv } from "../lib/download";
import { businessNow, formatDate } from "../lib/format";
import { useAdminNav } from "../lib/nav";
import { EXPORTED, exportRows } from "../lib/orderExport";
import { nextOrderCode } from "../lib/orderWrites";
import { addDays, type Order } from "../lib/orders";
import { useTableQuery } from "../lib/table";
import { usePageMeta } from "../seo";
import { Button, Empty, Notice, RowMenu } from "../components/admin";
import DashboardLayout from "../components/DashboardLayout";
import DataTable, { toCsv, type Column } from "../components/DataTable";
import EditOrderDialog from "../components/EditOrderDialog";
import Logo from "../components/Logo";
import NewOrderDialog from "../components/NewOrderDialog";
import OrderBadge from "../components/OrderBadge";
import TableFilters, { FilterSelect, SearchBox } from "../components/TableFilters";

const SEARCHED = ["code", "customer", "address"];

/** Every order: search, filter, open, edit, add and export. */
export default function Orders() {
  usePageMeta("pages.orders.title", "pages.orders.description");
  const words = useContent<Record<string, string>>("pages.orders");
  const status = useContent<Record<string, string>>("status");
  const nav = useAdminNav();
  const { orders, accounts, rules, now } = useBoard();
  const t = useTableQuery({ size: 20, sort: "-date" });
  // The preview code while the new-order dialog is open; null while it is shut.
  const [adding, setAdding] = useState<string | null>(null);
  const [editing, setEditing] = useState<Order | null>(null);
  const [note, setNote] = useState("");
  const drivers = accounts.filter((a) => a.role === "driver");
  const driverName = (id: unknown) => accounts.find((a) => a.id === id)?.name ?? "";
  // Every day that has orders, newest first: a month of them is as far as a list stays usable.
  const dayNames: Record<string, string> = { [now.day]: words.today, [addDays(now.day, -1)]: words.yesterday };
  const days = [...new Set([...Object.keys(dayNames), ...orders.map((o) => o.date)])].filter(Boolean).sort().reverse().slice(0, 31);

  const where = {
    status: t.get("status"), late: t.get("late"), driverId: t.get("driverId"),
    date: t.get("date"), deliveredOn: t.get("deliveredOn"),
  };
  const shown = useCollection<Order>("orders", { page: t.page, pageSize: t.size, sort: t.sort, q: t.q, search: SEARCHED, where });
  // "Export all" takes every order the filters match, not only the page on screen.
  const matching = useCollection<Order>("orders", { pageSize: 5000, sort: t.sort, q: t.q, search: SEARCHED, where });

  function download(list: readonly Order[]) {
    const rows = exportRows(list, accounts, words, status, rules, now);
    saveCsv(`orders-${businessNow().day}`, toCsv(EXPORTED.map((key) => ({ key, label: words[key] })), rows));
    setNote(`${rows.length} ${words.exported}`);
  }

  const columns: Column<Row>[] = [
    {
      key: "code", label: words.code, sortable: true,
      // Below 1024px the Status column is hidden, so the tag sits under the code, whole.
      render: (r) => (
        <span className="flex flex-col items-start gap-1">
          <span className="tabular-nums">{String(r.code)}</span>
          <span className="lg:hidden"><OrderBadge order={r as unknown as Order} rules={rules} now={now} /></span>
        </span>
      ),
    },
    { key: "customer", label: words.customer, sortable: true },
    { key: "driverId", label: words.driver, sortable: true, secondary: true, render: (r) => driverName(r.driverId) || <span className="text-ink-soft">{words.noDriver}</span> },
    { key: "status", label: words.status, sortable: true, secondary: true, render: (r) => <OrderBadge order={r as unknown as Order} rules={rules} now={now} /> },
    { key: "dueBy", label: words.dueBy, secondary: true, render: (r) => String(r.dueBy || words.anyTime) },
    { key: "date", label: words.date, sortable: true, secondary: true, render: (r) => formatDate(String(r.date), "medium") },
  ];

  const filters = [
    { key: "date", label: words.day, options: days.map((d) => [d, dayNames[d] ?? formatDate(d, "medium")] as const) },
    { key: "status", label: words.status, options: [["waiting", status.waiting], ["assigned", status.assigned], ["delivered", status.delivered]] as const },
    { key: "late", label: words.timing, options: [["overdue", status.late], ["ok", words.onTime]] as const },
    { key: "driverId", label: words.driver, options: drivers.map((d) => [d.id, d.name] as const) },
  ];

  const newOrder = <Button kind="primary" icon="plus" data-testid="new-order" onClick={() => setAdding(nextOrderCode())}>{words.newOrder}</Button>;

  return (
    <DashboardLayout
      title={words.heading}
      nav={nav}
      brand={<Logo />}
      actions={(
        <>
          <Button icon="download" disabled={matching.total === 0} onClick={() => download(matching.items)}>{words.exportAll}</Button>
          {newOrder}
        </>
      )}
    >
      {note && <Notice tone="done" onClose={() => setNote("")}>{note}</Notice>}
      <TableFilters onClear={t.filtering ? t.clear : undefined}>
        <SearchBox value={t.q} onChange={t.setQ} placeholder={words.search} />
        {filters.map((f) => (
          <FilterSelect key={f.key} label={f.label} value={t.get(f.key)} onChange={(v) => t.set(f.key, v)} options={f.options} />
        ))}
      </TableFilters>

      <DataTable<Row>
        columns={columns}
        rows={shown.items as unknown as Row[]}
        rowKey={(r) => r.id}
        total={shown.total}
        page={shown.page}
        pages={shown.pages}
        size={t.size}
        sort={t.sort}
        onSort={t.toggleSort}
        onPage={t.setPage}
        onSize={t.setSize}
        loading={shown.loading}
        caption={words.heading}
        href={(r) => `/orders/${r.id}`}
        onExport={() => download(shown.items)}
        exportLabel={`${words.exportThese} ${shown.items.length}`}
        actions={(row) => <RowMenu items={[{ label: words.edit, onClick: () => setEditing(row as unknown as Order) }]} />}
        empty={(
          <Empty
            title={t.filtering ? words.noMatch : words.empty}
            note={t.filtering ? words.noMatchNote : undefined}
            action={t.filtering ? <Button onClick={t.clear}>{words.clear}</Button> : newOrder}
          />
        )}
      />

      {adding && (
        <NewOrderDialog code={adding} drivers={drivers} rules={rules} now={now} onClose={() => setAdding(null)}
          onSaved={(code) => { setAdding(null); setNote(`${code} ${words.added}`); }} />
      )}
      {editing && (
        <EditOrderDialog key={editing.id} order={editing} drivers={drivers} rules={rules} now={now}
          onClose={() => setEditing(null)} onSaved={() => setEditing(null)} />
      )}
    </DashboardLayout>
  );
}
