/** Stands in for DELETE /v1/orders/{id} and POST /v1/orders/{id}/deliver and /undo-delivery until the API lands; the backend step deletes it. */
import { deleteRecord } from "../../data";
import { saveOrder } from "../board";
import { deliver, minutesOver, statusOf, undoDeliver, type Clock, type Order, type Rules } from "../orders";

const LATENCY_MS = 150;
const wait = () => new Promise<void>((resolve) => { setTimeout(resolve, LATENCY_MS); });

export async function removeOrder(order: Order): Promise<void> {
  await wait();
  if (statusOf(order) === "delivered") throw new Error("A delivered order stays in the records.");
  await deleteRecord("orders", order.id);
}

export async function deliverOrder(order: Order, rules: Rules, now: Clock): Promise<Order> {
  await wait();
  if (!order.driverId) throw new Error("A driver is needed before an order can be marked delivered.");
  if (statusOf(order) === "delivered") return order;
  const next = deliver(order, rules, now);
  await saveOrder(next);
  return next;
}

export async function undoOrder(order: Order, rules: Rules, now: Clock): Promise<Order> {
  await wait();
  if (statusOf(order) !== "delivered") return order;
  const next = undoDeliver(order, rules, now);
  await saveOrder(next);
  return next;
}

/** The API sends `minutesPast` with the order: set only for an open late order dated today. */
export function minutesPast(order: Order, rules: Rules, now: Clock): number | null {
  return minutesOver(order, rules, now) || null;
}
