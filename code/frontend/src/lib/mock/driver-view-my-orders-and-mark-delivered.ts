/** Mock of the driver's delivery calls: replaced by POST /v1/orders/{id}/deliver and /undeliver. */
import { saveOrder } from "../board";
import { deliver, undoDeliver, type Clock, type Order, type Rules } from "../orders";

const SENDING_MS = 700;

/** A press takes a moment, and fails the way a phone without signal does. */
async function send(order: Order): Promise<void> {
  await new Promise((resolve) => window.setTimeout(resolve, SENDING_MS));
  if (!navigator.onLine) throw new Error("offline");
  await saveOrder(order);
}

export function sendDeliver(o: Order, rules: Rules, now: Clock): Promise<void> {
  return send(deliver(o, rules, now));
}

export function sendUndo(o: Order, rules: Rules, now: Clock): Promise<void> {
  return send(undoDeliver(o, rules, now));
}
