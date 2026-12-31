import { useContent } from "../editable";
import { statusOf, type Order } from "../lib/orders";
import { Badge } from "./admin";
import StatusTag from "./StatusTag";

/** An order's state in the management screens, late or not as the server says. Late is the board's yellow tag: the kit has no yellow mark. */
export default function OrderBadge({ order }: { order: Order }) {
  const words = useContent<Record<string, string>>("status");
  const status = statusOf(order);
  if (order.late === "overdue") return <StatusTag order={order} brief />;
  return <Badge tone={status === "delivered" ? "good" : status === "waiting" ? "warn" : "neutral"}>{words[status]}</Badge>;
}
