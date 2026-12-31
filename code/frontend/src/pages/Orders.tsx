import { useState } from "react";
import { useContent } from "../editable";
import { useCollection, type Row } from "../data";
import { useBoard } from "../lib/board";
import { saveCsv } from "../lib/download";
import { formatDate } from "../lib/format";
import { useAdminNav } from "../lib/nav";
import { addDays, isLate, statusOf, type Order } from "../lib/orders";
import { useTableQuery } from "../lib/table";
import { usePageMeta } from "../seo";
import { Button, Notice } from "../components/admin";
import ListPage from "../components/admin/ListPage";
import { toCsv, type Column } from "../components/DataTable";
import Logo from "../components/Logo";
import DeleteOrderDialog from "../components/DeleteOrderDialog";
import NewOrderDialog from "../components/NewOrderDialog";
import OrderBadge from "../components/OrderBadge";

const EXPORTED = ["code", "date", "dueBy", "customer", "address", "items", "driver", "status", "late", "notes"];

/** Every order: search, filter, open, edit, add and export. */
export default function Orders() {
  usePageMeta("pages.orders.title", "pages.orders.description");
  const words = useContent<Record<string, string>>("pages.orders");
  const status = useContent<Record<string, string>>("status");
  const nav = useAdminNav();
  const { orders, accounts, rules, now } = useBoard();
  const t = useTableQuery({ size: 20 });
  const [adding, setAdding] = useState(false);
  const [note, setNote] = useState("");
  const drivers = accounts.filter((a) => a.role === "driver");
  const driverName = (id: unknown) => accounts.find((a) => a.id === id)?.name ?? "";
  const nextCode = `#${orders.reduce((max, o) => Math.max(max, Number(o.code.replace(/\D/g, "")) || 0), 1000) + 1}`;
  // Every day that has orders, newest first: a month of them is as far as a list stays usable.
  const dayNames: Record<string, string> = { [now.day]: words.today, [addDays(now.day, -1)]: words.yesterday };
  const days = [...new Set([...Object.keys(dayNames), ...orders.map((o) => o.date)])].filter(Boolean).sort().reverse().slice(0, 31);

  // The export takes every order the filters match, not only the page on screen.
  const matching = useCollection<Order>("orders", {
    pageSize: 5000, q: t.q, sort: "date",
    where: { status: t.get("status"), late: t.get("late"), driverId: t.get("driverId"), date: t.get("date") },
  });

  function exportAll() {
    const rows = matching.items.map((o) => ({
      code: o.code, date: o.date, dueBy: o.dueBy ?? "", customer: o.customer, address: o.address, items: o.items ?? "",
      driver: driverName(o.driverId), status: status[statusOf(o)], late: isLate(o, rules, now) ? words.yes : words.no, notes: o.notes ?? "",
    }));
    saveCsv(`orders-${now.day}`, toCsv(EXPORTED.map((key) => ({ key, label: words[key] })), rows));
    setNote(`${rows.length} ${words.exported}`);
  }

  const columns: Column<Row>[] = [
    { key: "code", label: words.code, sortable: true, render: (r) => <span className="tabular-nums">{String(r.code)}</span> },
    { key: "customer", label: words.customer, sortable: true, render: (r) => <span className="block min-w-24">{String(r.customer)}</span> },
    { key: "driverId", label: words.driver, sortable: true, secondary: true, render: (r) => driverName(r.driverId) || <span className="text-ink-soft">{words.noDriver}</span> },
    { key: "status", label: words.status, sortable: true, render: (r) => <OrderBadge order={r as unknown as Order} rules={rules} now={now} /> },
    { key: "dueBy", label: words.dueBy, secondary: true, render: (r) => String(r.dueBy || words.anyTime) },
    { key: "date", label: words.date, sortable: true, secondary: true, render: (r) => formatDate(String(r.date), "medium") },
  ];

  return (
    <>
      <ListPage
        collection="orders"
        title={words.heading}
        nav={nav}
        brand={<Logo />}
        columns={columns}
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
        )}
      >
        {note && <Notice tone="done" onClose={() => setNote("")}>{note}</Notice>}
      </ListPage>
      {adding && (
        <NewOrderDialog code={nextCode} drivers={drivers} rules={rules} now={now} onClose={() => setAdding(false)}
          onSaved={(code) => { setAdding(false); setNote(`${code} ${words.added}`); }} />
      )}
    </>
  );
}
