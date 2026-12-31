import { Link } from "react-router-dom";
import { T, useList } from "../editable";
import { SplitHeading } from "../motion";
import { useAccounts } from "../lib/board";
import { useSession } from "../lib/session";
import BoardPreview from "../components/BoardPreview";
import Icon, { type IconName } from "../components/Icon";

const STEPS: [IconName, string][] = [["edit", "bg-accent-soft"], ["phone", "bg-sun-soft"], ["done", "bg-mint-soft"]];

export default function Home() {
  const session = useSession();
  const points = useList<string>("pages.home.points");
  const steps = useList<{ title: string; line: string }>("pages.home.steps");
  const team = useAccounts();
  const drivers = team.filter((a) => a.role === "driver").length;
  const managers = team.length - drivers;
  const own = session?.role === "driver" ? "/my-orders" : "/today";
  const primary = "inline-flex items-center gap-2 rounded-full bg-accent px-6 py-3 text-sm font-medium text-accent-ink shadow-card";
  return (
    <>
      <section className="relative overflow-x-clip">
        <div className="mx-auto grid max-w-page gap-12 px-[var(--gutter)] pb-20 pt-4 lg:min-h-[calc(100svh-5rem)] lg:grid-cols-[minmax(0,20rem)_minmax(0,1fr)] lg:items-center lg:pb-16 lg:pt-0">
          <div>
            <SplitHeading k="pages.home.headline" as="h1" className="text-[length:var(--size-h1)] leading-tight" />
            <T k="pages.home.lede" as="p" className="mt-4 max-w-[36ch] text-ink-soft" />
            <ul className="mt-6 flex flex-col gap-2.5">
              {points.map((_, i) => (
                <li key={i} className="flex items-center gap-3 text-sm font-semibold">
                  <span className="inline-flex size-5 shrink-0 items-center justify-center rounded-full bg-accent-soft text-accent"><Icon name="check" size={12} /></span>
                  <T k={`pages.home.points.${i}`} />
                </li>
              ))}
            </ul>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              {session ? (
                <Link to={own} data-magnetic="" data-testid="home-primary" className={primary}>
                  <Icon name="dashboard" size={16} />
                  <T k="pages.home.openBoard" />
                </Link>
              ) : (
                <>
                  <Link to="/sign-in" data-magnetic="" data-testid="home-primary" className={primary}>
                    <Icon name="login" size={16} />
                    <T k="pages.home.signIn" />
                  </Link>
                  <Link to="/sign-up" className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-6 py-3 text-sm font-medium transition-colors hover:border-accent">
                    <Icon name="plus" size={16} />
                    <T k="pages.home.createAccount" />
                  </Link>
                </>
              )}
            </div>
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
          </div>
          <div className="relative min-w-0 lg:-mr-8">
            <div data-parallax="" aria-hidden="true" className="pointer-events-none absolute left-1/2 top-1/2 -ml-[21rem] -mt-[21rem] size-[42rem] rounded-full bg-circle lg:-ml-[17rem]" />
            <div className="relative sm:pb-12">
              <BoardPreview />
            </div>
          </div>
        </div>
      </section>

      <section className="mx-auto max-w-page px-[var(--gutter)] py-16 lg:py-24">
        <T k="pages.home.stepsTitle" as="h2" className="text-[length:var(--size-h2)] leading-tight" />
        <ol className="mt-10 grid gap-4 md:grid-cols-[1fr_1fr_1.15fr]">
          {steps.map((_, i) => (
            <li key={i} className={`rounded p-6 ${STEPS[i % 3][1]}`}>
              <span className="inline-flex size-10 items-center justify-center rounded-full bg-surface"><Icon name={STEPS[i % 3][0]} size={18} /></span>
              <T k={`pages.home.steps.${i}.title`} as="h3" className="mt-4 text-[length:var(--size-h3)] leading-snug" />
              <T k={`pages.home.steps.${i}.line`} as="p" className="mt-2 max-w-[36ch] text-sm text-ink-soft" />
            </li>
          ))}
        </ol>
      </section>
    </>
  );
}
