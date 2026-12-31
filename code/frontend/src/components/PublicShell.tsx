import { useState } from "react";
import { Link, Outlet } from "react-router-dom";
import { T, useContent, useList } from "../editable";
import Icon, { iconFor } from "./Icon";
import Logo from "./Logo";
import MenuToggle from "./MenuToggle";
import MobileMenu from "./MobileMenu";
import ContactDock from "./ContactDock";
import PhotoCredits from "./PhotoCredits";

/** The header and footer of the pages anyone can open. */
export default function PublicShell() {
  const links = useList<{ label: string; href: string }>("nav.links");
  const name = useContent("site.name");
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);
  return (
    <div className="flex min-h-screen flex-col">
      <header className="relative z-20 mx-auto flex h-[var(--header-h)] w-full max-w-page items-center justify-between px-[var(--gutter)] lg:h-20">
        <Link to="/" aria-label={name} onClick={close}><Logo /></Link>
        <nav className="hidden items-center gap-2 lg:flex">
          {links.map((l, i) => (
            <Link key={l.href} to={l.href} className="inline-flex items-center gap-2 rounded-full bg-surface px-5 py-2 text-sm font-medium shadow-soft transition-colors hover:text-accent">
              <Icon name={iconFor(l.label) ?? "arrow"} size={15} />
              <T k={`nav.links.${i}.label`} />
            </Link>
          ))}
        </nav>
        <MenuToggle open={open} onToggle={() => setOpen((o) => !o)} className="lg:hidden" />
      </header>
      <MobileMenu open={open} onClose={close}>
        {links.map((l, i) => (
          <Link key={l.href} to={l.href} onClick={close} className="flex items-center gap-3 font-display text-2xl font-semibold">
            <Icon name={iconFor(l.label) ?? "arrow"} size={22} />
            <T k={`nav.links.${i}.label`} />
          </Link>
        ))}
      </MobileMenu>
      <main className="flex-1"><Outlet /></main>
      <footer className="mx-auto w-full max-w-page px-[var(--gutter)] py-8 text-[length:var(--size-small)] text-ink-soft">
        <div className="border-t border-line pt-6">
          <T k="footer.line" as="p" />
          <PhotoCredits className="mt-2" />
        </div>
      </footer>
      <ContactDock />
    </div>
  );
}
