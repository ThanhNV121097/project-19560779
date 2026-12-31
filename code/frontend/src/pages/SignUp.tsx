import { useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T, useList } from "../editable";
import { focusFirstInvalid } from "../lib/forms";
import { requestSignUp } from "../lib/mock/account-sign-up-sign-in-and-manager-driver-roles";
import { signIn } from "../lib/session";
import { usePageMeta } from "../seo";
import AuthScene from "../components/AuthScene";
import DeepCard from "../components/DeepCard";
import Icon from "../components/Icon";
import TextField from "../components/TextField";

type Errors = { name?: "missingName" | "failed"; email?: "missingEmail" | "taken"; password?: boolean };

export default function SignUp() {
  usePageMeta("pages.signUp.title", "pages.signUp.description");
  const steps = useList<string>("pages.signUp.steps");
  const navigate = useNavigate();
  const form = useRef<HTMLFormElement>(null);
  const busy = useRef(false);
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<Errors>({});

  function refuse(next: Errors) {
    setErrors(next);
    window.requestAnimationFrame(() => focusFirstInvalid(form.current));
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (busy.current) return;
    const typed = email.trim();
    const next: Errors = {
      name: name.trim() ? undefined : "missingName",
      email: /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(typed) ? undefined : "missingEmail",
      password: password.length < 8,
    };
    if (next.name || next.email || next.password) return refuse(next);
    busy.current = true;
    try {
      const result = await requestSignUp(name, typed, password);
      if ("error" in result) return refuse({ email: result.error });
      signIn(result.account.email, result.account.name, result.account.role);
      navigate(result.account.role === "manager" ? "/today" : "/my-orders");
    } catch {
      refuse({ name: "failed" });
    } finally {
      busy.current = false;
    }
  }

  return (
    <section className="overflow-x-clip">
      <div className="mx-auto grid max-w-page items-center gap-10 px-[var(--gutter)] pb-16 pt-4 lg:min-h-[calc(100svh-5rem)] lg:grid-cols-[minmax(0,24rem)_minmax(0,1fr)] lg:gap-16 lg:pb-16 lg:pt-0">
        <div className="relative z-10 rounded bg-surface p-6 shadow-card sm:p-8">
          <T k="pages.signUp.heading" as="h1" className="text-[length:var(--size-h1)] leading-tight" />
          <T k="pages.signUp.lede" as="p" className="mt-2 text-sm text-ink-soft" />
          <form ref={form} noValidate onSubmit={(e) => void submit(e)} className="mt-5 flex flex-col gap-3.5">
            <TextField id="name" max={60} autoComplete="name" value={name} onChange={setName}
              label={<T k="pages.signUp.name" />}
              error={errors.name && <T k={`pages.signUp.${errors.name}`} />} />
            <TextField id="email" type="email" max={100} autoComplete="email" value={email} onChange={setEmail}
              label={<T k="pages.signUp.email" />}
              error={errors.email && <T k={`pages.signUp.${errors.email}`} />} />
            <TextField id="password" type="password" max={100} autoComplete="new-password" value={password} onChange={setPassword}
              label={<T k="pages.signUp.password" />}
              error={errors.password && <T k="pages.signUp.shortPassword" />} />
            <button type="submit" data-testid="signup-submit" data-magnetic="" className="inline-flex items-center justify-center gap-2 rounded-full bg-accent px-6 py-3 text-sm font-medium text-accent-ink shadow-card">
              <Icon name="plus" size={16} />
              <T k="pages.signUp.submit" />
            </button>
          </form>
          <p className="mt-5 text-sm text-ink-soft">
            <T k="pages.signUp.have" />{" "}
            <Link to="/sign-in" className="inline-flex items-center gap-1.5 font-medium text-accent underline underline-offset-4"><Icon name="login" size={14} /><T k="pages.signUp.signIn" /></Link>
          </p>
        </div>
        <AuthScene>
          <DeepCard title={<T k="pages.signUp.cardTitle" />}>
            <ol className="mt-4 flex flex-col gap-2.5 text-sm text-deep-ink/85">
              {steps.map((_, i) => (
                <li key={i} className="flex items-center gap-3">
                  <span className="inline-flex size-6 shrink-0 items-center justify-center rounded-full bg-deep-ink/15 text-[length:var(--size-small)] tabular-nums">{i + 1}</span>
                  <T k={`pages.signUp.steps.${i}`} />
                </li>
              ))}
            </ol>
          </DeepCard>
        </AuthScene>
      </div>
    </section>
  );
}
