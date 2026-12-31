import { type ReactNode } from "react";
import { T } from "../editable";
import { useExample, useRules } from "../lib/board";
import LineChart from "./LineChart";
import NoticeChip from "./NoticeChip";

/** Beside the two account forms: what the board flags, on the template's lilac circle. No live figures, as nobody is signed in yet. */
export default function AuthScene({ children }: { children: ReactNode }) {
  const rules = useRules();
  const { points } = useExample();
  return (
    <div className="relative min-w-0">
      <div data-parallax="" aria-hidden="true" className="pointer-events-none absolute left-1/2 top-1/2 -ml-[13rem] -mt-[13rem] size-[26rem] rounded-full bg-circle lg:-ml-[21rem] lg:-mt-[21rem] lg:size-[42rem]" />
      <div className="relative mx-auto grid max-w-xl gap-3 py-6 sm:grid-cols-2 lg:gap-4 lg:py-0">
        <div className="sm:col-span-2 sm:mr-24">
          <NoticeChip tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<>{rules.graceMinutes} <T k="auth.scene.late" /></>} />
        </div>
        {/* Desktop only: it makes the panel tall enough to start just under the header. */}
        <div className="hidden rounded-chip border border-line bg-surface p-4 shadow-soft sm:col-span-2 sm:mx-10 lg:block">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <T k="auth.scene.chart" as="p" className="text-sm font-semibold" />
              <T k="auth.scene.example" className="rounded-full bg-sun-soft px-2 py-0.5 text-[length:0.6875rem] font-medium" />
            </div>
            <span className="flex gap-3 text-[length:0.625rem] text-ink-soft">
              <span className="flex items-center gap-1"><i className="size-2 rounded-sm bg-accent" /><T k="chart.delivered" /></span>
              <span className="flex items-center gap-1"><i className="size-2 rounded-sm bg-sun" /><T k="chart.late" /></span>
            </span>
          </div>
          <LineChart compact points={points} />
        </div>
        <div className="sm:col-span-2 sm:ml-16">{children}</div>
        <NoticeChip tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<T k="auth.scene.delivered" />} />
        <NoticeChip tone="lilac" icon="account" title={<T k="chips.waiting.title" />} line={<T k="auth.scene.waiting" />} />
      </div>
    </div>
  );
}
