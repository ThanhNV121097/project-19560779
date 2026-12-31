import { useNavigate, useParams } from "react-router-dom";
import { useContent } from "../editable";
import { useRecord } from "../data";
import { useBoard } from "../lib/board";
import { useAdminNav } from "../lib/nav";
import type { Order } from "../lib/orders";
import { useRecordMeta } from "../seo";
<<<<<<< refs/heads/feature/order-record-delete-and-delivery-panel-ui
import RecordPage from "../components/admin/RecordPage";
import DeleteOrderDialog from "../components/DeleteOrderDialog";
import Logo from "../components/Logo";
import OrderStatePanel from "../components/OrderStatePanel";
=======
import { Breadcrumb, Button, Empty, Panel } from "../components/admin";
import DashboardLayout from "../components/DashboardLayout";
import Logo from "../components/Logo";
import OrderBadge from "../components/OrderBadge";
import OrderEditor from "../components/OrderEditor";
>>>>>>> refs/heads/main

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
<<<<<<< refs/heads/feature/order-record-delete-and-delivery-panel-ui

  return (
    <RecordPage collection="orders" id={id} nav={nav} brand={<Logo />} title={words.title} backTo="/orders"
      removeDialog={(p) => <DeleteOrderDialog row={p.row} onClose={p.onClose} onDone={p.onDone} />}>
      {item && <OrderStatePanel order={item} driverName={driver} rules={rules} now={now} />}
    </RecordPage>
=======
  const over = item ? minutesOver(item, rules, now) : 0;
  const drivers = accounts.filter((a) => a.role === "driver");

  return (
    <DashboardLayout title={words.title} nav={nav} brand={<Logo />}>
      <Breadcrumb trail={[{ label: words.title, to: "/orders" }, ...(item ? [{ label: item.code }] : [])]} />
      {item ? (
        <>
          {/* Keyed on the order, so another order's page starts from ITS values and not what was typed here. */}
          <OrderEditor key={item.id} item={item} drivers={drivers} />
          <Panel title={words.state}>
            <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
              <div className="flex flex-wrap items-center gap-3">
                <OrderBadge order={item} />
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
>>>>>>> refs/heads/main
  );
}
