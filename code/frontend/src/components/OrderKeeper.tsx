import { useEffect } from "react";
import { saveOrder, useBoard } from "../lib/board";
import { normalise } from "../lib/orders";

/** Keeps each order's status and late flag true as drivers are set and time passes. */
export default function OrderKeeper() {
  const { orders, rules, now } = useBoard();
  useEffect(() => {
    for (const order of orders) {
      const next = normalise(order, rules, now);
      if (next) void saveOrder(next);
    }
  }, [orders, rules, now]);
  return null;
}
