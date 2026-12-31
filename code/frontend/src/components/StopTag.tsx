import { useContent } from "../editable";
import type { Stop } from "../lib/my-stops";
import Icon from "./Icon";

/** A stop's state as a word with its mark. Late, and by how long, is the server's verdict. */
export default function StopTag({ order }: { order: Stop }) {
  const words = useContent<Record<string, string>>("status");
  const delivered = order.status === "delivered";
  const [tone, icon, text] = order.late === "overdue"
    ? (["bg-sun-soft", "alert", delivered ? words.deliveredLate : words.late] as const)
    : delivered
      ? (["bg-mint-soft", "done", words.delivered] as const)
      : (["bg-accent-soft", "shipping", words.assigned] as const);
  const over = delivered ? 0 : (order.minutesPast ?? 0);
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-[length:var(--size-small)] font-medium text-ink ${tone}`}>
      <Icon name={icon} size={13} />
      {text}
      {over > 0 && <span className="tabular-nums">+{over} {words.minutes}</span>}
    </span>
  );
}
