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
      <div className="relative mx-auto flex max-w-md flex-col gap-3 py-6">
        <div className="sm:mr-16">
          <NoticeChip tone="sun" icon="alert" title={<T k="chips.late.title" />} line={<>{rules.graceMinutes} <T k="auth.scene.late" /></>} />
        </div>
        <div className="sm:ml-16">
          <NoticeChip tone="mint" icon="done" title={<T k="chips.delivered.title" />} line={<T k="auth.scene.delivered" />} />
        </div>
        <div className="sm:mr-8">
          <NoticeChip tone="lilac" icon="account" title={<T k="chips.waiting.title" />} line={<T k="auth.scene.waiting" />} />
        </div>
        {children}
      </div>
    </div>
  );
}
