import { useState, type FormEvent } from "react";
import { useContent } from "../editable";
import { updateOrder } from "../lib/orderWrites";
import { statusOf, type Account, type Order } from "../lib/orders";
import { Button, Notice, PageHeader, Panel } from "./admin";
import OrderFields, {
  EDIT_REQUIRED, describeFailure, fromOrder, neededErrors, useNeeded, type OrderErrors, type OrderValues,
} from "./OrderFields";

/** One order's fields on its own page, with the Save that writes them. */
export default function OrderEditor({ item, drivers, onDelete }: {
  item: Order;
  drivers: readonly Account[];
  onDelete: () => void;
}) {
  const words = useContent<Record<string, string>>("pages.order");
  const status = useContent<Record<string, string>>("status");
  const needed = useNeeded(true);
  const [v, setV] = useState<OrderValues>(() => fromOrder(item));
  const [errors, setErrors] = useState<OrderErrors>({});
  const [saved, setSaved] = useState(false);
  const [failed, setFailed] = useState("");

  async function save(e: FormEvent) {
    e.preventDefault();
    const bad = neededErrors(v, EDIT_REQUIRED, needed);
    setErrors(bad);
    setSaved(false);
    setFailed("");
    if (Object.keys(bad).length > 0) return;
    try {
      await updateOrder(item.id, v);
      setSaved(true);
    } catch (err) {
      const f = describeFailure(err);
      setErrors(f.errors);
      setFailed(f.message);
    }
  }

  return (
    <form noValidate onSubmit={(e) => void save(e)} className="grid gap-4">
      <PageHeader title={item.code}
        actions={(
          <>
            <Button kind="danger" type="button" icon="remove" data-testid="delete-order" onClick={onDelete}>{words.delete}</Button>
            <Button kind="primary" type="submit" icon="check">{words.save}</Button>
          </>
        )} />
      {saved && <Notice tone="done" onClose={() => setSaved(false)}>{words.saved}</Notice>}
      {failed && <Notice tone="alert" onClose={() => setFailed("")}>{failed}</Notice>}
      <Panel>
        <OrderFields values={v} errors={errors} drivers={drivers} idPrefix="edit" status={status[statusOf(item)]}
          onChange={(key, value) => { setV((old) => ({ ...old, [key]: value })); setSaved(false); }} />
      </Panel>
    </form>
  );
}
