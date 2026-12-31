import { lazy, Suspense, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { saveOrder, useBoard } from "../lib/board";
import { formatDate } from "../lib/format";
import { assign, byDeadline, figures, isLate, statusOf, type Order } from "../lib/orders";
import { usePageMeta } from "../seo";
import DriverCards from "../components/DriverCards";
import Icon from "../components/Icon";
import NoticeChip from "../components/NoticeChip";
import OrderQueue from "../components/OrderQueue";
import Select from "../components/Select";
import StatusTag from "../components/StatusTag";
import TodayCharts from "../components/TodayCharts";

const NewOrderDialog = lazy(() => import("../components/NewOrderDialog"));

export default function Today() {
  usePageMeta("pages.today.title", "pages.today.description");
  const { orders, accounts, rules, now } = useBoard();
  const words = useContent<Record<string, string>>("pages.today");
  const navigate = useNavigate();
  const [search, setSearch] = useState("");
  const [adding, setAdding] = useState(false);
  const [note, setNote] = useState("");

  // Today's orders, and anything older that never arrived.
  const day = orders.filter((o) => o.date === now.day || (o.date < now.day && statusOf(o) !== "delivered"));
  const open = day.filter((o) => statusOf(o) !== "delivered").sort(byDeadline(rules));
  const late = open.filter((o) => isLate(o, rules, now));
  const waiting = open.filter((o) => !o.driverId);
  const totals = figures(day, rules, now);
  const drivers = accounts.filter((a) => a.role === "driver");
  const options = drivers.map((d) => ({ value: d.id, label: `${d.name} · ${open.filter((o) => o.driverId === d.id).length} ${words.openShort}` }));
  const nextCode = `#${orders.reduce((max, o) => Math.max(max, Number(o.code.replace(/\D/g, "")) || 0), 1000) + 1}`;

  function give(order: Order, driverId: string) {
    void saveOrder(assign(order, driverId, rules, now));
    setNote(`${order.code} ${words.given} ${drivers.find((d) => d.id === driverId)?.name ?? ""}`);
  }

  function find(e: FormEvent) {
    e.preventDefault();
    navigate(`/orders?q=${encodeURIComponent(search.trim())}`);
  }

  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 data-testid="today-title" className="text-[length:var(--size-h1)] leading-tight"><T k="pages.today.heading" /></h1>
          <p className="mt-3 text-sm text-ink-soft">{formatDate(now.day, "long")}</p>
        </div>
        <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto">
          <form role="search" onSubmit={find} className="relative min-w-0 flex-1 sm:w-64 sm:flex-none">
            <Icon name="search" size={15} className="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-ink-soft" />
            <input aria-label={words.search} placeholder={words.search} maxLength={60} value={search} onChange={(e) => setSearch(e.target.value)}
              className="w-full rounded-full border border-field bg-surface py-2.5 pl-10 pr-4 text-sm outline-none focus:border-accent focus:ring-2 focus:ring-accent-soft" />
          </form>
          <button type="button" data-testid="new-order" data-magnetic="" onClick={() => setAdding(true)}
            className="inline-flex items-center gap-2 whitespace-nowrap rounded-full bg-accent px-5 py-2.5 text-sm font-medium text-accent-ink shadow-card">
            <Icon name="plus" size={16} />
            <T k="pages.today.newOrder" />
          </button>
        </div>
      </header>

      <div className="grid gap-3 sm:grid-cols-3">
        <NoticeChip tone="sun" icon="alert" onClick={() => document.getElementById("late")?.scrollIntoView()} title={<T k="chips.late.title" />} line={<>{count(totals.lateNow)} <T k={totals.lateNow === 1 ? "chips.late.lineOne" : "chips.late.line"} /></>} />
        <NoticeChip tone="mint" icon="done" to={`/orders?status=delivered&date=${now.day}`} title={<T k="chips.delivered.title" />} line={<>{count(totals.delivered)} <T k="chips.delivered.line" /></>} />
        <NoticeChip tone="lilac" icon="account" to="/orders?status=waiting" title={<T k="chips.waiting.title" />} line={<>{count(totals.waiting)} <T k="chips.waiting.line" /></>} />
      </div>

      <TodayCharts orders={orders} day={day} waiting={waiting.length} rules={rules} now={now} />

      <div className="grid items-start gap-4 xl:grid-cols-2">
        <OrderQueue id="late" title={<T k="pages.today.lateTitle" />} empty={<T k="pages.today.lateEmpty" />} orders={late}
          aside={(o) => (
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-[length:var(--size-small)] text-ink-soft">{drivers.find((d) => d.id === o.driverId)?.name}</span>
              <StatusTag order={o} rules={rules} now={now} />
            </div>
          )} />
        <OrderQueue id="waiting" title={<T k="pages.today.waitingTitle" />} empty={<T k="pages.today.allGiven" />} orders={waiting}
          aside={(o) => (
            <div className="flex w-full items-center gap-3 sm:w-auto">
              <span className="whitespace-nowrap text-[length:var(--size-small)] tabular-nums text-ink-soft">{o.dueBy ? `${words.due} ${o.dueBy}` : words.anyTime}</span>
              <Select id={`assign-${o.id}`} aria-label={`${words.driverFor} ${o.code}`} placeholder={words.giveTo} value="" options={options} onChange={(id) => give(o, id)} className="min-w-0 flex-1 sm:w-48 sm:flex-none" />
            </div>
          )} />
      </div>

      <div className="mt-4 flex flex-wrap items-end justify-between gap-2">
        <T k="pages.today.who" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
        <Link to="/orders" className="inline-flex items-center gap-2 text-sm font-medium text-accent">
          <Icon name="orders" size={15} />
          <T k="pages.today.allOrders" />
        </Link>
      </div>
      <DriverCards orders={day} accounts={accounts} rules={rules} now={now} />

      {note && (
        <p role="status" data-testid="assigned-note" className="fixed bottom-4 left-1/2 z-30 flex w-max max-w-[calc(100vw-2rem)] -translate-x-1/2 items-center gap-2 rounded-full bg-ink px-5 py-3 text-sm text-surface shadow-card">
          <Icon name="done" size={16} />
          {note}
        </p>
      )}
      {adding && (
        <Suspense fallback={null}>
          <NewOrderDialog code={nextCode} drivers={drivers} rules={rules} now={now} onClose={() => setAdding(false)}
            onSaved={(code) => { setAdding(false); setNote(`${code} ${words.added}`); }} />
        </Suspense>
      )}
    </div>
  );
}
