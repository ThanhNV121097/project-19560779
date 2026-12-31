import { type ReactNode } from "react";
import { T } from "../editable";
import { useRules } from "../lib/board";
import NoticeChip from "./NoticeChip";

/** Beside the two account forms: what the board flags, on the template's lilac circle. No live figures, as nobody is signed in yet. */
export default function AuthScene({ children }: { children: ReactNode }) {
  const rules = useRules();
  return (
    <div className="relative min-w-0">
      <div data-parallax="" aria-hidden="true" className="pointer-events-none absolute left-1/2 top-1/2 -ml-[13rem] -mt-[13rem] size-[26rem] rounded-full bg-circle lg:-ml-[17rem] lg:-mt-[17rem] lg:size-[34rem]" />
      <div className="relative mx-auto flex max-w-xl flex-col gap-3 py-6 lg:min-h-[calc(100svh-7rem)] lg:justify-between lg:py-3">
        <div className="sm:mr-40">
          <NoticeChip tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<>{rules.graceMinutes} <T k="auth.scene.late" /></>} />
        </div>
        <div className="sm:ml-32">
          <NoticeChip tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<T k="auth.scene.delivered" />} />
        </div>
        <div className="sm:mr-24">
          <NoticeChip tone="lilac" icon="account" title={<T k="chips.waiting.title" />} line={<T k="auth.scene.waiting" />} />
        </div>
        <div className="sm:ml-24">{children}</div>
      </div>
    </div>
  );
}
