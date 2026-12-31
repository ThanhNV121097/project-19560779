import { Link } from "react-router-dom";
import { useContent } from "../editable";
import { byDeadline, driverRows, statusOf, type Account, type Clock, type Order, type Rules } from "../lib/orders";
import Avatar from "./Avatar";
import Grid from "./Grid";

/** Which driver has what: one card a driver, their open stops and the one due first. */
export default function DriverCards({ orders, accounts, rules, now }: { orders: readonly Order[]; accounts: readonly Account[]; rules: Rules; now: Clock }) {
  const words = useContent<Record<string, string>>("pages.today.card");
  const rows = driverRows(orders, accounts, rules, now);
  return (
    <Grid count={rows.length} max={4} phone={1}>
      {rows.map((r) => {
        const next = orders.filter((o) => o.driverId === r.id && statusOf(o) !== "delivered").sort(byDeadline(rules))[0];
        return (
          <Link key={r.id} to={`/orders?driverId=${r.id}`} className="block h-full rounded bg-surface p-4 shadow-soft transition-shadow hover:shadow-card">
            <span className="flex items-center gap-3">
              <Avatar name={r.name} />
              <span className="min-w-0">
                <span className="line-clamp-1 break-all text-sm font-semibold">{r.name}</span>
                <span className="block text-[length:var(--size-small)] tabular-nums text-ink-soft">
                  {r.open} {words.open}, {r.delivered} {words.delivered}
                </span>
              </span>
            </span>
            <span className="mt-3 line-clamp-2 break-words text-[length:var(--size-small)] text-ink-soft">
              {next ? `${words.next} ${next.code}${next.dueBy ? `, ${words.by} ${next.dueBy}` : ""}` : words.clear}
            </span>
            {r.lateNow > 0 && (
              <span className="mt-2 inline-block rounded-full bg-sun-soft px-2.5 py-1 text-[length:var(--size-small)] font-medium tabular-nums">
                {r.lateNow} {words.late}
              </span>
            )}
          </Link>
        );
      })}
    </Grid>
  );
}
