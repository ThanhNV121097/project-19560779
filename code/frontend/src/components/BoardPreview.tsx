import { T, useContent } from "../editable";
import { lateWords, useBoard } from "../lib/board";
import { businessNow } from "../lib/format";
import { AREAS } from "../lib/nav";
import { addDays, figures, inWeek, onTimeRate, series, weekStart, workedDays, type DayPoint } from "../lib/orders";
import { useSession } from "../lib/session";
import BarChart from "./BarChart";
import DeepCard from "./DeepCard";
import Donut from "./Donut";
import Gauge from "./Gauge";
import Icon from "./Icon";
import LineChart from "./LineChart";
import Logo from "./Logo";
import NoticeChip from "./NoticeChip";

interface Figures {
  lateNow: number;
  delivered: number;
  total: number;
  /** Codes of the orders with no driver. */
  waiting: string[];
  points: DayPoint[];
  week: DayPoint[];
  onTime: number | null;
}

interface Sample {
  codes: string[];
  delivered: number[];
  late: number[];
  lateNow: number;
  total: number;
}

/** The template's picture, the board in small. The manager sees the team's figures; anyone else an example, and no records are read. */
export default function BoardPreview() {
  return useSession()?.role === "manager" ? <Live /> : <Example />;
}

function Live() {
  const { orders, rules, now } = useBoard();
  const todays = orders.filter((o) => o.date === now.day);
  const today = figures(todays, rules, now);
  const week = orders.filter((o) => inWeek(o, weekStart(now.day)));
  return (
    <Board figures={{
      lateNow: today.lateNow,
      delivered: today.delivered,
      total: today.total,
      waiting: todays.filter((o) => !o.driverId && o.status !== "delivered").map((o) => o.code),
      points: series(orders, workedDays(orders, now.day, 9), rules, now),
      week: series(orders, workedDays(week, now.day, 7), rules, now),
      onTime: onTimeRate(week),
    }} />
  );
}

function Example() {
  const sample = useContent<Sample>("pages.home.preview.sample");
  const { day } = businessNow();
  const points = sample.delivered.map((delivered, i) => (
    { day: addDays(day, i + 1 - sample.delivered.length), delivered, late: sample.late[i] ?? 0 }
  ));
  const week = points.slice(-5);
  // Worked out from the bars drawn beside it, so the two never disagree.
  const done = week.reduce((sum, p) => sum + p.delivered, 0);
  const late = week.reduce((sum, p) => sum + p.late, 0);
  return (
    <Board example figures={{
      lateNow: sample.lateNow,
      delivered: sample.delivered[sample.delivered.length - 1] ?? 0,
      total: sample.total,
      waiting: sample.codes,
      points,
      week,
      onTime: done ? Math.round((100 * (done - late)) / done) : null,
    }} />
  );
}

