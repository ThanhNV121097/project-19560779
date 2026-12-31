/**
 * The rules the server will own for creating and editing orders, played in the browser while there is no API.
 * The backend step deletes this file; lib/orderWrites.ts is the only importer.
 */
import { collections, saveRecord, type Row } from "../../data";
import { assign, type Account, type Clock, type Order, type Rules } from "../orders";

export interface OrderInput {
  code: string;
  customer: string;
  address: string;
  date: string;
  dueBy: string;
  items: string;
  notes: string;
  driverId: string;
}

/** A refusal as the API will word it: a status, a message and, for a 422, the field. */
export class OrderRefusal extends Error {
  status: number;
  field?: keyof OrderInput;
  constructor(status: number, message: string, field?: keyof OrderInput) {
    super(message);
    this.status = status;
    this.field = field;
  }
}

const LIMITS: readonly (readonly [keyof OrderInput, string, number])[] = [
  ["code", "Order", 12], ["customer", "Customer", 60], ["address", "Address", 120],
  ["items", "What is in it", 80], ["notes", "Note for the driver", 200],
];

const orders = () => (collections().orders ?? []) as unknown as Order[];
const accounts = () => (collections().accounts ?? []) as unknown as Account[];

/** One above the highest code in use; the first order ever is #1001. */
export function nextOrderCode(): string {
  const top = orders().reduce((max, o) => Math.max(max, Number(o.code.replace(/\D/g, "")) || 0), 1000);
  return `#${top + 1}`;
}

function tidy(input: OrderInput): OrderInput {
  return {
    code: input.code.trim(), customer: input.customer.trim(), address: input.address.trim(), date: input.date,
    dueBy: input.dueBy, items: input.items.trim(), notes: input.notes.trim(), driverId: input.driverId,
  };
}

function check(input: OrderInput, ownId: string): void {
  if (!input.customer) throw new OrderRefusal(422, "Customer is needed", "customer");
  if (!input.address) throw new OrderRefusal(422, "Address is needed", "address");
  for (const [field, label, max] of LIMITS) {
    if (input[field].length > max) throw new OrderRefusal(422, `${label} is at most ${max} characters`, field);
  }
  if (!/^\d{4}-\d{2}-\d{2}$/.test(input.date)) throw new OrderRefusal(422, "Delivery date must be a date", "date");
  if (input.dueBy && !/^([01]\d|2[0-3]):[0-5]\d$/.test(input.dueBy)) {
    throw new OrderRefusal(422, "Deliver by must be a time such as 14:30", "dueBy");
  }
  if (input.driverId && !accounts().some((a) => a.id === input.driverId && a.role === "driver")) {
    throw new OrderRefusal(422, "Choose one of the drivers", "driverId");
  }
  if (orders().some((o) => o.id !== ownId && o.code === input.code)) {
    throw new OrderRefusal(422, "Another order already has this number", "code");
  }
}

/** The code is given here, at save, so two dialogs that previewed the same number still get different ones. */
export async function createOrder(input: OrderInput, rules: Rules, now: Clock): Promise<Order> {
  const next = tidy({ ...input, code: nextOrderCode() });
  check(next, "");
  const base: Order = { id: "", ...next, status: "waiting" };
  return (await saveRecord("orders", assign(base, next.driverId, rules, now) as unknown as Row)) as unknown as Order;
}

export async function updateOrder(id: string, input: OrderInput, rules: Rules, now: Clock): Promise<Order> {
  const current = orders().find((o) => o.id === id);
  if (!current) throw new OrderRefusal(404, "This record is not here");
  const next = tidy(input);
  check(next, id);
  const delivered = current.status === "delivered";
  if (delivered && next.driverId !== (current.driverId ?? "")) {
    throw new OrderRefusal(409, "A delivered order cannot be reassigned. Undo the delivery first.", "driverId");
  }
  // The client never sets status or the late flag: they are worked out again here.
  const merged: Order = { ...current, ...next };
  const saved = delivered ? merged : assign(merged, next.driverId, rules, now);
  return (await saveRecord("orders", saved as unknown as Row)) as unknown as Order;
}
