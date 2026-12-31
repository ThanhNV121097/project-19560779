import { useRef, useState } from "react";

/** Which stop is being sent, which one failed, and a press guard so a second press sends nothing. */
export function useStopSave() {
  const [pending, setPending] = useState<string[]>([]);
  const [failed, setFailed] = useState<string | null>(null);
  const busy = useRef(new Set<string>());

  const run = (id: string, send: () => Promise<void>) => {
    if (busy.current.has(id)) return;
    busy.current.add(id);
    setPending((p) => [...p, id]);
    setFailed(null);
    send()
      .catch(() => setFailed(id))
      .finally(() => {
        busy.current.delete(id);
        setPending((p) => p.filter((x) => x !== id));
      });
  };

  return { run, failed, saving: (id: string) => pending.includes(id), anySaving: pending.length > 0 };
}
