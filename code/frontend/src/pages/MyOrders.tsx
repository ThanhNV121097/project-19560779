import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { useStopSave } from "../hooks/useStopSave";
import { lateWords, useBoard, useMe } from "../lib/board";
import { useDemo } from "../lib/demo";
import { formatDate } from "../lib/format";
import { sendDeliver, sendUndo } from "../lib/mock/driver-view-my-orders-and-mark-delivered";
import { byDeadline, isLate, statusOf, type Order } from "../lib/orders";
import { signOut, useSession } from "../lib/session";
import { usePageMeta } from "../seo";
import Avatar from "../components/Avatar";
import DeepCard from "../components/DeepCard";
import Donut from "../components/Donut";
import Icon from "../components/Icon";
import Logo from "../components/Logo";
import NoticeChip from "../components/NoticeChip";
import { DoneList, focusRing, LaterList, NextStop, type StopView } from "../components/StopLists";

/** The driver's phone: their own stops only, the next one large, one button to mark it delivered. */
export default function MyOrders() {
  usePageMeta("pages.mine.title", "pages.mine.description");
  const { orders, accounts, rules, now, loading } = useBoard();
  const session = useSession();
  const account = useMe(accounts);
  const demo = useDemo();
  const navigate = useNavigate();
  const words = useContent<Record<string, string>>("pages.mine");
  const out = useContent("board.signOut");
  const name = useContent("site.name");
  // A preview's made-up visitor has no records: it is shown one driver's day.
  const me = account ?? (demo ? accounts.find((a) => a.id === "priya-nair") : undefined);

  const mine = orders.filter((o) => me && o.driverId === me.id && (o.date === now.day || (o.date < now.day && statusOf(o) !== "delivered")));
  const [next, ...later] = mine.filter((o) => statusOf(o) !== "delivered").sort(byDeadline(rules));
  const done = mine.filter((o) => statusOf(o) === "delivered").sort(byDeadline(rules));
  const left = mine.length - done.length;
  const late = mine.filter((o) => statusOf(o) !== "delivered" && isLate(o, rules, now)).length;
  const save = useStopSave();
  const view: StopView = { rules, now, save, words, by: (o) => (o.dueBy ? `${words.by} ${o.dueBy}` : words.anyTime) };
  const mark = (o: Order) => save.run(o.id, () => sendDeliver(o, rules, now));
  const undo = (o: Order) => save.run(o.id, () => sendUndo(o, rules, now));

  return (
    <div className="min-h-screen">
      <header className="mx-auto flex h-[var(--header-h)] max-w-5xl items-center justify-between gap-3 px-5">
        <Link to="/" aria-label={name}><Logo /></Link>
        <div className="flex min-w-0 items-center gap-2">
          <Avatar name={me?.name ?? session?.name ?? ""} />
          <span className="hidden min-w-0 break-all text-sm font-medium sm:line-clamp-1">{me?.name ?? session?.name}</span>
          <button type="button" aria-label={out} title={out} onClick={() => { signOut(); navigate("/"); }}
            className={`inline-flex size-11 shrink-0 items-center justify-center rounded-full text-ink-soft hover:bg-wash hover:text-ink ${focusRing}`}>
            <Icon name="logout" size={18} />
          </button>
        </div>
      </header>

      <main aria-busy={loading} className="mx-auto max-w-5xl px-5 pb-16 pt-2">
        <p role="status" aria-live="polite" className="sr-only">{save.anySaving ? words.saving : ""}</p>
        <div className="flex flex-wrap items-end gap-x-10 gap-y-4">
          <div className="min-w-0">
            <h1 data-testid="mine-title" className="text-[length:var(--size-h1)] leading-tight"><T k="pages.mine.heading" /></h1>
            <p className="mt-3 text-sm text-ink-soft">{formatDate(now.day, "long")}</p>
          </div>
          {mine.length > 0 && (
            <>
              <p className="order-last w-full font-display text-2xl font-semibold leading-none tabular-nums lg:order-none lg:w-auto">{left} <span className="text-base font-normal text-ink-soft"><T k={left === 1 ? "pages.mine.stopLeft" : "pages.mine.stopsLeft"} /></span></p>
              <Donut done={done.length} total={mine.length} className="ml-auto size-24 lg:size-28" text="text-xl" />
            </>
          )}
        </div>

        <div className="mt-4 grid grid-cols-2 gap-3">
          <NoticeChip tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<><span className="tabular-nums">{late}</span> <T k={lateWords(late)} /></>} />
          <NoticeChip tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<><span data-testid="done-count" className="tabular-nums">{done.length}</span> <T k="chips.delivered.line" /></>} />
        </div>

        <div className="mt-4 grid items-start gap-4 lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)]">
          <div className="flex flex-col gap-4">
            {next ? (
              <NextStop order={next} view={view} onMark={() => mark(next)} />
            ) : (
              !loading && <DeepCard title={<T k={mine.length ? "pages.mine.allDone" : "pages.mine.none"} />} />
            )}
          </div>

          <div className="flex min-w-0 flex-col gap-4">
            {later.length > 0 && <LaterList orders={later} view={view} onMark={mark} />}
            {done.length > 0 && <DoneList orders={done} view={view} onUndo={undo} />}
          </div>
        </div>
      </main>
    </div>
  );
}
