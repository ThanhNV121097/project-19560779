import { isLate, statusOf, type Account, type Clock, type Order, type Rules } from "./orders";

/** The ten columns of both CSV files, in order; the page's words name each one. */
export const EXPORTED = ["code", "date", "dueBy", "customer", "address", "items", "driver", "status", "late", "notes"] as const;

/** Orders as the file reads them: the driver's name and the status label, never ids or codes. */
export function exportRows(
  orders: readonly Order[],
  accounts: readonly Account[],
  words: Record<string, string>,
  status: Record<string, string>,
  rules: Rules,
  now: Clock,
) {
  return orders.map((o) => ({
    code: o.code,
    date: o.date,
    dueBy: o.dueBy ?? "",
    customer: o.customer,
    address: o.address,
    items: o.items ?? "",
    driver: accounts.find((a) => a.id === o.driverId)?.name ?? "",
    status: status[statusOf(o)],
    late: isLate(o, rules, now) ? words.yes : words.no,
    notes: o.notes ?? "",
  }));
}
