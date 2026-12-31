/** The records the board reads, the clock it reads them by, and the one way it changes an order. */
import { useEffect, useState } from "react";
import { saveRecord, useCollection, useRecord, type Row } from "../data";
import { useContent } from "../editable";
import { businessNow, formatDate } from "./format";
import { useSession } from "./session";
import { addDays, DEFAULT_RULES, type Account, type Clock, type DayPoint, type Order, type Rules } from "./orders";

export function useRules(): Rules {
  const { item } = useRecord<Rules & { id: string }>("settings", "rules");
  return item ? { graceMinutes: Number(item.graceMinutes), dayCutoff: item.dayCutoff } : DEFAULT_RULES;
}

/** The business's own clock, read again every minute. The server decides what is late; this only draws times. */
function useClock(): Clock {
  const [, tick] = useState(0);
  useEffect(() => {
    const timer = window.setInterval(() => tick((n) => n + 1), 60_000);
    return () => {
      window.clearInterval(timer);
    };
  }, []);
  return businessNow();
}

export function useAccounts() {
  return useCollection<Account>("accounts", { pageSize: 500 }).items;
}

export function useBoard() {
  const orders = useCollection<Order>("orders", { pageSize: 5000 });
  const accounts = useAccounts();
  const rules = useRules();
  const now = useClock();
  return { orders: orders.items, accounts, rules, now, loading: orders.loading };
}

/** The account of whoever is signed in. */
export function useMe(accounts: readonly Account[]): Account | undefined {
  const session = useSession();
  const email = session?.email.toLowerCase();
  return accounts.find((a) => a.email.toLowerCase() === email);
}

interface Sample {
  codes: string[];
  delivered: number[];
  late: number[];
  lateNow: number;
  total: number;
}

/** Made-up days ending today, for pictures of the board shown to someone who may not read the records. */
export function useExample(): { sample: Sample; points: DayPoint[] } {
  const sample = useContent<Sample>("pages.home.preview.sample");
  const { day } = businessNow();
  const points = sample.delivered.map((delivered, i) => (
    { day: addDays(day, i + 1 - sample.delivered.length), delivered, late: sample.late[i] ?? 0 }
  ));
  return { sample, points };
}

export function saveOrder(order: Order) {
  return saveRecord("orders", order as unknown as Row);
}

/** The words after a late count: "1 past its time", "2 past their time". */
export const lateWords = (n: number) => (n === 1 ? "chips.late.lineOne" : "chips.late.line");

/** "31 Dec" and "Thu", for a chart's axis. */
export const shortDay = (day: string) => formatDate(day, "medium").replace(/\s\d{4}$/, "");
export const weekday = (day: string) => formatDate(day, "long").slice(0, 3);
