/** The one place the order screens change an order's life: delete, deliver, undo. The server decides every outcome; nothing here uses the device's clock. */
import { deleteRecord, refetch } from "../data";
import { request } from "./site-data-from-the-database";
import type { Order } from "./orders";

/** DELETE /v1/orders/{id}: the server refuses a delivered order with its own words, which the dialog shows. */
export const deleteOrder = (order: Order): Promise<void> => deleteRecord("orders", order.id);

/** POST /v1/orders/{id}/<action> with no body; every screen reading orders asks again once it has succeeded. */
async function change(order: Order, action: "deliver" | "undo-delivery"): Promise<Order> {
  const next = await request<Order>("POST", `orders/${encodeURIComponent(order.id)}/${action}`);
  refetch("orders");
  return next;
}

export const orderActions = {
  deliver: (order: Order) => change(order, "deliver"),
  undo: (order: Order) => change(order, "undo-delivery"),
};

/** What the server said, or `fallback` when it said nothing a person can read. */
export function failureText(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}
