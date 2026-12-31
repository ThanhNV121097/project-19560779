import { useContent } from "../editable";
import type { BoardOrder } from "../lib/today";
import Icon from "./Icon";

/** An order's state as a word with its mark, read from the flag the server sent; late says by how long, unless `brief`. */
export default function BoardStatusTag({ order, brief = false }: { order: BoardOrder; brief?: boolean }) {
  const words = useContent<Record<string, string>>("status");
  const late = order.late === "overdue";
  const delivered = order.status === "delivered";
  const [tone, icon, text] = late
    ? (["bg-sun-soft", "alert", delivered ? words.deliveredLate : words.late] as const)
    : delivered
      ? (["bg-mint-soft", "done", words.delivered] as const)
      : order.status === "assigned"
        ? (["bg-accent-soft", "shipping", words.assigned] as const)
        : (["bg-wash", "account", words.waiting] as const);
  const over = brief || delivered ? 0 : order.minutesPast ?? 0;
  return (
    <span className={`inline-flex max-w-full shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-[length:var(--size-small)] font-medium text-ink ${tone}`}>
      <Icon name={icon} size={13} />
      {text}
      {over > 0 && <span className="tabular-nums">+{over} {words.minutes}</span>}
    </span>
  );
}
