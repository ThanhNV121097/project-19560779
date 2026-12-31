import { Fragment, type ReactNode } from "react";
import { useContent } from "../editable";
import { OrderRefusal, type OrderInput } from "../lib/orderWrites";
import type { Account, Order } from "../lib/orders";
import { Field, Input, Textarea } from "./admin";
import Choice from "./admin/Choice";
import { writeError } from "./admin/store";

export type OrderValues = OrderInput;
export type OrderErrors = Partial<Record<keyof OrderValues, string>>;

export const LIMIT = { code: 12, customer: 60, address: 120, items: 80, notes: 200 } as const;
export const ADD_REQUIRED = ["customer", "address", "date"] as const;
export const EDIT_REQUIRED = ["code", "customer", "address", "date"] as const;

export const blankOrder = (day: string): OrderValues => (
  { code: "", customer: "", address: "", date: day, dueBy: "", items: "", notes: "", driverId: "" }
);

export const fromOrder = (o: Order): OrderValues => ({
  code: o.code, customer: o.customer, address: o.address, date: o.date, dueBy: o.dueBy ?? "",
  items: o.items ?? "", notes: o.notes ?? "", driverId: o.driverId ?? "",
});

/** What each field is called, for the label and for "<Label> is needed". */
export function useOrderLabels(): Record<keyof OrderValues, string> {
  const add = useContent<Record<string, string>>("newOrder");
  const orders = useContent<Record<string, string>>("pages.orders");
  return {
    code: orders.code, customer: add.customer, address: add.address, date: add.date,
    dueBy: add.dueBy, items: add.items, notes: add.notes, driverId: add.driver,
  };
}

/** The line under an empty required field: the add dialog's own words, or the edit's "<Label> is needed". */
export function useNeeded(edit: boolean): (field: keyof OrderValues) => string {
  const add = useContent<Record<string, string>>("newOrder");
  const words = useContent<Record<string, string>>("editOrder");
  const labels = useOrderLabels();
  return (field) => (edit ? `${labels[field]} ${words.needed}` : add.required);
}

export function neededErrors(
  v: OrderValues, fields: readonly (keyof OrderValues)[], needed: (field: keyof OrderValues) => string,
): OrderErrors {
  const out: OrderErrors = {};
  for (const f of fields) if (!v[f].trim()) out[f] = needed(f);
  return out;
}

/** A refused or failed write: the message for the notice, and the field it names. */
export function describeFailure(err: unknown): { errors: OrderErrors; message: string } {
  if (err instanceof OrderRefusal) {
    return { errors: err.field ? ({ [err.field]: err.message } as OrderErrors) : {}, message: err.message };
  }
  return { errors: {}, message: writeError(err) };
}

const ADD_ORDER = ["customer", "address", "date", "dueBy", "items", "driver", "notes"];
const EDIT_ORDER = ["code", "status", "customer", "address", "driver", "dueBy", "date", "items", "notes"];

/** The fields of an order, for the new-order dialog, the edit dialog and the order's own page. */
export default function OrderFields({ values, errors, onChange, drivers, idPrefix, status }: {
  values: OrderValues;
  errors: OrderErrors;
  onChange: (key: keyof OrderValues, value: string) => void;
  drivers: readonly Account[];
  idPrefix: string;
  /** The status label, shown and never typed into. Given only when editing. */
  status?: string;
}) {
  const w = useContent<Record<string, string>>("newOrder");
  const orders = useContent<Record<string, string>>("pages.orders");
  const labels = useOrderLabels();
  const set = (key: keyof OrderValues) => (e: { target: { value: string } }) => onChange(key, e.target.value);
  const invalid = (key: keyof OrderValues) => (errors[key] ? true : undefined);

  const parts: Record<string, ReactNode> = {
    code: (
      <Field label={labels.code} error={errors.code}>
        <Input id={`${idPrefix}-code`} maxLength={LIMIT.code} value={values.code} onChange={set("code")} aria-invalid={invalid("code")} />
      </Field>
    ),
    status: (
      <Field label={orders.status}>
        <Input id={`${idPrefix}-status`} readOnly aria-readonly="true" value={status ?? ""} className="bg-wash text-ink-soft" />
      </Field>
    ),
    customer: (
      <Field label={labels.customer} error={errors.customer} className="sm:col-span-2">
        <Input id={`${idPrefix}-customer`} maxLength={LIMIT.customer} value={values.customer} onChange={set("customer")} aria-invalid={invalid("customer")} />
      </Field>
    ),
    address: (
      <Field label={labels.address} error={errors.address} className="sm:col-span-2">
        <Input id={`${idPrefix}-address`} maxLength={LIMIT.address} value={values.address} onChange={set("address")} aria-invalid={invalid("address")} />
      </Field>
    ),
    date: (
      <Field label={labels.date} error={errors.date}>
        <Input type="date" value={values.date} onChange={set("date")} aria-invalid={invalid("date")} />
      </Field>
    ),
    dueBy: (
      <Field label={labels.dueBy} hint={w.dueHint} error={errors.dueBy}>
        <Input type="time" value={values.dueBy} onChange={set("dueBy")} aria-invalid={invalid("dueBy")} />
      </Field>
    ),
    items: (
      <Field label={labels.items} error={errors.items}>
        <Input maxLength={LIMIT.items} value={values.items} onChange={set("items")} aria-invalid={invalid("items")} />
      </Field>
    ),
    driver: (
      <Field label={labels.driverId} error={errors.driverId} group>
        <Choice aria-label={labels.driverId} none={w.noDriver} value={values.driverId}
          onChange={(id) => onChange("driverId", id)}
          options={drivers.map((d) => ({ value: d.id, label: d.name }))} />
      </Field>
    ),
    notes: (
      <Field label={labels.notes} error={errors.notes} className="sm:col-span-2">
        <Textarea rows={2} maxLength={LIMIT.notes} value={values.notes} onChange={set("notes")} aria-invalid={invalid("notes")} />
      </Field>
    ),
  };

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {(status === undefined ? ADD_ORDER : EDIT_ORDER).map((key) => <Fragment key={key}>{parts[key]}</Fragment>)}
    </div>
  );
}
