import { useRef, useState } from "react";
import { useContent } from "../editable";
import { failureText, orderActions } from "../lib/order-record";
import { statusOf, type Order } from "../lib/orders";
import { Button, Notice, Panel } from "./admin";
import OrderBadge from "./OrderBadge";

/** "Where it stands": the order's status, its driver, how late it is, and the manager's delivered mark. All of it is the server's reading of the order. */
export default function OrderStatePanel({ order }: { order: Order }) {
  const words = useContent<Record<string, string>>("pages.order");
  const [sending, setSending] = useState(false);
  const [failed, setFailed] = useState("");
  const busy = useRef(false);
  const delivered = statusOf(order) === "delivered";
  const past = order.minutesPast;

  async function run(act: (o: Order) => Promise<Order>) {
    if (busy.current) return;
    busy.current = true;
    setSending(true);
    setFailed("");
    try {
      await act(order);
    } catch (e) {
      setFailed(failureText(e, words.failed));
    } finally {
      busy.current = false;
      setSending(false);
    }
  }

  return (
    <Panel title={words.state}>
      <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
        <div className="flex flex-wrap items-center gap-3">
          <OrderBadge order={order} />
          <span className="break-words">{order.driverName ?? words.noDriver}</span>
          {typeof past === "number" && <span className="tabular-nums text-ink-soft">{past} {words.past}</span>}
        </div>
        {delivered ? (
          <Button icon="returns" disabled={sending} onClick={() => void run(orderActions.undo)}>{sending ? words.undoing : words.undo}</Button>
        ) : order.driverId ? (
          <Button kind="primary" icon="done" disabled={sending} onClick={() => void run(orderActions.deliver)}>{sending ? words.marking : words.mark}</Button>
        ) : (
          <span className="text-ink-soft">{words.needsDriver}</span>
        )}
      </div>
      {failed && <div className="mt-4"><Notice tone="alert" onClose={() => setFailed("")}>{failed}</Notice></div>}
    </Panel>
  );
}
