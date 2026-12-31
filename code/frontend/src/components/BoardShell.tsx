import { useState } from "react";
import { Link, Outlet, useLocation, useNavigate } from "react-router-dom";
import { T, useContent } from "../editable";
import { AREAS } from "../lib/nav";
import { signOut, useSession } from "../lib/session";
import Avatar from "./Avatar";
import Icon from "./Icon";
import Logo from "./Logo";
import MenuToggle from "./MenuToggle";
import MobileMenu from "./MobileMenu";

function Areas({ onPick, ids = false }: { onPick?: () => void; ids?: boolean }) {
  const { pathname } = useLocation();
  return (
    <div className="flex flex-col gap-1">
      {AREAS.map((a) => {
        const here = pathname === a.to;
        return (
          <Link key={a.to} to={a.to} onClick={onPick} aria-current={here ? "page" : undefined}
            data-testid={ids ? `nav-${a.key}` : undefined}
            className={`flex items-center gap-3 rounded-full px-3 py-2.5 text-sm font-medium transition-colors ${here ? "bg-accent-soft text-accent" : "text-ink-soft hover:text-ink"}`}>
            <Icon name={a.icon} size={17} />
            <T k={`board.nav.${a.key}`} />
          </Link>
        );
      })}
    </div>
  );
}

function Who() {
  const session = useSession();
  const navigate = useNavigate();
  const out = useContent("board.signOut");
  if (!session) return null;
  return (
    <div className="flex items-center gap-3">
      <Avatar name={session.name} />
      <span className="min-w-0 flex-1">
        <span className="line-clamp-1 break-all text-sm font-semibold">{session.name}</span>
        <span className="block text-[length:var(--size-small)] text-ink-soft"><T k={`board.roles.${session.role === "driver" ? "driver" : "manager"}`} /></span>
      </span>
      <button type="button" aria-label={out} title={out} onClick={() => { signOut(); navigate("/"); }}
        className="inline-flex size-10 items-center justify-center rounded-full text-ink-soft hover:bg-wash hover:text-ink">
        <Icon name="logout" size={17} />
      </button>
    </div>
  );
}

/** The template's frame: the menu down the left, the board beside it; a menu button below 1024px. */
export default function BoardShell() {
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);
  const name = useContent("site.name");
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[14.5rem_minmax(0,1fr)]">
      <aside className="sticky top-0 hidden h-screen flex-col gap-8 border-r border-line bg-surface p-5 lg:flex">
        <Link to="/" aria-label={name}>
          <Logo />
          <T k="board.brand" as="span" className="ml-9 block text-[length:var(--size-small)] text-ink-soft" />
        </Link>
        <nav className="flex-1">
          <T k="board.menu" as="p" className="mb-3 px-3 text-[length:var(--size-small)] text-ink-soft" />
          <Areas ids />
        </nav>
        <Who />
      </aside>
      <div className="min-w-0">
        <header className="flex h-[var(--header-h)] items-center justify-between border-b border-line bg-surface px-5 lg:hidden">
          <Link to="/" aria-label={name} onClick={close}><Logo /></Link>
          <MenuToggle open={open} onToggle={() => setOpen((o) => !o)} />
        </header>
        <MobileMenu open={open} onClose={close}>
          <Areas onPick={close} />
          <Who />
        </MobileMenu>
        <main className="mx-auto w-full max-w-page px-5 py-6 lg:px-8"><Outlet /></main>
      </div>
    </div>
  );
}
