import { Link } from "react-router-dom";
import { T } from "../editable";
import { useSession } from "../lib/session";
import Icon from "./Icon";
import Logo from "./Logo";

/** What somebody sees on a page that is not theirs: whose it is, and the way to their own. */
export default function AccessNotice({ role }: { role: "manager" | "driver" }) {
  const session = useSession();
  const home = !session ? "/sign-in" : session.role === "driver" ? "/my-orders" : "/today";
  const go = !session ? "access.signIn" : session.role === "driver" ? "access.mine" : "access.board";
  return (
    <main className="flex min-h-screen flex-col items-center justify-center gap-6 bg-accent-soft px-5 py-12">
      <Logo />
      <div className="w-full max-w-sm rounded bg-surface p-8 text-center shadow-card">
        <span className="mx-auto inline-flex size-12 items-center justify-center rounded-full bg-sun-soft"><Icon name="lock" size={20} /></span>
        <T k={`access.${role}.title`} as="h1" className="mt-4 text-[length:var(--size-h3)] leading-snug" />
        <T k={`access.${role}.line`} as="p" className="mt-3 text-sm text-ink-soft" />
        <Link to={home} className="mt-6 inline-flex items-center gap-2 rounded-full bg-accent px-6 py-2.5 text-sm font-medium text-accent-ink">
          <Icon name={session ? "arrow" : "login"} size={16} />
          <T k={go} />
        </Link>
      </div>
    </main>
  );
}
