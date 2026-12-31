/** The records the board reads, the clock it reads them by, and the one way it changes an order. */
import { useEffect, useState } from "react";
import { saveRecord, useCollection, useRecord, type Row } from "../data";
import { useDemo } from "./demo";
import { businessNow, formatDate } from "./format";
import { useSession } from "./session";
import { DEFAULT_RULES, sampleDay, type Account, type Clock, type Order, type Rules } from "./orders";

/** The hour the sample orders are read at, so the sample day has late, open and delivered ones. */
export const SAMPLE_TIME = "13:20";

export function useRules(): Rules {
  const { item } = useRecord<Rules & { id: string }>("settings", "rules");
  return item ? { graceMinutes: Number(item.graceMinutes), dayCutoff: item.dayCutoff } : DEFAULT_RULES;
}

/** While only the sample records have something for "today", the board reads their day. */
function useClock(orders: readonly Order[]): Clock {
  const demo = useDemo();
  const [, tick] = useState(0);
  useEffect(() => {
    const timer = window.setInterval(() => tick((n) => n + 1), 60_000);
    return () => {
      window.clearInterval(timer);
    };
  }, []);
  const real = businessNow();
  const sample = sampleDay(orders);
  const useSample = sample && (demo || !orders.some((o) => o.date === real.day));
  return useSample ? { day: sample, time: SAMPLE_TIME } : real;
}

export function useAccounts() {
  return useCollection<Account>("accounts", { pageSize: 500 }).items;
}

export function useBoard() {
  const orders = useCollection<Order>("orders", { pageSize: 5000 });
  const accounts = useAccounts();
  const rules = useRules();
  const now = useClock(orders.items);
  return { orders: orders.items, accounts, rules, now, loading: orders.loading };
}

/** The account of whoever is signed in. */
export function useMe(accounts: readonly Account[]): Account | undefined {
  const session = useSession();
  const email = session?.email.toLowerCase();
  return accounts.find((a) => a.email.toLowerCase() === email);
}

export function saveOrder(order: Order) {
  return saveRecord("orders", order as unknown as Row);
}

/** "31 Dec" and "Thu", for a chart's axis. */
export const shortDay = (day: string) => formatDate(day, "medium").replace(/\s\d{4}$/, "");
export const weekday = (day: string) => formatDate(day, "long").slice(0, 3);
