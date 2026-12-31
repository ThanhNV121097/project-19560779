import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import Icon, { type IconName } from "./Icon";

const TONES = {
  sun: { box: "bg-sun-soft", disc: "bg-sun text-ink" },
  mint: { box: "bg-mint-soft", disc: "bg-mint text-accent-ink" },
  lilac: { box: "bg-accent-soft", disc: "bg-accent text-accent-ink" },
};

/** The template's pastel notification chip: a round icon, a bold title, a grey count line. */
export default function NoticeChip({ tone, icon, title, line, to, onClick, compact = false, tall = false }: {
  tone: keyof typeof TONES;
  icon: IconName;
  title: ReactNode;
  line: ReactNode;
  to?: string;
  onClick?: () => void;
  compact?: boolean;
  tall?: boolean;
}) {
  const body = (
    <>
      <span className={`inline-flex shrink-0 items-center justify-center rounded-full ${TONES[tone].disc} ${compact ? "size-6" : "size-9"}`}>
        <Icon name={icon} size={compact ? 13 : 17} />
      </span>
      <span className="min-w-0">
        <span className={`block font-semibold leading-tight ${compact ? "text-[length:var(--size-small)]" : "text-sm"}`}>{title}</span>
        <span className={`block leading-snug text-ink-soft ${compact ? "text-[length:0.6875rem]" : "text-[length:var(--size-small)]"}`}>{line}</span>
      </span>
    </>
  );
  const shape = tall ? "flex-col items-start justify-between gap-5 p-5 lg:min-h-44" : compact ? "items-center gap-2 px-2.5 py-2" : "items-center gap-3 px-4 py-3";
  const look = `flex h-full rounded-chip ${TONES[tone].box} ${shape}`;
  if (onClick) return <button type="button" onClick={onClick} data-tilt="" className={`${look} w-full text-left`}>{body}</button>;
  return to
    ? <Link to={to} data-tilt="" className={look}>{body}</Link>
    : <div data-tilt="" className={look}>{body}</div>;
}
