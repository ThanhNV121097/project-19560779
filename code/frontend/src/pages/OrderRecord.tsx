import { useNavigate, useParams } from "react-router-dom";
import { useContent } from "../editable";
import { useRecord } from "../data";
import { saveOrder, useBoard } from "../lib/board";
import { useAdminNav } from "../lib/nav";
import { deliver, minutesOver, statusOf, undoDeliver, type Order } from "../lib/orders";
import { useRecordMeta } from "../seo";
import { Breadcrumb, Button, Empty, Panel } from "../components/admin";
import DashboardLayout from "../components/DashboardLayout";
import Logo from "../components/Logo";
import OrderBadge from "../components/OrderBadge";
import OrderEditor from "../components/OrderEditor";

/** One order, open: its fields, where it stands, and the delivered mark. */
export default function OrderRecord() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { item, loading } = useRecord<Order>("orders", id);
  useRecordMeta(item ? { name: item.code, fact: item.customer } : null);
  const words = useContent<Record<string, string>>("pages.order");
  const nav = useAdminNav();
  const { accounts, rules, now } = useBoard();
  const driver = accounts.find((a) => a.id === item?.driverId)?.name;
  const over = item ? minutesOver(item, rules, now) : 0;
  const drivers = accounts.filter((a) => a.role === "driver");

  return (
    <DashboardLayout title={words.title} nav={nav} brand={<Logo />}>
      <Breadcrumb trail={[{ label: words.title, to: "/orders" }, ...(item ? [{ label: item.code }] : [])]} />
      {item ? (
        <>
          {/* Keyed on the order, so another order's page starts from ITS values and not what was typed here. */}
          <OrderEditor key={item.id} item={item} drivers={drivers} rules={rules} now={now} />
          <Panel title={words.state}>
            <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
              <div className="flex flex-wrap items-center gap-3">
                <OrderBadge order={item} rules={rules} now={now} />
                <span className="break-words">{driver ?? words.noDriver}</span>
                {over > 0 && <span className="tabular-nums text-ink-soft">{over} {words.past}</span>}
              </div>
              {statusOf(item) === "delivered" ? (
                <Button icon="returns" onClick={() => void saveOrder(undoDeliver(item, rules, now))}>{words.undo}</Button>
              ) : item.driverId ? (
                <Button kind="primary" icon="done" onClick={() => void saveOrder(deliver(item, rules, now))}>{words.mark}</Button>
              ) : (
                <span className="text-ink-soft">{words.needsDriver}</span>
              )}
            </div>
          </Panel>
        </>
      ) : !loading && (
        <Empty title={words.missing} note={words.missingNote}
          action={<Button onClick={() => navigate("/orders")}>{words.back}</Button>} />
      )}
    </DashboardLayout>
  );
}
