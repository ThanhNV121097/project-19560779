import { useState } from "react";
import { useContent } from "../editable";
import { useCollection, type Row } from "../data";
import { businessNow, formatDate } from "../lib/format";
import { exportOrders, useOrderDays } from "../lib/manager-orders-add-edit-and-assign-to-drivers";
import { useAdminNav } from "../lib/nav";
import { addDays, type Account, type Order } from "../lib/orders";
import { useTableQuery } from "../lib/table";
import { usePageMeta } from "../seo";
import { Button, Empty, Notice, RowMenu } from "../components/admin";
import { writeError } from "../components/admin/store";
import DashboardLayout from "../components/DashboardLayout";
import DataTable, { type Column } from "../components/DataTable";
import EditOrderDialog from "../components/EditOrderDialog";
import Logo from "../components/Logo";
import DeleteOrderDialog from "../components/DeleteOrderDialog";
import NewOrderDialog from "../components/NewOrderDialog";
import OrderBadge from "../components/OrderBadge";
import TableFilters, { FilterSelect, SearchBox } from "../components/TableFilters";

const SEARCHED = ["code", "customer", "address"];

/** Every order: search, filter, open, edit, add and export. The server answers each page, each filter and each file. */
export default function Orders() {
  usePageMeta("pages.orders.title", "pages.orders.description");
  const words = useContent<Record<string, string>>("pages.orders");
  const status = useContent<Record<string, string>>("status");
  const nav = useAdminNav();
  const t = useTableQuery({ size: 20, sort: "-date" });
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Order | null>(null);
  const [note, setNote] = useState("");
  const [problem, setProblem] = useState("");
  const drivers = useCollection<Account>("accounts", { where: { role: "driver" }, pageSize: 100 }).items;

  const where = {
    status: t.get("status"), late: t.get("late"), driverId: t.get("driverId"),
    date: t.get("date"), deliveredOn: t.get("deliveredOn"),
  };
  const query = { sort: t.sort, q: t.q, search: SEARCHED, where };
  const shown = useCollection<Order>("orders", { ...query, page: t.page, pageSize: t.size });

  // Every day that has orders, newest first: a month of them is as far as a list stays usable.
  const today = businessNow().day;
  const dayNames: Record<string, string> = { [today]: words.today, [addDays(today, -1)]: words.yesterday };
  const dated = useOrderDays(shown.items.map((o) => o.date).join());
  const days = [...new Set([...Object.keys(dayNames), ...dated])].sort().reverse().slice(0, 31);

  // "Export all" takes every order the filters match; "Export these N" the page on screen. One file, made by the server.
  async function download(paged?: { page: number; size: number }) {
    setProblem("");
    try {
      const rows = await exportOrders(query, paged);
      setNote(`${rows} ${words.exported}`);
    } catch (err) {
      setProblem(writeError(err));
    }
  }

  const columns: Column<Row>[] = [
    {
      key: "code", label: words.code, sortable: true,
      // Below 1024px the Status column is hidden, so the tag sits under the code, whole.
      render: (r) => (
        <span className="flex flex-col items-start gap-1">
          <span className="tabular-nums">{String(r.code)}</span>
          <span className="lg:hidden"><OrderBadge order={r as unknown as Order} /></span>
        </span>
      ),
    },
    { key: "customer", label: words.customer, sortable: true },
    { key: "driverId", label: words.driver, sortable: true, secondary: true, render: (r) => String(r.driverName ?? "") || <span className="text-ink-soft">{words.noDriver}</span> },
    { key: "status", label: words.status, sortable: true, secondary: true, render: (r) => <OrderBadge order={r as unknown as Order} /> },
    { key: "dueBy", label: words.dueBy, secondary: true, render: (r) => String(r.dueBy || words.anyTime) },
    { key: "date", label: words.date, sortable: true, secondary: true, render: (r) => formatDate(String(r.date), "medium") },
  ];

  const filters = [
    { key: "date", label: words.day, options: days.map((d) => [d, dayNames[d] ?? formatDate(d, "medium")] as const) },
    { key: "status", label: words.status, options: [["waiting", status.waiting], ["assigned", status.assigned], ["delivered", status.delivered]] as const },
    { key: "late", label: words.timing, options: [["overdue", status.late], ["ok", words.onTime]] as const },
    { key: "driverId", label: words.driver, options: drivers.map((d) => [d.id, d.name] as const) },
  ];

  const newOrder = <Button kind="primary" icon="plus" data-testid="new-order" onClick={() => setAdding(true)}>{words.newOrder}</Button>;

  return (
    <DashboardLayout
      title={words.heading}
      nav={nav}
      brand={<Logo />}
      actions={(
        <>
          <Button icon="download" disabled={shown.total === 0} onClick={() => void download()}>{words.exportAll}</Button>
          {newOrder}
        </>
      )}
    >
      {note && <Notice tone="done" onClose={() => setNote("")}>{note}</Notice>}
      {problem && <Notice tone="alert" onClose={() => setProblem("")}>{problem}</Notice>}
      <TableFilters onClear={t.filtering ? t.clear : undefined}>
        <SearchBox value={t.q} onChange={t.setQ} placeholder={words.search} />
        {filters.map((f) => (
          <FilterSelect key={f.key} label={f.label} value={t.get(f.key)} onChange={(v) => t.set(f.key, v)} options={f.options} />
        ))}
      </TableFilters>

      <DataTable<Row>
        columns={columns}
<<<<<<< refs/heads/feature/order-record-delete-and-delivery-panel-ui
        searchPlaceholder={words.search}
        rowHref={(r) => `/orders/${r.id}`}
        add={false}
        removeDialog={(p) => (
          <DeleteOrderDialog row={p.row} onClose={p.onClose}
            onDone={() => { p.onDone(); setNote(`${String(p.row.code)} ${words.deleted}`); }} />
        )}
        filters={[
          { key: "date", label: words.day, options: days.map((d) => [d, dayNames[d] ?? formatDate(d, "medium")] as const) },
          { key: "status", label: words.status, options: [["waiting", status.waiting], ["assigned", status.assigned], ["delivered", status.delivered]] },
          { key: "late", label: words.timing, options: [["overdue", status.late], ["ok", words.onTime]] },
          { key: "driverId", label: words.driver, options: drivers.map((d) => [d.id, d.name] as const) },
        ]}
        actions={(
          <>
            <Button icon="download" onClick={exportAll}>{words.exportAll}</Button>
            <Button kind="primary" icon="plus" data-testid="new-order" onClick={() => setAdding(true)}>{words.newOrder}</Button>
          </>
=======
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
        onExport={() => void download({ page: shown.page, size: t.size })}
        exportLabel={`${words.exportThese} ${shown.items.length}`}
        actions={(row) => <RowMenu items={[{ label: words.edit, onClick: () => setEditing(row as unknown as Order) }]} />}
        empty={(
          <Empty
            title={t.filtering ? words.noMatch : words.empty}
            note={t.filtering ? words.noMatchNote : undefined}
            action={t.filtering ? <Button onClick={t.clear}>{words.clear}</Button> : newOrder}
          />
>>>>>>> refs/heads/main
        )}
      />

      {adding && (
        <NewOrderDialog drivers={drivers} onClose={() => setAdding(false)}
          onSaved={(code) => { setAdding(false); setNote(`${code} ${words.added}`); }} />
      )}
      {editing && (
        <EditOrderDialog key={editing.id} order={editing} drivers={drivers}
          onClose={() => setEditing(null)} onSaved={() => setEditing(null)} />
      )}
    </DashboardLayout>
  );
}
