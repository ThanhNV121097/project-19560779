import { useContent } from "../editable";
import { isLate, statusOf, type Clock, type Order, type Rules } from "../lib/orders";
import { Badge } from "./admin";

/** An order's state in the management screens: the word, with the kit's mark. */
export default function OrderBadge({ order, rules, now }: { order: Order; rules: Rules; now: Clock }) {
  const words = useContent<Record<string, string>>("status");
  const status = statusOf(order);
  if (isLate(order, rules, now)) return <Badge tone="danger">{status === "delivered" ? words.deliveredLate : words.late}</Badge>;
  return <Badge tone={status === "delivered" ? "good" : status === "waiting" ? "warn" : "neutral"}>{words[status]}</Badge>;
}
