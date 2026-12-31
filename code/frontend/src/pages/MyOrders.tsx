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
import StatusTag from "../components/StatusTag";

const small = "text-[length:var(--size-small)] text-ink-soft";
const focus = "focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";
const quiet = `inline-flex min-h-11 shrink-0 items-center gap-2 whitespace-nowrap rounded-full border border-line bg-surface px-4 py-2 text-sm font-medium hover:border-accent disabled:pointer-events-none disabled:opacity-50 ${focus}`;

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
  const mark = (o: Order) => save.run(o.id, () => sendDeliver(o, rules, now));
  const undo = (o: Order) => save.run(o.id, () => sendUndo(o, rules, now));
  const label = (o: Order, word: string) => `${save.saving(o.id) ? words.saving : word} ${o.code}`;
  const failure = (o: Order, tone: string) => save.failed === o.id && <p role="alert" className={`mt-2 w-full text-[length:var(--size-small)] ${tone}`}>{words.notSaved}</p>;
  const by = (o: Order) => (o.dueBy ? `${words.by} ${o.dueBy}` : words.anyTime);

  return (
    <div className="min-h-screen">
      <header className="mx-auto flex h-[var(--header-h)] max-w-5xl items-center justify-between gap-3 px-5">
        <Link to="/" aria-label={name}><Logo /></Link>
        <div className="flex min-w-0 items-center gap-2">
          <Avatar name={me?.name ?? session?.name ?? ""} />
          <span className="hidden min-w-0 break-all text-sm font-medium sm:line-clamp-1">{me?.name ?? session?.name}</span>
          <button type="button" aria-label={out} title={out} onClick={() => { signOut(); navigate("/"); }}
            className={`inline-flex size-11 shrink-0 items-center justify-center rounded-full text-ink-soft hover:bg-wash hover:text-ink ${focus}`}>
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
              <DeepCard title={<><span className="tabular-nums">{next.code}</span> · {by(next)}</>}>
                <p className="mt-4 break-words font-display text-2xl font-semibold leading-tight">{next.customer}</p>
                <p className="mt-2 flex items-start gap-2 text-deep-ink/85">
                  <Icon name="address" size={17} className="mt-0.5" />
                  <span className="min-w-0 break-words">{next.address}</span>
                </p>
                {next.items && (
                  <p className="mt-2 flex items-start gap-2 text-sm text-deep-ink/85">
                    <Icon name="package" size={17} className="mt-0.5" />
                    <span className="min-w-0 break-words">{next.items}</span>
                  </p>
                )}
                {next.notes && <p className="mt-3 break-words rounded-sm bg-deep-ink/10 px-3 py-2 text-sm">{next.notes}</p>}
                <div className="mt-3"><StatusTag order={next} rules={rules} now={now} /></div>
                <button type="button" data-testid="deliver-next" data-magnetic="" onClick={() => mark(next)}
                  disabled={save.saving(next.id)} aria-busy={save.saving(next.id)} aria-label={label(next, words.mark)}
                  className="mt-4 flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-surface px-6 py-3.5 text-base font-semibold text-deep focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-deep-ink disabled:pointer-events-none disabled:opacity-50">
                  <Icon name="done" size={19} />
                  {save.saving(next.id) ? words.saving : words.mark}
                </button>
                {failure(next, "text-deep-ink")}
              </DeepCard>
            ) : (
              !loading && <DeepCard title={<T k={mine.length ? "pages.mine.allDone" : "pages.mine.none"} />} />
            )}
          </div>

          <div className="flex min-w-0 flex-col gap-4">
            {later.length > 0 && (
              <section className="rounded bg-surface p-5 shadow-soft">
                <T k="pages.mine.later" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
                <ul className="mt-2 divide-y divide-line">
                  {later.map((o) => (
                    <li key={o.id} className="flex flex-wrap items-center gap-x-4 gap-y-3 py-3">
                      <div className="min-w-0 flex-1 basis-48">
                        <p className="break-words text-sm font-semibold"><span className="tabular-nums">{o.code}</span> · {o.customer}</p>
                        <p className={`break-words ${small}`}>{o.address}</p>
                        <p className={`tabular-nums ${small}`}>{by(o)}</p>
                      </div>
                      <button type="button" onClick={() => mark(o)} disabled={save.saving(o.id)} aria-busy={save.saving(o.id)} aria-label={label(o, words.mark)} className={quiet}>
                        <Icon name="done" size={16} />
                        {save.saving(o.id) ? words.saving : words.mark}
                      </button>
                      {failure(o, "text-danger")}
                    </li>
                  ))}
                </ul>
              </section>
            )}
            {done.length > 0 && (
              <section className="rounded bg-surface p-5 shadow-soft">
                <T k="pages.mine.done" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
                <ul className="mt-2 divide-y divide-line">
                  {done.map((o) => (
                    <li key={o.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3">
                      <div className="min-w-0 flex-1 basis-40">
                        <p className="break-words text-sm font-medium"><span className="tabular-nums">{o.code}</span> · {o.customer}</p>
                        <p className={`break-words ${small}`}>{o.address}</p>
                      </div>
                      <StatusTag order={o} rules={rules} now={now} />
                      <button type="button" onClick={() => undo(o)} disabled={save.saving(o.id)} aria-busy={save.saving(o.id)} aria-label={label(o, words.undo)} className={quiet}>
                        <Icon name="returns" size={15} />
                        {save.saving(o.id) ? words.saving : words.undo}
                      </button>
                      {failure(o, "text-danger")}
                    </li>
                  ))}
                </ul>
              </section>
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
