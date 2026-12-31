import { useContent } from "../editable";
import { isLate, minutesOver, statusOf, type Clock, type Order, type Rules } from "../lib/orders";
import Icon from "./Icon";

/**
 * An order's state as a word with its mark; late says by how long, unless `brief`.
 * Given no rules and clock it reads the server's own flag and figure (`late`, `minutesPast`).
 */
export default function StatusTag({ order, rules, now, brief = false }: { order: Order; rules?: Rules; now?: Clock; brief?: boolean }) {
  const words = useContent<Record<string, string>>("status");
  const status = statusOf(order);
  const late = rules && now ? isLate(order, rules, now) : order.late === "overdue";
  const over = rules && now ? minutesOver(order, rules, now) : (order.minutesPast ?? 0);
  const [tone, icon, text] = late
    ? (["bg-sun-soft", "alert", status === "delivered" ? words.deliveredLate : words.late] as const)
    : status === "delivered"
      ? (["bg-mint-soft", "done", words.delivered] as const)
      : status === "assigned"
        ? (["bg-accent-soft", "shipping", words.assigned] as const)
        : (["bg-wash", "account", words.waiting] as const);
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-[length:var(--size-small)] font-medium text-ink ${tone}`}>
      <Icon name={icon} size={13} />
      {text}
      {!brief && over > 0 && <span className="tabular-nums">+{over} {words.minutes}</span>}
    </span>
  );
}
