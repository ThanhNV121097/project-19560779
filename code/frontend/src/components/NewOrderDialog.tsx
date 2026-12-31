import { useState, type FormEvent } from "react";
import { useContent } from "../editable";
import { saveOrder } from "../lib/board";
import { assign, type Account, type Clock, type Order, type Rules } from "../lib/orders";
import { Button, Field, FormDialog, Input, Textarea } from "./admin";
import Choice from "./admin/Choice";

/** The manager types a new order in; it can leave with a driver already. */
export default function NewOrderDialog({ code, drivers, rules, now, onClose, onSaved }: {
  code: string;
  drivers: readonly Account[];
  rules: Rules;
  now: Clock;
  onClose: () => void;
  onSaved: (code: string) => void;
}) {
  const words = useContent<Record<string, string>>("newOrder");
  const [v, setV] = useState({ customer: "", address: "", items: "", date: now.day, dueBy: "", driverId: "", notes: "" });
  const [tried, setTried] = useState(false);
  const set = (key: keyof typeof v) => (e: { target: { value: string } }) => setV((old) => ({ ...old, [key]: e.target.value }));
  const missing = (value: string) => (tried && !value.trim() ? words.required : undefined);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setTried(true);
    if (!v.customer.trim() || !v.address.trim() || !v.date) return;
    const base: Order = {
      id: "", code, status: "waiting", date: v.date, dueBy: v.dueBy,
      customer: v.customer.trim(), address: v.address.trim(), items: v.items.trim(), notes: v.notes.trim(),
    };
    await saveOrder(assign(base, v.driverId, rules, now));
    onSaved(code);
  }

  return (
    <FormDialog open onClose={onClose} title={`${words.title} ${code}`} wide
      footer={(
        <>
          <Button type="button" icon="close" onClick={onClose}>{words.cancel}</Button>
          <Button kind="primary" type="submit" form="new-order-form" data-testid="save-order" icon="save">{words.save}</Button>
        </>
      )}>
      <form id="new-order-form" noValidate onSubmit={(e) => void submit(e)} className="grid gap-4 sm:grid-cols-2">
        <Field label={words.customer} error={missing(v.customer)} className="sm:col-span-2">
          <Input id="new-customer" maxLength={60} value={v.customer} onChange={set("customer")} />
        </Field>
        <Field label={words.address} error={missing(v.address)} className="sm:col-span-2">
          <Input id="new-address" maxLength={120} value={v.address} onChange={set("address")} />
        </Field>
        <Field label={words.date} error={missing(v.date)}>
          <Input type="date" value={v.date} onChange={set("date")} />
        </Field>
        <Field label={words.dueBy} hint={words.dueHint}>
          <Input type="time" value={v.dueBy} onChange={set("dueBy")} />
        </Field>
        <Field label={words.items}>
          <Input maxLength={80} value={v.items} onChange={set("items")} />
        </Field>
        <Field label={words.driver} group>
          <Choice aria-label={words.driver} none={words.noDriver} value={v.driverId}
            onChange={(driverId) => setV((old) => ({ ...old, driverId }))}
            options={drivers.map((d) => ({ value: d.id, label: d.name }))} />
        </Field>
        <Field label={words.notes} className="sm:col-span-2">
          <Textarea rows={2} maxLength={200} value={v.notes} onChange={set("notes")} />
        </Field>
      </form>
    </FormDialog>
  );
}
