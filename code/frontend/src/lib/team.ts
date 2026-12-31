/**
 * The Team page's accounts, read and written through GET/PUT/DELETE
 * /v1/accounts. The server decides who may see what and refuses the changes
 * that would leave nobody able to sign in; this only carries its answers.
 */
import { useCallback, useEffect, useState } from "react";
import { track } from "./first-data";
import { ApiError, failure, send } from "./account-sign-up-sign-in-and-manager-driver-roles";

export interface TeamAccount {
  id: string;
  name: string;
  email: string;
  role: string;
  updated_at?: string;
  [field: string]: unknown;
}

export interface TeamQuery {
  page: number;
  size: number;
  sort: string;
  q: string;
  role: string;
}

interface TeamPage {
  items: TeamAccount[];
  total: number;
}

async function fetchPage(query: TeamQuery): Promise<TeamPage> {
  const params = new URLSearchParams({ page: String(query.page), limit: String(query.size) });
  if (query.sort) params.set("sort", query.sort);
  if (query.q) params.set("q", query.q);
  if (query.role) params.set("role", query.role);
  const res = await send("GET", `/accounts?${params.toString()}`);
  if (!res.ok) throw await failure(res);
  const body = (await res.json()) as { items?: TeamAccount[]; total?: number };
  return { items: body.items ?? [], total: body.total ?? 0 };
}

/** The accounts matching the query, with a `reload` to call after a write. */
export function useTeam(query: TeamQuery) {
  const { page, size, sort, q, role } = query;
  const [data, setData] = useState<TeamPage>({ items: [], total: 0 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);

  useEffect(() => {
    let current = true;
    setLoading(true);
    track(fetchPage({ page, size, sort, q, role }))
      .then((next) => {
        if (!current) return;
        setData(next);
        setError("");
      })
      .catch((e: unknown) => {
        if (!current) return;
        setData({ items: [], total: 0 });
        setError(e instanceof Error ? e.message : "The team could not be loaded.");
      })
      .finally(() => {
        if (current) setLoading(false);
      });
    return () => {
      current = false;
    };
  }, [page, size, sort, q, role, tick]);

  const reload = useCallback(() => setTick((n) => n + 1), []);
  const pages = Math.max(1, Math.ceil(data.total / size));
  return { items: data.items, total: data.total, pages, loading, error, reload };
}

/** Changes a name, an email or a role; the server answers the saved account. */
export async function saveAccount(id: string, change: { name: string; email: string; role: string }): Promise<TeamAccount> {
  const res = await send("PUT", `/accounts/${encodeURIComponent(id)}`, change);
  if (!res.ok) throw await failure(res);
  return (await res.json()) as TeamAccount;
}

export async function removeAccount(id: string): Promise<void> {
  const res = await send("DELETE", `/accounts/${encodeURIComponent(id)}`);
  if (!res.ok) throw await failure(res);
}

/** What to tell the manager: the server's own sentence when it gave one. */
export function refusal(e: unknown): string {
  if (e instanceof ApiError && e.status > 0 && e.status < 500 && e.code !== "UNKNOWN") return e.reason || e.message;
  return "Something went wrong. Nothing was changed; try again.";
}
