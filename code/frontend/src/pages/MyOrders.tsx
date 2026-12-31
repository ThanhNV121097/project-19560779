import { Link, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { useStopSave } from "../hooks/useStopSave";
import { lateWords } from "../lib/board";
import { businessNow, formatDate } from "../lib/format";
import { sendDeliver, sendUndo, useMyStops, type Stop } from "../lib/my-stops";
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
  const { stops, loading, refresh } = useMyStops();
  const session = useSession();
  const navigate = useNavigate();
  const words = useContent<Record<string, string>>("pages.mine");
  const out = useContent("board.signOut");
  const name = useContent("site.name");

  const [next, ...later] = stops?.open ?? [];
  const done = stops?.delivered ?? [];
  const { total, left, late } = stops?.figures ?? { total: 0, left: 0, late: 0 };
  const save = useStopSave();
  const view: StopView = { save, words, by: (o) => (o.dueBy ? `${words.by} ${o.dueBy}` : words.anyTime) };
  // After every press, answered or refused, the list is read again: the stop moves, or goes if the manager took it away.
  const press = (o: Stop, send: (id: string) => Promise<void>) => save.run(o.id, () => send(o.id).finally(refresh));

  return (
    <div className="min-h-screen">
      <header className="mx-auto flex h-[var(--header-h)] max-w-5xl items-center justify-between gap-3 px-5">
        <Link to="/" aria-label={name}><Logo /></Link>
        <div className="flex min-w-0 items-center gap-2">
          <Avatar name={session?.name ?? ""} />
          <span className="hidden min-w-0 break-all text-sm font-medium sm:line-clamp-1">{session?.name}</span>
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
            <p className="mt-3 text-sm text-ink-soft">{formatDate(stops?.today ?? businessNow().day, "long")}</p>
          </div>
          {total > 0 && (
            <>
              <p className="order-last w-full font-display text-2xl font-semibold leading-none tabular-nums lg:order-none lg:w-auto">{left} <span className="text-base font-normal text-ink-soft"><T k={left === 1 ? "pages.mine.stopLeft" : "pages.mine.stopsLeft"} /></span></p>
              <Donut done={done.length} total={total} className="ml-auto size-24 lg:size-28" text="text-xl" />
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
              <NextStop order={next} view={view} onMark={() => press(next, sendDeliver)} />
            ) : (
              stops && <DeepCard title={<T k={total ? "pages.mine.allDone" : "pages.mine.none"} />} />
            )}
          </div>

          <div className="flex min-w-0 flex-col gap-4">
            {later.length > 0 && <LaterList orders={later} view={view} onMark={(o) => press(o, sendDeliver)} />}
            {done.length > 0 && <DoneList orders={done} view={view} onUndo={(o) => press(o, sendUndo)} />}
          </div>
        </div>
      </main>
    </div>
  );
}
