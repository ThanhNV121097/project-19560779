import { Link } from "react-router-dom";
import { useContent } from "../editable";
import { shortDay } from "../lib/board";
import { byDeadline, driverRows, isLate, statusOf, type Account, type Clock, type Order, type Rules } from "../lib/orders";
import Avatar from "./Avatar";
import Grid from "./Grid";
import Icon from "./Icon";
import StatusTag from "./StatusTag";

/** Which driver has which order: one card a driver, every stop of theirs today. */
export default function DriverCards({ orders, accounts, rules, now }: { orders: readonly Order[]; accounts: readonly Account[]; rules: Rules; now: Clock }) {
  const words = useContent<Record<string, string>>("pages.today.card");
  const rows = driverRows(orders, accounts, rules, now);
  const due = byDeadline(rules);
  // Open stops first, by the time they are due; delivered ones after.
  const inTurn = (a: Order, b: Order) => Number(statusOf(a) === "delivered") - Number(statusOf(b) === "delivered") || due(a, b);
  const when = (o: Order) => (o.dueBy ? `${words.by} ${o.dueBy}` : words.anyTime);
  return (
    <Grid count={rows.length} max={4} phone={1}>
      {rows.map((r) => {
        const stops = orders.filter((o) => o.driverId === r.id).sort(inTurn);
        return (
          <div key={r.id} data-testid={`driver-${r.id}`} className="h-full rounded bg-surface p-4 shadow-soft">
            <Link to={`/orders?driverId=${r.id}&date=${now.day}`} className="flex items-center gap-3 hover:text-accent">
              <Avatar name={r.name} />
              <span className="min-w-0 flex-1">
                <span className="block break-words text-sm font-semibold">{r.name}</span>
                <span className="block text-[length:var(--size-small)] tabular-nums text-ink-soft">
                  {r.open} {words.open}, {r.delivered} {words.delivered}
                </span>
              </span>
              <Icon name="arrow" size={15} className="text-ink-soft" />
            </Link>
            {stops.length === 0 ? (
              <p className="mt-3 text-[length:var(--size-small)] text-ink-soft">{words.clear}</p>
            ) : (
              <ul className="mt-3 divide-y divide-line border-t border-line">
                {stops.map((o) => (
                  <li key={o.id} className="py-2.5">
                    <Link to={`/orders/${o.id}`} className="block break-words text-sm font-medium hover:text-accent">
                      <span className="tabular-nums">{o.code}</span> · {o.customer}
                    </Link>
                    <span className="mt-1 flex flex-wrap items-center justify-between gap-2">
                      <span className="text-[length:var(--size-small)] tabular-nums text-ink-soft">
                        {o.date < now.day ? `${shortDay(o.date)}, ${when(o)}` : when(o)}
                      </span>
                      {(statusOf(o) === "delivered" || isLate(o, rules, now)) && <StatusTag order={o} rules={rules} now={now} />}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        );
      })}
    </Grid>
  );
}
