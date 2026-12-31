/** The API client of the manager's order screens: the preview code, the Day filter's dates and the CSV file. */
import { useEffect, useState } from "react";
import {
  download, listParams, request, type Query,
} from "./site-data-from-the-database";

/** The code the next order would get, read when the dialog opens. A preview: the server gives the real one at save. */
export function useNextOrderCode(): string | null {
  const [code, setCode] = useState<string | null>(null);
  useEffect(() => {
    const ctl = new AbortController();
    request<{ code: string }>("GET", "orders/next-code", { signal: ctl.signal })
      .then((r) => setCode(r.code))
      .catch(() => undefined);
    return () => ctl.abort();
  }, []);
  return code;
}

/** Every date that has orders, newest first, at most 31; read again when `refresh` changes. */
export function useOrderDays(refresh: string): string[] {
  const [days, setDays] = useState<string[]>([]);
  useEffect(() => {
    const ctl = new AbortController();
    request<{ items: string[] }>("GET", "orders/dates", { signal: ctl.signal })
      .then((r) => setDays(r.items))
      .catch(() => undefined);
    return () => ctl.abort();
  }, [refresh]);
  return days;
}

/**
 * Saves the orders the screen's filters match as a CSV file and says how many rows it holds.
 * With `paged` it is the rows of that page of the table ("Export these N"), else every match.
 */
export async function exportOrders(query: Query, paged?: { page: number; size: number }): Promise<number> {
  const params = new URLSearchParams(listParams(query, 1, 1));
  params.delete("page");
  params.delete("limit");
  if (paged) {
    params.set("page", String(paged.page));
    params.set("limit", String(Math.min(paged.size, 100)));
  }
  const { blob, filename, rows } = await download(`orders/export?${params.toString()}`);
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.click();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  return rows;
}
