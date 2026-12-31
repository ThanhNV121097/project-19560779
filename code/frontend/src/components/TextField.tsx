import { type ReactNode } from "react";
import Icon from "./Icon";

/** A labelled field of the public forms, with its error under it. */
export default function TextField({ id, label, value, onChange, error, type = "text", max, autoComplete }: {
  id: string;
  label: ReactNode;
  value: string;
  onChange: (value: string) => void;
  error?: ReactNode;
  type?: "text" | "email" | "password";
  max: number;
  autoComplete?: string;
}) {
  return (
    <div data-invalid={error ? "true" : undefined}>
      <label htmlFor={id} className="mb-1.5 block text-sm font-medium">{label}</label>
      <input
        id={id}
        type={type}
        value={value}
        maxLength={max}
        autoComplete={autoComplete}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        onChange={(e) => onChange(e.target.value)}
        className="w-full rounded-sm border border-field bg-surface px-3.5 py-2.5 text-base outline-none focus:border-accent focus:ring-2 focus:ring-accent-soft aria-[invalid=true]:border-danger"
      />
      {error && (
        <p id={`${id}-error`} className="mt-1.5 flex items-center gap-1.5 text-[length:var(--size-small)] text-danger">
          <Icon name="alert" size={13} />
          {error}
        </p>
      )}
    </div>
  );
}
