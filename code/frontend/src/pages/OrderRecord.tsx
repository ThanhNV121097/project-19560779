import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useContent } from "../editable";
import { useRecord, type Row } from "../data";
import { useBoard } from "../lib/board";
import { useAdminNav } from "../lib/nav";
import type { Order } from "../lib/orders";
import { useRecordMeta } from "../seo";
import { Breadcrumb, Button, Empty } from "../components/admin";
import DashboardLayout from "../components/DashboardLayout";
import DeleteOrderDialog from "../components/DeleteOrderDialog";
import Logo from "../components/Logo";
import OrderEditor from "../components/OrderEditor";
import OrderStatePanel from "../components/OrderStatePanel";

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
  const [deleting, setDeleting] = useState(false);
  const drivers = accounts.filter((a) => a.role === "driver");

  return (
    <DashboardLayout title={words.title} nav={nav} brand={<Logo />}>
      <Breadcrumb trail={[{ label: words.title, to: "/orders" }, ...(item ? [{ label: item.code }] : [])]} />
      {item ? (
        <>
          {/* Keyed on the order, so another order's page starts from ITS values and not what was typed here. */}
          <OrderEditor key={item.id} item={item} drivers={drivers} onDelete={() => setDeleting(true)} />
          <OrderStatePanel order={item} driverName={driver} rules={rules} now={now} />
          {deleting && (
            <DeleteOrderDialog row={item as unknown as Row} onClose={() => setDeleting(false)}
              onDone={() => navigate("/orders")} />
          )}
        </>
      ) : !loading && (
        <Empty title={words.missing} note={words.missingNote}
          action={<Button onClick={() => navigate("/orders")}>{words.back}</Button>} />
      )}
    </DashboardLayout>
  );
}
