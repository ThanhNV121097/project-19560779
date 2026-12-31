import { useContent } from "../editable";
import { updateOrder } from "../lib/orderWrites";
import { statusOf, type Account, type Order } from "../lib/orders";
import { fromOrder } from "./OrderFields";
import OrderFormDialog from "./OrderFormDialog";

/** One order's fields in a dialog. Its status is shown and cannot be typed over. */
export default function EditOrderDialog({ order, drivers, onClose, onSaved }: {
  order: Order;
  drivers: readonly Account[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const words = useContent<Record<string, string>>("editOrder");
  const status = useContent<Record<string, string>>("status");
  return (
    <OrderFormDialog title={`${words.title} ${order.code}`} description={words.description}
      initial={fromOrder(order)} drivers={drivers} status={status[statusOf(order)]}
      submitLabel={words.save} cancelLabel={words.cancel} onClose={onClose}
      onSubmit={async (v) => { await updateOrder(order.id, v); onSaved(); }} />
  );
}
