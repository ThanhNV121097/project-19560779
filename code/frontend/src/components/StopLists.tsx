import { T } from "../editable";
import type { useStopSave } from "../hooks/useStopSave";
import type { Clock, Order, Rules } from "../lib/orders";
import DeepCard from "./DeepCard";
import Icon from "./Icon";
import StatusTag from "./StatusTag";

export const focusRing = "focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";
const small = "text-[length:var(--size-small)] text-ink-soft";
const quiet = `inline-flex min-h-11 shrink-0 items-center gap-2 whitespace-nowrap rounded-full border border-line bg-surface px-4 py-2 text-sm font-medium hover:border-accent disabled:pointer-events-none disabled:opacity-50 ${focusRing}`;
const panel = "rounded bg-surface p-5 shadow-soft";

export interface StopView {
  rules: Rules;
  now: Clock;
  save: ReturnType<typeof useStopSave>;
  words: Record<string, string>;
  by: (o: Order) => string;
}

/** The pressed button's name keeps the order code, also while it says "Saving…". */
function nameOf({ save, words }: StopView, o: Order, word: string) {
  return `${save.saving(o.id) ? words.saving : word} ${o.code}`;
}

function NotSaved({ view, order, tone }: { view: StopView; order: Order; tone: string }) {
  if (view.save.failed !== order.id) return null;
  return <p role="alert" className={`mt-2 w-full text-[length:var(--size-small)] ${tone}`}>{view.words.notSaved}</p>;
}

/** The stop to do now: large, with the manager's note and one big button. */
export function NextStop({ order, view, onMark }: { order: Order; view: StopView; onMark: () => void }) {
  const { save, words } = view;
  const busy = save.saving(order.id);
  return (
    <DeepCard title={<><span className="tabular-nums">{order.code}</span> · {view.by(order)}</>}>
      <p className="mt-4 break-words font-display text-2xl font-semibold leading-tight">{order.customer}</p>
      <p className="mt-2 flex items-start gap-2 text-deep-ink/85">
        <Icon name="address" size={17} className="mt-0.5" />
        <span className="min-w-0 break-words">{order.address}</span>
      </p>
      {order.items && (
        <p className="mt-2 flex items-start gap-2 text-sm text-deep-ink/85">
          <Icon name="package" size={17} className="mt-0.5" />
          <span className="min-w-0 break-words">{order.items}</span>
        </p>
      )}
      {order.notes && <p className="mt-3 break-words rounded-sm bg-deep-ink/10 px-3 py-2 text-sm">{order.notes}</p>}
      <div className="mt-3"><StatusTag order={order} rules={view.rules} now={view.now} /></div>
      <button type="button" data-testid="deliver-next" data-magnetic="" onClick={onMark} disabled={busy} aria-busy={busy} aria-label={nameOf(view, order, words.mark)}
        className="mt-4 flex min-h-11 w-full items-center justify-center gap-2 rounded-full bg-surface px-6 py-3.5 text-base font-semibold text-deep focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-deep-ink disabled:pointer-events-none disabled:opacity-50">
        <Icon name="done" size={19} />
        {busy ? words.saving : words.mark}
      </button>
      <NotSaved view={view} order={order} tone="text-deep-ink" />
    </DeepCard>
  );
}

/** The stops after the next one, each with its own button. */
export function LaterList({ orders, view, onMark }: { orders: Order[]; view: StopView; onMark: (o: Order) => void }) {
  const { save, words } = view;
  return (
    <section className={panel}>
      <T k="pages.mine.later" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
      <ul className="mt-2 divide-y divide-line">
        {orders.map((o) => (
          <li key={o.id} className="flex flex-wrap items-center gap-x-4 gap-y-3 py-3">
            <div className="min-w-0 flex-1 basis-48">
              <p className="break-words text-sm font-semibold"><span className="tabular-nums">{o.code}</span> · {o.customer}</p>
              <p className={`break-words ${small}`}>{o.address}</p>
              <p className={`tabular-nums ${small}`}>{view.by(o)}</p>
            </div>
            <button type="button" onClick={() => onMark(o)} disabled={save.saving(o.id)} aria-busy={save.saving(o.id)} aria-label={nameOf(view, o, words.mark)} className={quiet}>
              <Icon name="done" size={16} />
              {save.saving(o.id) ? words.saving : words.mark}
            </button>
            <NotSaved view={view} order={o} tone="text-danger" />
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Today's delivered stops, each with an Undo. */
export function DoneList({ orders, view, onUndo }: { orders: Order[]; view: StopView; onUndo: (o: Order) => void }) {
  const { save, words } = view;
  return (
    <section className={panel}>
      <T k="pages.mine.done" as="h2" className="text-[length:var(--size-h3)] leading-tight" />
      <ul className="mt-2 divide-y divide-line">
        {orders.map((o) => (
          <li key={o.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3">
            <div className="min-w-0 flex-1 basis-40">
              <p className="break-words text-sm font-medium"><span className="tabular-nums">{o.code}</span> · {o.customer}</p>
              <p className={`break-words ${small}`}>{o.address}</p>
            </div>
            <StatusTag order={o} rules={view.rules} now={view.now} />
            <button type="button" onClick={() => onUndo(o)} disabled={save.saving(o.id)} aria-busy={save.saving(o.id)} aria-label={nameOf(view, o, words.undo)} className={quiet}>
              <Icon name="returns" size={15} />
              {save.saving(o.id) ? words.saving : words.undo}
            </button>
            <NotSaved view={view} order={o} tone="text-danger" />
          </li>
        ))}
      </ul>
    </section>
  );
}
