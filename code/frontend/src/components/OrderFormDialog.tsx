import { useState, type FormEvent } from "react";
import { useContent } from "../editable";
import type { Account } from "../lib/orders";
import { Button, FormDialog, Notice } from "./admin";
import OrderFields, {
  ADD_REQUIRED, EDIT_REQUIRED, describeFailure, neededErrors, useNeeded, type OrderErrors, type OrderValues,
} from "./OrderFields";

/**
 * The dialog both order forms share. It stays open with what was typed when the save is refused,
 * and says why under the field and in a notice.
 */
export default function OrderFormDialog({ title, description, initial, drivers, status, submitLabel, cancelLabel, onSubmit, onClose }: {
  title: string;
  description?: string;
  initial: OrderValues;
  drivers: readonly Account[];
  /** The status label of an order being edited; left out when adding. */
  status?: string;
  submitLabel: string;
  cancelLabel: string;
  onSubmit: (values: OrderValues) => Promise<void>;
  onClose: () => void;
}) {
  const edit = status !== undefined;
  const needed = useNeeded(edit);
  const idPrefix = edit ? "edit" : "new";
  const [v, setV] = useState(initial);
  const [errors, setErrors] = useState<OrderErrors>({});
  const [failed, setFailed] = useState("");
  const [saving, setSaving] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const bad = neededErrors(v, edit ? EDIT_REQUIRED : ADD_REQUIRED, needed);
    setErrors(bad);
    setFailed("");
    if (Object.keys(bad).length > 0) return;
    setSaving(true);
    try {
      await onSubmit(v);
    } catch (err) {
      const f = describeFailure(err);
      setErrors(f.errors);
      setFailed(f.message);
      setSaving(false);
    }
  }

  return (
    <FormDialog open onClose={onClose} title={title} description={description} wide
      footer={(
        <>
          <Button type="button" icon="close" onClick={onClose}>{cancelLabel}</Button>
          <Button kind="primary" type="submit" form={`${idPrefix}-order-form`} data-testid="save-order" icon="save" disabled={saving}>{submitLabel}</Button>
        </>
      )}>
      <form id={`${idPrefix}-order-form`} noValidate onSubmit={(e) => void submit(e)} className="grid gap-4">
        {failed && <Notice tone="alert" onClose={() => setFailed("")}>{failed}</Notice>}
        <OrderFields values={v} errors={errors} drivers={drivers} idPrefix={idPrefix} status={status}
          onChange={(key, value) => setV((old) => ({ ...old, [key]: value }))} />
      </form>
    </FormDialog>
  );
}

/** The words of the dialogs, in one place for both wrappers. */
export function useDialogWords() {
  return { add: useContent<Record<string, string>>("newOrder"), edit: useContent<Record<string, string>>("editOrder") };
}
