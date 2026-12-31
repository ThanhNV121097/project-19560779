import { T, useContent } from "../editable";
import { useBoard } from "../lib/board";
import { AREAS } from "../lib/nav";
import { figures, inWeek, onTimeRate, series, weekStart, workedDays } from "../lib/orders";
import BarChart from "./BarChart";
import DeepCard from "./DeepCard";
import Donut from "./Donut";
import Gauge from "./Gauge";
import Icon from "./Icon";
import LineChart from "./LineChart";
import Logo from "./Logo";
import NoticeChip from "./NoticeChip";

/** The template's picture: the manager's board in small, drawn from the same records as the board. */
export default function BoardPreview() {
  const { orders, rules, now } = useBoard();
  const onTimeWord = useContent("pages.home.preview.onTime");
  const picture = useContent("pages.home.preview.alt");
  const todays = orders.filter((o) => o.date === now.day);
  const today = figures(todays, rules, now);
  const waiting = todays.filter((o) => !o.driverId && o.status !== "delivered");
  const week = orders.filter((o) => inWeek(o, weekStart(now.day)));
  const points = series(orders, workedDays(orders, now.day, 9), rules, now);
  const bars = series(orders, workedDays(week, now.day, 7), rules, now);
  const onTime = onTimeRate(week);
  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;
  const card = "rounded-chip border border-line bg-surface p-3";
  return (
    // One picture to a screen reader: nothing in it can be pressed.
    <div role="img" aria-label={picture} className="relative">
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
        <div className="min-w-0 flex-1 bg-ground p-3 sm:p-4">
          <div className="flex items-center justify-between gap-3">
            <T k="pages.home.preview.title" as="p" className="font-display text-base font-semibold" />
            <span className="hidden flex-1 items-center gap-2 rounded-full border border-line bg-surface px-3 py-1 text-[length:0.6875rem] text-ink-soft sm:flex sm:max-w-44">
              <Icon name="search" size={11} />
              <T k="pages.home.preview.search" />
            </span>
          </div>
          <div className="mt-3 grid gap-2 sm:grid-cols-3">
            <NoticeChip compact tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<>{count(today.lateNow)} <T k="chips.late.line" /></>} />
            <NoticeChip compact tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<>{count(today.delivered)} <T k="chips.delivered.line" /></>} />
            <NoticeChip compact tone="lilac" icon="account" title={<T k="chips.waiting.title" />} line={<>{count(today.waiting)} <T k="chips.waiting.line" /></>} />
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
              <LineChart compact points={points} />
            </div>
            <DeepCard compact title={<T k="pages.home.preview.promo" />}
              line={<>{today.waiting} <T k={today.waiting === 1 ? "pages.home.preview.promoOne" : "pages.home.preview.promoMany"} /></>}>
              <span className="mt-3 flex flex-wrap gap-1">
                {waiting.slice(0, 6).map((o) => (
                  <span key={o.id} className="rounded-full bg-deep-ink/15 px-2 py-1 text-[length:0.625rem] font-medium tabular-nums">{o.code}</span>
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
                <p className="font-display text-xl font-semibold">{count(today.total)}</p>
              </div>
              <Donut done={today.delivered} total={today.total} className="size-11" />
            </div>
            <div className={card}>
              <T k="pages.home.preview.week" as="p" className="mb-1 text-[length:0.6875rem] leading-tight text-ink-soft" />
              <BarChart compact points={bars} />
            </div>
          </div>
        </div>
      </div>
      <div className="mx-auto -mt-6 w-44 rounded bg-surface p-4 text-center shadow-card sm:absolute sm:-bottom-12 sm:-left-8 sm:mt-0 md:left-12 md:w-52">
        <Gauge value={onTime} label={onTimeWord} />
        <p className="mt-1 font-display text-xl font-semibold leading-none">{count(onTime ?? 0)}%</p>
        <T k="pages.home.preview.onTime" as="p" className="mt-1 text-[length:0.6875rem] text-ink-soft" />
      </div>
    </div>
  );
}
