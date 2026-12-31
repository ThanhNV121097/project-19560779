import { lazy, Suspense, useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { lateWords, useRules } from "../lib/board";
import { businessNow, formatDate } from "../lib/format";
import { useToday, type BoardOrder, type TodayView } from "../lib/today";
import { usePageMeta } from "../seo";
import BoardStatusTag from "../components/BoardStatusTag";
import DriverCards from "../components/DriverCards";
import Icon from "../components/Icon";
import NoticeChip from "../components/NoticeChip";
import OrderQueue from "../components/OrderQueue";
import Select from "../components/Select";
import TodayCharts from "../components/TodayCharts";

const NewOrderDialog = lazy(() => import("../components/NewOrderDialog"));

/** How long the note at the bottom stays. */
const NOTE_MS = 4000;

const byLimit = (a: BoardOrder, b: BoardOrder) =>
  a.date.localeCompare(b.date) || (a.dueBy ?? "99:99").localeCompare(b.dueBy ?? "99:99") || a.code.localeCompare(b.code);

/** `initial` is the first read of the view, when the page is given it. */
export default function Today({ initial }: { initial?: TodayView }) {
  usePageMeta("pages.today.title", "pages.today.description");
  const { view, refresh, give } = useToday(initial);
  const words = useContent<Record<string, string>>("pages.today");
  const status = useContent<Record<string, string>>("status");
  const rules = useRules();
  const navigate = useNavigate();
  const [search, setSearch] = useState("");
  const [adding, setAdding] = useState(false);
  // An object, so the same words twice in a row start the clock again.
  const [note, setNote] = useState<{ text: string } | null>(null);

  useEffect(() => {
    if (!note) return;
    const timer = window.setTimeout(() => setNote(null), NOTE_MS);
    return () => window.clearTimeout(timer);
  }, [note]);

  if (!view) return null;

  const open = view.orders.filter((o) => o.status !== "delivered").sort(byLimit);
  const late = open.filter((o) => o.late === "overdue");
  const waiting = open.filter((o) => !o.driverId);
  const options = view.drivers.map((d) => ({ value: d.id, label: `${d.name} · ${d.open} ${words.openShort}` }));
  const nextCode = `#${view.orders.reduce((max, o) => Math.max(max, Number(o.code.replace(/\D/g, "")) || 0), 1000) + 1}`;

  async function giveTo(order: BoardOrder, driverId: string) {
    const refusal = await give(order.id, driverId);
    const name = view?.drivers.find((d) => d.id === driverId)?.name ?? "";
    setNote({ text: refusal === null ? `${order.code} ${words.given} ${name}` : `${order.code} ${refusal || words.refused}` });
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
          <p className="mt-3 text-sm text-ink-soft">{formatDate(view.today, "long")}</p>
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
        <NoticeChip tone="sun" icon="alert" onClick={() => document.getElementById("late")?.scrollIntoView()} title={<T k="chips.late.title" />} line={<>{count(view.figures.lateNow)} <T k={lateWords(view.figures.lateNow)} /></>} />
        <NoticeChip tone="mint" icon="done" to={`/orders?status=delivered&deliveredOn=${view.today}`} title={<T k="chips.delivered.title" />} line={<>{count(view.figures.delivered)} <T k="chips.delivered.line" /></>} />
        <NoticeChip tone="lilac" icon="account" to="/orders?status=waiting" title={<T k="chips.waiting.title" />} line={<>{count(view.figures.noDriver)} <T k="chips.waiting.line" /></>} />
      </div>

      <TodayCharts view={view} />

      <div className="grid items-start gap-4 xl:grid-cols-2">
        <OrderQueue id="late" title={<T k="pages.today.lateTitle" />} empty={<T k="pages.today.lateEmpty" />} orders={late}
          aside={(o) => (
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-[length:var(--size-small)] text-ink-soft">{o.driverName ?? status.waiting}</span>
              <BoardStatusTag order={o} />
            </div>
          )} />
        <OrderQueue id="waiting" title={<T k="pages.today.waitingTitle" />} empty={<T k="pages.today.allGiven" />} orders={waiting}
          aside={(o) => (
            <div className="flex w-full items-center gap-3 sm:w-auto">
              <span className="whitespace-nowrap text-[length:var(--size-small)] tabular-nums text-ink-soft">{o.dueBy ? `${words.due} ${o.dueBy}` : words.anyTime}</span>
              <Select id={`assign-${o.id}`} aria-label={`${words.driverFor} ${o.code}`} placeholder={words.giveTo} value="" options={options} onChange={(id) => void giveTo(o, id)} className="min-w-0 flex-1 sm:w-48 sm:flex-none" />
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
      <DriverCards view={view} />

      {note && (
        <p role="status" data-testid="assigned-note" className="fixed bottom-4 left-1/2 z-30 flex w-max max-w-[calc(100vw-2rem)] -translate-x-1/2 items-center gap-2 rounded-full bg-ink px-5 py-3 text-sm text-surface shadow-card">
          <Icon name="done" size={16} />
          {note.text}
        </p>
      )}
      {adding && (
        <Suspense fallback={null}>
          <NewOrderDialog code={nextCode} rules={rules} now={{ day: view.today, time: businessNow().time }}
            drivers={view.drivers.map((d) => ({ id: d.id, name: d.name, email: "", role: "driver" as const }))}
            onClose={() => setAdding(false)}
            onSaved={(code) => { setAdding(false); setNote({ text: `${code} ${words.added}` }); void refresh(); }} />
        </Suspense>
      )}
    </div>
  );
}