function Board({ figures: f, example = false }: { figures: Figures; example?: boolean }) {
  const onTimeWord = useContent("pages.home.preview.onTime");
  const liveAlt = useContent("pages.home.preview.alt");
  const exampleAlt = useContent("pages.home.preview.exampleAlt");
  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;
  const card = "rounded-chip border border-line bg-surface p-3";
  return (
    // One picture to a screen reader: nothing in it can be pressed.
    <div role="img" aria-label={example ? exampleAlt : liveAlt} className="relative">
      <div className="flex overflow-hidden rounded bg-surface shadow-card">
        <div className="hidden w-32 shrink-0 flex-col gap-5 border-r border-line p-3 md:flex">
          <Logo className="scale-75 self-start origin-left" />
          <div className="flex flex-col gap-1">
            {AREAS.map((a, i) => (
              <span key={a.to} className={`flex items-center gap-2 rounded-full px-2 py-1.5 text-[length:0.6875rem] ${i === 0 ? "bg-accent-soft font-semibold text-deep" : "text-ink-soft"}`}>
                <Icon name={a.icon} size={12} />
                <T k={`board.nav.${a.key}`} />
              </span>
            ))}
          </div>
        </div>
        {/* The foot is deeper on a phone, where the gauge card laps over it. */}
        <div className="min-w-0 flex-1 bg-ground p-3 pb-8 sm:p-4">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <T k="pages.home.preview.title" as="p" className="font-display text-base font-semibold" />
              {example && <T k="pages.home.preview.exampleTag" className="rounded-full bg-sun-soft px-2 py-0.5 text-[length:0.6875rem] font-medium" />}
            </div>
            <span className="hidden flex-1 items-center gap-2 rounded-full border border-line bg-surface px-3 py-1 text-[length:0.6875rem] text-ink-soft sm:flex sm:max-w-44">
              <Icon name="search" size={11} />
              <T k="pages.home.preview.search" />
            </span>
          </div>
          <div className="mt-3 grid gap-2 sm:grid-cols-3">
            <NoticeChip compact tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<>{count(f.lateNow)} <T k={lateWords(f.lateNow)} /></>} />
            <NoticeChip compact tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<>{count(f.delivered)} <T k="chips.delivered.line" /></>} />
            <NoticeChip compact tone="lilac" icon="account" title={<T k="chips.waiting.title" />} line={<>{count(f.waiting.length)} <T k="chips.waiting.line" /></>} />
          </div>
          <div className="mt-2 grid gap-2 sm:grid-cols-[minmax(0,1fr)_10.5rem]">
            <div className={card}>
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                <T k="pages.home.preview.chart" as="p" className="text-[length:var(--size-small)] font-semibold" />
                <span className="flex gap-3 text-[length:0.625rem] text-ink-soft">
                  <span className="flex items-center gap-1"><i className="size-2 rounded-sm bg-accent" /><T k="chart.delivered" /></span>
                  <span className="flex items-center gap-1"><i className="size-2 rounded-sm bg-sun" /><T k="chart.late" /></span>
                </span>
              </div>
              <LineChart compact points={f.points} />
            </div>
            <DeepCard compact title={<T k="pages.home.preview.promo" />}
              line={<>{f.waiting.length} <T k={f.waiting.length === 1 ? "pages.home.preview.promoOne" : "pages.home.preview.promoMany"} /></>}>
              <span className="mt-3 flex flex-wrap gap-1">
                {f.waiting.slice(0, 6).map((code) => (
                  <span key={code} className="rounded-full bg-deep-ink/15 px-2 py-1 text-[length:0.625rem] font-medium tabular-nums">{code}</span>
                ))}
              </span>
            </DeepCard>
          </div>
          <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_10.5rem]">
            {/* Room for the gauge card, which lies over the board's lower left. */}
            <div className="hidden sm:block" />
            <div className={`${card} flex items-center justify-between gap-2`}>
              <div>
                <T k="pages.home.preview.total" as="p" className="text-[length:0.6875rem] text-ink-soft" />
                <p className="font-display text-xl font-semibold">{count(f.total)}</p>
              </div>
              <Donut done={f.delivered} total={f.total} className="size-11" />
            </div>
            <div className={card}>
              <T k="pages.home.preview.week" as="p" className="mb-1 text-[length:0.6875rem] leading-tight text-ink-soft" />
              <BarChart compact points={f.week} />
            </div>
          </div>
        </div>
      </div>
      <div className="relative mx-auto -mt-6 w-44 rounded bg-surface p-4 text-center shadow-card sm:absolute sm:-bottom-12 sm:-left-8 sm:mt-0 md:left-12 md:w-52">
        <Gauge value={f.onTime} label={onTimeWord} />
        <p className="mt-1 font-display text-xl font-semibold leading-none">{count(f.onTime ?? 0)}%</p>
        <T k="pages.home.preview.onTime" as="p" className="mt-1 text-[length:0.6875rem] text-ink-soft" />
      </div>
    </div>
  );
}
