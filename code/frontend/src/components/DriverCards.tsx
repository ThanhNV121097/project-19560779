import { Link } from "react-router-dom";
import { useContent } from "../editable";
import { shortDay } from "../lib/board";
import type { TodayView } from "../lib/today";
import Avatar from "./Avatar";
import BoardStatusTag from "./BoardStatusTag";
import Grid from "./Grid";
import Icon from "./Icon";

/** Which driver has which order: one card a driver, every stop of theirs today, in the order the server listed them. */
export default function DriverCards({ view }: { view: TodayView }) {
  const words = useContent<Record<string, string>>("pages.today.card");
  const byId = new Map(view.orders.map((o) => [o.id, o]));
  return (
    <Grid count={view.drivers.length} max={4} phone={1}>
      {view.drivers.map((d) => {
        const stops = d.orderIds.flatMap((id) => byId.get(id) ?? []);
        return (
          <div key={d.id} data-testid={`driver-${d.id}`} className="h-full rounded bg-surface p-4 shadow-soft">
            <Link to={`/orders?driverId=${d.id}&date=${view.today}`} className="flex items-center gap-3 hover:text-accent">
              <Avatar name={d.name} />
              <span className="min-w-0 flex-1">
                <span className="block break-words text-sm font-semibold">{d.name}</span>
                <span className="block text-[length:var(--size-small)] tabular-nums text-ink-soft">
                  {d.open} {words.open}, {d.delivered} {words.delivered}
                </span>
              </span>
              <Icon name="arrow" size={15} className="text-ink-soft" />
            </Link>
            {stops.length === 0 ? (
              <p className="mt-3 text-[length:var(--size-small)] text-ink-soft">{words.clear}</p>
            ) : (
              <ul className="mt-3 divide-y divide-line border-t border-line">
                {stops.map((o) => {
                  const when = o.dueBy ? `${words.by} ${o.dueBy}` : words.anyTime;
                  return (
                    <li key={o.id} className="py-2.5">
                      <Link to={`/orders/${o.id}`} className="block break-words text-sm font-medium hover:text-accent">
                        <span className="tabular-nums">{o.code}</span> · {o.customer}
                      </Link>
                      <span className="mt-1 flex flex-wrap items-center justify-between gap-2">
                        <span className="text-[length:var(--size-small)] tabular-nums text-ink-soft">
                          {o.date < view.today ? `${shortDay(o.date)}, ${when}` : when}
                        </span>
                        <BoardStatusTag order={o} />
                      </span>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        );
      })}
    </Grid>
  );
}
