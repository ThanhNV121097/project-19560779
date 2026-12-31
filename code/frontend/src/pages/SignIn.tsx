import { useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { T } from "../editable";
import { useAccounts } from "../lib/board";
import { useDemo } from "../lib/demo";
import { focusFirstInvalid } from "../lib/forms";
import { requestSignIn } from "../lib/account-sign-up-sign-in-and-manager-driver-roles";
import { signIn, startSession } from "../lib/session";
import { usePageMeta } from "../seo";
import type { Account } from "../lib/orders";
import AuthScene from "../components/AuthScene";
import DeepCard from "../components/DeepCard";
import Icon from "../components/Icon";
import TextField from "../components/TextField";

type Errors = { email?: "missingEmail" | "mismatch" | "failed"; password?: boolean };

/** The two sample accounts, asked for only while previewing: the running site has no such request. */
function Samples({ enter }: { enter: (account: Account) => void }) {
  const accounts = useAccounts();
  const samples = [accounts.find((a) => a.role === "manager"), accounts.find((a) => a.id === "priya-nair")];
  return (
    <div className="mt-5 border-t border-line pt-4">
      <T k="pages.signIn.sample" as="p" className="text-[length:var(--size-small)] text-ink-soft" />
      <div className="mt-2 flex flex-wrap gap-2">
        {samples.map((a) => a && (
          <button key={a.id} type="button" onClick={() => enter(a)} className="inline-flex items-center gap-2 rounded-full border border-line px-4 py-2 text-sm font-medium hover:border-accent">
            <Icon name="account" size={15} />
            <T k={`board.roles.${a.role}`} />
          </button>
        ))}
      </div>
    </div>
  );
}

export default function SignIn() {
  usePageMeta("pages.signIn.title", "pages.signIn.description");
  const navigate = useNavigate();
  const demo = useDemo();
  const form = useRef<HTMLFormElement>(null);
  const busy = useRef(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<Errors>({});

  const land = (account: Account) => navigate(account.role === "driver" ? "/my-orders" : "/today");

  function enter(account: Account) {
    signIn(account.email, account.name, account.role);
    land(account);
  }

  function refuse(next: Errors) {
    setErrors(next);
    window.requestAnimationFrame(() => focusFirstInvalid(form.current));
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (busy.current) return;
    const typed = email.trim();
    if (!typed || !password) return refuse({ email: typed ? undefined : "missingEmail", password: !password });
    busy.current = true;
    try {
      const result = await requestSignIn(typed, password);
      if ("account" in result) {
        startSession(result.account);
        land(result.account);
      } else refuse({ email: result.error });
    } catch {
      refuse({ email: "failed" });
    } finally {
      busy.current = false;
    }
  }

  return (
    <section className="overflow-x-clip">
      <div className="mx-auto grid max-w-page items-center gap-10 px-[var(--gutter)] pb-16 pt-4 lg:min-h-[calc(100svh-5rem)] lg:grid-cols-[minmax(0,24rem)_minmax(0,1fr)] lg:gap-16 lg:pb-16 lg:pt-0">
        <div className="relative z-10 rounded bg-surface p-6 shadow-card sm:p-8">
          <T k="pages.signIn.heading" as="h1" className="text-[length:var(--size-h1)] leading-tight" />
          <T k="pages.signIn.lede" as="p" className="mt-2 text-sm text-ink-soft" />
          <form ref={form} noValidate onSubmit={(e) => void submit(e)} className="mt-6 flex flex-col gap-4">
            <TextField id="email" type="email" max={100} autoComplete="username" value={email} onChange={setEmail}
              label={<T k="pages.signIn.email" />}
              error={errors.email && <T k={`pages.signIn.${errors.email}`} />} />
            <TextField id="password" type="password" max={100} autoComplete="current-password" value={password} onChange={setPassword}
              label={<T k="pages.signIn.password" />}
              error={errors.password && <T k="pages.signIn.missingPassword" />} />
            <button type="submit" data-testid="signin-submit" data-magnetic="" className="inline-flex items-center justify-center gap-2 rounded-full bg-accent px-6 py-3 text-sm font-medium text-accent-ink shadow-card">
              <Icon name="login" size={16} />
              <T k="pages.signIn.submit" />
            </button>
          </form>
          <p className="mt-5 text-sm text-ink-soft">
            <T k="pages.signIn.newHere" />{" "}
            <Link to="/sign-up" className="inline-flex items-center gap-1.5 font-medium text-accent underline underline-offset-4"><Icon name="plus" size={14} /><T k="pages.signIn.create" /></Link>
          </p>
          {demo && <Samples enter={enter} />}
        </div>
        <AuthScene>
          <DeepCard title={<T k="pages.signIn.cardTitle" />} line={<T k="pages.signIn.cardLine" />} />
        </AuthScene>
      </div>
    </section>
  );
}
