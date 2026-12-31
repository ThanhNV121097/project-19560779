import { useEffect, useRef } from "react";
import { useContent } from "../editable";
import { movement } from "../motion";
import { shortDay } from "../lib/board";
import { niceMax, smoothPath, toPoints } from "../lib/chart";
import type { DayPoint } from "../lib/orders";

/** The template's two wavy lines: delivered in violet, late in yellow, over a thin grid. */
export default function LineChart({ points, compact = false }: { points: readonly DayPoint[]; compact?: boolean }) {
  const label = useContent("chart.label");
  const art = useRef<SVGSVGElement>(null);
  const max = niceMax(points.flatMap((p) => [p.delivered, p.late]));
  const ticks = [max, (max * 3) / 4, max / 2, max / 4, 0];
  const line = (of: (p: DayPoint) => number) => smoothPath(toPoints(points.map(of), max));
  useEffect(() => {
    if (movement() === "still") return;
    art.current?.animate?.(
      [{ clipPath: "inset(-8% 100% -8% 0)" }, { clipPath: "inset(-8% 0 -8% 0)" }],
      { duration: 1100, delay: 200, easing: "cubic-bezier(0.3, 0.6, 0.2, 1)", fill: "backwards" },
    );
  }, []);
  // Every other label once there are too many to sit side by side.
  const every = points.length > 6 ? 2 : 1;
  return (
    <div role="img" aria-label={label} className={compact ? "flex flex-1 flex-col text-ink-soft" : "text-ink-soft"}>
      <div className={`flex gap-2 ${compact ? "min-h-24 flex-1" : "h-44 sm:h-56"}`}>
        <div className={`flex w-5 shrink-0 flex-col justify-between text-right leading-none tabular-nums ${compact ? "text-[length:0.625rem]" : "text-[length:0.6875rem]"}`}>
          {ticks.map((t) => <span key={t}>{Math.round(t)}</span>)}
        </div>
        <div className="relative min-w-0 flex-1">
          <div className="absolute inset-0 flex flex-col justify-between py-1">
            {ticks.map((t) => <span key={t} className="block border-t border-line" />)}
          </div>
          <svg ref={art} viewBox="0 0 100 100" preserveAspectRatio="none" className="absolute inset-0 h-full w-full overflow-visible" aria-hidden="true">
            <path d={line((p) => p.late)} className="fill-none stroke-sun" strokeWidth={compact ? 2 : 3} strokeLinecap="round" vectorEffect="non-scaling-stroke" />
            <path d={line((p) => p.delivered)} className="fill-none stroke-accent" strokeWidth={compact ? 2 : 3} strokeLinecap="round" vectorEffect="non-scaling-stroke" />
          </svg>
        </div>
      </div>
      <div className={`ml-7 mt-2 flex justify-between ${compact ? "text-[length:0.625rem]" : "text-[length:0.6875rem]"}`}>
        {points.map((p, i) => (
          <span key={p.day} className={i % every === (points.length - 1) % every ? "" : "invisible w-0"}>{shortDay(p.day)}</span>
        ))}
      </div>
    </div>
  );
}
