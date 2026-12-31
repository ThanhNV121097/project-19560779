import { useEffect, useRef } from "react";
import { useContent } from "../editable";
import { movement } from "../motion";
import { weekday } from "../lib/board";
import type { DayPoint } from "../lib/orders";

/** Thin paired bars, one pair a day: delivered and late. */
export default function BarChart({ points, compact = false }: { points: readonly DayPoint[]; compact?: boolean }) {
  const label = useContent("chart.bars");
  const box = useRef<HTMLDivElement>(null);
  const max = Math.max(1, ...points.map((p) => p.delivered));
  useEffect(() => {
    if (movement() === "still") return;
    box.current?.querySelectorAll<HTMLElement>("[data-bar]").forEach((bar, i) =>
      bar.animate?.([{ transform: "scaleY(0)" }, { transform: "none" }],
        { duration: 600, delay: 200 + i * 30, easing: "cubic-bezier(0.2, 0.7, 0.2, 1)", fill: "backwards" }));
  }, [points.length]);
  return (
    <div ref={box} role="img" aria-label={label} className={`flex items-stretch justify-between gap-2 ${compact ? "h-16" : "h-32"}`}>
      {points.map((p) => (
        <div key={p.day} className="flex min-w-0 flex-1 flex-col items-center gap-1">
          <div className="flex w-full flex-1 items-end justify-center gap-0.5">
            <span data-bar="" className="block w-1.5 origin-bottom rounded-full bg-accent" style={{ height: `${(100 * p.delivered) / max}%` }} />
            <span data-bar="" className="block w-1.5 origin-bottom rounded-full bg-sun" style={{ height: `${(100 * p.late) / max}%` }} />
          </div>
          <span className="text-[length:0.625rem] leading-none text-ink-soft">{weekday(p.day)}</span>
        </div>
      ))}
    </div>
  );
}
