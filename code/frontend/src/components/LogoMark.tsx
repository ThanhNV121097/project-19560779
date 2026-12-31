/** The mark: the template's two stacked rounded squares, the front one ticked off. */
export default function LogoMark({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={`text-accent ${className}`} aria-hidden="true" fill="currentColor">
      <rect x="2" y="2" width="21" height="21" rx="7" opacity="0.35" />
      <rect x="8" y="8" width="22" height="22" rx="7" />
      <path d="M13.5 19.4l3.8 3.8 7.2-7.6" className="stroke-accent-ink" fill="none" strokeWidth="2.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
