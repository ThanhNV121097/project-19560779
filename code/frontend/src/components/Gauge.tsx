import { useEffect, useRef } from "react";
import { movement } from "../motion";

/** The template's gauge dial: a violet half-ring on a pale track, with an orange needle that swings to its value. */
export default function Gauge({ value, label, className = "" }: { value: number | null; label: string; className?: string }) {
  const at = Math.max(0, Math.min(100, value ?? 0));
  const needle = useRef<SVGGElement>(null);
  useEffect(() => {
    if (movement() === "still") return;
    needle.current?.animate?.(
      [{ transform: "rotate(0deg)" }, { transform: `rotate(${at * 1.8}deg)` }],
      { duration: 1200, delay: 450, easing: "cubic-bezier(0.34, 1.3, 0.5, 1)", fill: "backwards" },
    );
  }, [at]);
  const arc = "M 20 100 A 80 80 0 0 1 180 100";
  return (
    <svg viewBox="0 0 200 112" className={className} role="img" aria-label={`${label}: ${value === null ? "—" : `${at}%`}`}>
      <path d={arc} className="fill-none stroke-accent-soft" strokeWidth="20" />
      <path d={arc} className="fill-none stroke-accent" strokeWidth="20" pathLength="100" strokeDasharray={`${at} 100`} />
      <g ref={needle} style={{ transform: `rotate(${at * 1.8}deg)`, transformOrigin: "100px 100px" }}>
        <line x1="100" y1="100" x2="46" y2="100" className="stroke-needle" strokeWidth="5" strokeLinecap="round" />
        <circle cx="46" cy="100" r="8" className="fill-needle" />
      </g>
      <circle cx="100" cy="100" r="10" className="fill-ink" />
    </svg>
  );
}
