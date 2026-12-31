import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import type { Order } from "../lib/orders";

/** A short list of orders that need something done, with that something at the end of each row. */
export default function OrderQueue({ id, title, empty, orders, aside }: {
  id: string;
  title: ReactNode;
  empty: ReactNode;
  orders: readonly Order[];
  aside: (order: Order) => ReactNode;
}) {
  return (
    <section id={id} className="rounded bg-surface p-5 shadow-soft">
      <h2 className="flex items-center justify-between gap-3 text-[length:var(--size-h3)] leading-tight">
        {title}
        <span className="rounded-full bg-accent-soft px-2.5 py-1 text-sm leading-none tabular-nums text-accent">{orders.length}</span>
      </h2>
      {orders.length === 0 ? (
        <p className="mt-4 text-sm text-ink-soft">{empty}</p>
      ) : (
        <ul className="mt-2 divide-y divide-line">
          {orders.map((o) => (
            <li key={o.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
              <div className="min-w-0 flex-1 basis-44">
                <Link to={`/orders/${o.id}`} className="line-clamp-2 break-words text-sm font-semibold hover:text-accent">
                  <span className="tabular-nums">{o.code}</span> · {o.customer}
                </Link>
                <p className="line-clamp-2 break-words text-[length:var(--size-small)] text-ink-soft">{o.address}</p>
              </div>
              {aside(o)}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
