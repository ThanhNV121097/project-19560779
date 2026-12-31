import { useParams } from "react-router-dom";
import { useContent } from "../editable";
import { useRecord } from "../data";
import { saveOrder, useBoard } from "../lib/board";
import { useAdminNav } from "../lib/nav";
import { deliver, minutesOver, statusOf, undoDeliver, type Order } from "../lib/orders";
import { useRecordMeta } from "../seo";
import { Button, Panel } from "../components/admin";
import RecordPage from "../components/admin/RecordPage";
import Logo from "../components/Logo";
import OrderBadge from "../components/OrderBadge";

/** One order, open: its fields, where it stands, and the delivered mark. */
export default function OrderRecord() {
  const { id } = useParams();
  const { item } = useRecord<Order>("orders", id);
  useRecordMeta(item ? { name: item.code, fact: item.customer } : null);
  const words = useContent<Record<string, string>>("pages.order");
  const nav = useAdminNav();
  const { accounts, rules, now } = useBoard();
  const driver = accounts.find((a) => a.id === item?.driverId)?.name;
  const over = item ? minutesOver(item, rules, now) : 0;

  return (
    <RecordPage collection="orders" id={id} nav={nav} brand={<Logo />} title={words.title} backTo="/orders">
      {item && (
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
      )}
    </RecordPage>
  );
}
