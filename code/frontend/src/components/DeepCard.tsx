import { type ReactNode } from "react";

/** The template's solid indigo card: a white headline, a small muted line, and what to do about it. */
export default function DeepCard({ title, line, children, compact = false, className = "" }: {
  title: ReactNode;
  line?: ReactNode;
  children?: ReactNode;
  compact?: boolean;
  className?: string;
}) {
  return (
    <div className={`rounded bg-deep text-deep-ink shadow-card ${compact ? "p-3.5" : "p-6"} ${className}`}>
      <p className={`font-display font-semibold leading-snug ${compact ? "text-sm" : "text-[length:var(--size-h3)]"}`}>{title}</p>
      {line && <p className={`mt-2 leading-relaxed text-deep-ink/75 ${compact ? "text-[length:0.6875rem]" : "text-sm"}`}>{line}</p>}
      {children}
    </div>
  );
}
