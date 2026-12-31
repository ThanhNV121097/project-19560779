import { T } from "../editable";
import { useAccounts } from "../lib/board";
import Icon from "./Icon";

/** Who is on the team, counted from the accounts: drawn for the manager only. */
export default function TeamCard() {
  const team = useAccounts();
  const drivers = team.filter((a) => a.role === "driver").length;
  const managers = team.length - drivers;
  return (
    <div className="mt-8 inline-flex items-center gap-3 rounded-chip bg-surface py-3 pl-3 pr-5 shadow-soft">
      <span className="inline-flex size-10 items-center justify-center rounded-full bg-accent text-accent-ink"><Icon name="people" size={18} /></span>
      <span>
        <span className="block text-sm font-semibold">
          <span data-count="" key={team.length} className="tabular-nums">{team.length}</span> <T k="pages.home.onTeam" />
        </span>
        <span className="block text-[length:var(--size-small)] text-ink-soft">
          {managers} <T k={managers === 1 ? "pages.home.manager" : "pages.home.managers"} />, {drivers} <T k={drivers === 1 ? "pages.home.driver" : "pages.home.drivers"} />
        </span>
      </span>
    </div>
  );
}
