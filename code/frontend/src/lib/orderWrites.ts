/** The one door the order screens write through: POST and PUT /v1/orders. The server gives the code, decides the status and says why it refuses. */
import { ApiError, saveRecord, type Row } from "../data";
import type { Order } from "./orders";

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

const FIELDS: readonly (keyof OrderInput)[] = ["code", "customer", "address", "date", "dueBy", "items", "notes", "driverId"];

/** A refusal as the server worded it: a status, its message and, when it names one, the field. */
export class OrderRefusal extends Error {
  status: number;
  field?: keyof OrderInput;
  constructor(status: number, message: string, field?: keyof OrderInput) {
    super(message);
    this.status = status;
    this.field = field;
  }
}

/** A refused request becomes an OrderRefusal; a server that failed or could not be reached passes through as it is. */
function refuse(err: unknown): never {
  if (err instanceof ApiError && err.status >= 400 && err.status < 500) {
    const named = err.details[0]?.field as keyof OrderInput | undefined;
    throw new OrderRefusal(err.status, err.message, named && FIELDS.includes(named) ? named : undefined);
  }
  throw err;
}

/** The code is the server's: a preview sent back would only be ignored, so none is sent. */
export async function createOrder(input: OrderInput): Promise<Order> {
  const body: Partial<OrderInput> = { ...input };
  delete body.code;
  try {
    return (await saveRecord("orders", body as unknown as Row)) as unknown as Order;
  } catch (err) {
    return refuse(err);
  }
}

export async function updateOrder(id: string, input: OrderInput): Promise<Order> {
  try {
    return (await saveRecord("orders", { id, ...input } as unknown as Row)) as unknown as Order;
  } catch (err) {
    return refuse(err);
  }
}
