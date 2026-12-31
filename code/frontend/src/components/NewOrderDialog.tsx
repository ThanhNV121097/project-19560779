import { useContent } from "../editable";
import { createOrder } from "../lib/orderWrites";
import type { Account, Clock, Rules } from "../lib/orders";
import { blankOrder } from "./OrderFields";
import OrderFormDialog from "./OrderFormDialog";

/** The manager types a new order in; it can leave with a driver already. `code` is only a preview: the code is given when it is saved. */
export default function NewOrderDialog({ code, drivers, rules, now, onClose, onSaved }: {
  code: string;
  drivers: readonly Account[];
  rules: Rules;
  now: Clock;
  onClose: () => void;
  /** The code the order was really given. */
  onSaved: (code: string) => void;
}) {
  const words = useContent<Record<string, string>>("newOrder");
  return (
    <OrderFormDialog title={`${words.title} ${code}`} initial={blankOrder(now.day)} drivers={drivers}
      submitLabel={words.save} cancelLabel={words.cancel} onClose={onClose}
      onSubmit={async (v) => { const saved = await createOrder(v, rules, now); onSaved(saved.code); }} />
  );
}
