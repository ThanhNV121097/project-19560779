/** A ring filled to a share, for "how many of today's are done". */
export default function Donut({ done, total, className = "size-14", text = "text-[length:0.625rem]" }: { done: number; total: number; className?: string; text?: string }) {
  const share = total ? Math.round((100 * done) / total) : 0;
  return (
    <span className={`relative inline-flex shrink-0 items-center justify-center ${className}`}>
      <svg viewBox="0 0 36 36" className="absolute inset-0 h-full w-full -rotate-90" aria-hidden="true">
        <circle cx="18" cy="18" r="15" className="fill-none stroke-accent-soft" strokeWidth="5" />
        <circle cx="18" cy="18" r="15" className="fill-none stroke-accent" strokeWidth="5" pathLength="100" strokeDasharray={`${share} 100`} />
      </svg>
      <span className={`${text} font-semibold tabular-nums`}>{share}%</span>
    </span>
  );
}
