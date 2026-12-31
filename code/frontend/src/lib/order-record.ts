/** The one place the order page and the orders list change an order's life: delete, deliver, undo. */
import { deliverOrder, minutesPast, removeOrder, undoOrder } from "./mock/order-record-delete-and-delivery-panel";
import type { Clock, Order, Rules } from "./orders";

export const deleteOrder = (order: Order): Promise<void> => removeOrder(order);

/** What the server said, or `fallback` when it said nothing a person can read. */
export function failureText(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

export function orderActions(rules: Rules, now: Clock) {
  return {
    deliver: (order: Order) => deliverOrder(order, rules, now),
    undo: (order: Order) => undoOrder(order, rules, now),
    minutesPast: (order: Order) => minutesPast(order, rules, now),
  };
}
