import { T, useContent } from "../editable";
import { figures, inWeek, onTimeRate, series, weekStart, workedDays, type Clock, type Order, type Rules } from "../lib/orders";
import BarChart from "./BarChart";
import DeepCard from "./DeepCard";
import Donut from "./Donut";
import Gauge from "./Gauge";
import Icon from "./Icon";
import LineChart from "./LineChart";

const card = "rounded bg-surface p-5 shadow-soft";
const heading = "text-base font-semibold leading-tight";

/** The template's middle: the wavy lines, the indigo card and week bars beside them, then the task totals. */
export default function TodayCharts({ orders, day, waiting, rules, now }: {
  orders: readonly Order[];
  day: readonly Order[];
  waiting: number;
  rules: Rules;
  now: Clock;
}) {
  const onTimeWord = useContent("pages.today.onTime");
  const totals = figures(day, rules, now);
  const week = orders.filter((o) => inWeek(o, weekStart(now.day)));
  const onTime = onTimeRate(week);
  const count = (n: number) => <span key={n} data-count="" className="tabular-nums">{n}</span>;
  const share = totals.total ? Math.round((100 * totals.delivered) / totals.total) : 0;
  return (
    <>
      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_17rem]">
        <section className={card}>
          <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
            <T k="pages.today.chart" as="h2" className={heading} />
            <span className="flex gap-4 text-[length:var(--size-small)] text-ink-soft">
              <span className="flex items-center gap-1.5"><i className="size-2.5 rounded-sm bg-accent" /><T k="chart.delivered" /></span>
              <span className="flex items-center gap-1.5"><i className="size-2.5 rounded-sm bg-sun" /><T k="chart.late" /></span>
            </span>
          </div>
          <LineChart points={series(orders, workedDays(orders, now.day, 9), rules, now)} />
        </section>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
          <DeepCard title={<T k={waiting ? "pages.today.assignTitle" : "pages.today.allGivenTitle"} />}
            line={waiting ? <>{waiting} <T k={waiting === 1 ? "pages.home.preview.promoOne" : "pages.home.preview.promoMany"} /></> : <T k="pages.today.allGiven" />}>
            {waiting > 0 && (
              <button type="button" onClick={() => document.getElementById("waiting")?.scrollIntoView()}
                className="mt-4 inline-flex items-center gap-2 rounded-full bg-surface px-4 py-2 text-sm font-medium text-deep">
                <Icon name="arrow" size={15} />
                <T k="pages.today.assignNow" />
              </button>
            )}
          </DeepCard>
          <section className={card}>
            <T k="pages.today.week" as="h2" className={`${heading} mb-3`} />
            <BarChart points={series(orders, workedDays(week, now.day, 7), rules, now)} />
          </section>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <section className={`${card} flex flex-col items-center text-center`}>
          <Gauge value={onTime} label={onTimeWord} className="w-40" />
          <p className="mt-1 font-display text-2xl font-semibold leading-none">{count(onTime ?? 0)}%</p>
          <T k="pages.today.onTime" as="p" className="mt-1 text-[length:var(--size-small)] text-ink-soft" />
        </section>
        <section className={`${card} flex items-center justify-between gap-4`}>
          <div>
            <T k="pages.today.total" as="h2" className={heading} />
            <p className="mt-2 font-display text-3xl font-semibold leading-none">{count(totals.total)}</p>
            <p className="mt-2 text-[length:var(--size-small)] tabular-nums text-ink-soft">{totals.open} <T k="pages.today.stillOpen" /></p>
          </div>
          <Donut done={totals.delivered} total={totals.total} className="size-20" />
        </section>
        <section className={`${card} flex flex-col justify-center`}>
          <T k="pages.today.done" as="h2" className={heading} />
          <p className="mt-2 font-display text-3xl font-semibold leading-none">
            {count(totals.delivered)}<span className="text-base font-normal text-ink-soft"> / {totals.total}</span>
          </p>
          <div className="mt-3 h-2.5 overflow-hidden rounded-full bg-accent-soft" aria-hidden="true">
            <div className="h-full rounded-full bg-accent" style={{ width: `${share}%` }} />
          </div>
        </section>
      </div>
    </>
  );
}
