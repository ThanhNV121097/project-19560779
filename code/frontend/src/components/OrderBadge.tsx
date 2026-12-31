import { useContent } from "../editable";
import { isLate, statusOf, type Clock, type Order, type Rules } from "../lib/orders";
import { Badge } from "./admin";
import StatusTag from "./StatusTag";

/** An order's state in the management screens. Late is the board's yellow tag: the kit has no yellow mark. */
export default function OrderBadge({ order, rules, now }: { order: Order; rules: Rules; now: Clock }) {
  const words = useContent<Record<string, string>>("status");
  const status = statusOf(order);
  if (isLate(order, rules, now)) return <StatusTag order={order} rules={rules} now={now} brief />;
  return <Badge tone={status === "delivered" ? "good" : status === "waiting" ? "warn" : "neutral"}>{words[status]}</Badge>;
}
