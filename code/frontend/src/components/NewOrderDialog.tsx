import { useContent } from "../editable";
import { businessNow } from "../lib/format";
import { useNextOrderCode } from "../lib/manager-orders-add-edit-and-assign-to-drivers";
import { createOrder } from "../lib/orderWrites";
import type { Account, Clock, Rules } from "../lib/orders";
import { blankOrder } from "./OrderFields";
import OrderFormDialog from "./OrderFormDialog";

/**
 * The manager types a new order in; it can leave with a driver already. The title's code is only the server's
 * preview, read when the dialog opens: the code is given when the order is saved.
 */
export default function NewOrderDialog({ drivers, onClose, onSaved }: {
  /** Not read: the Today board still passes its own guess; the preview comes from the server. */
  code?: string;
  rules?: Rules;
  now?: Clock;
  drivers: readonly Account[];
  onClose: () => void;
  /** The code the order was really given. */
  onSaved: (code: string) => void;
}) {
  const words = useContent<Record<string, string>>("newOrder");
  const preview = useNextOrderCode();
  return (
    <OrderFormDialog title={preview ? `${words.title} ${preview}` : words.title} initial={blankOrder(businessNow().day)} drivers={drivers}
      submitLabel={words.save} cancelLabel={words.cancel} onClose={onClose}
      onSubmit={async (v) => { const saved = await createOrder(v); onSaved(saved.code); }} />
  );
}
