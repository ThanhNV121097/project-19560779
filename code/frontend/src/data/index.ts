/**
 * The site's records — accounts, orders, the late rule — described in
 * schema.json and stored in the database. Components read records ONLY
 * through the hooks here and change them ONLY through saveRecord and
 * deleteRecord, so the screens, the management area and the database are one:
 * after a write every hook reading that collection fetches again.
 *
 * Requests go to <base>/v1/... (src/lib/site-data-from-the-database.ts), base
 * import.meta.env.VITE_API_URL ?? "/api":
 *   GET /v1/<name>?page=&limit=&sort=&q=&search=&<field>=<value> → { items, total, page, limit }
 *   GET /v1/<name>/<id> → the record
 * Search, filters and sort are always answered by the database: a page holds a
 * dozen records and the one wanted may be on another.
 */
import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import schemaFile from "./schema.json";
import { track } from "../lib/first-data";
import { ApiError, listParams, request, type Filter, type Query } from "../lib/site-data-from-the-database";

export { ApiError };
export type { Filter, Query };

/** Where a record came from: the owner's own data, a page on the web, or an assumption. */
export type Source = "owner" | "assumed" | `web:${string}`;

export interface Row {
  id: string;
  _source?: Source;
  [field: string]: unknown;
}

export interface Field {
  key: string;
  label?: string;
  /** text | longtext | number | price | image | url | bool | ref:<collection> | list */
  type: string;
  currency?: string;
  /**
   * A closed set of values — a status, a size, a kind: ["draft", "live"], or
   * [["draft", "Draft"], ["live", "On sale"]] where the label differs. The
   * management area draws it as a list to choose from and a badge in a table,
   * instead of a box to type "live" into.
   */
  options?: readonly (string | readonly [string, string])[];
  /** A value only the design reads — a swatch token, a layout hint. Never
   *  shown on a management form: it is not the owner's content. */
  hidden?: boolean;
  /** Which tab of the record's page the field sits on. */
  section?: string;
  /** Saving is refused while this is empty. */
  required?: boolean;
  /** The most characters a text value may hold. The form stops typing there
   *  and the backend refuses longer; without it the type's own cap applies
   *  (src/lib/forms.ts MAX_LENGTH). */
  max?: number;
  /** One line under the control, for what a label cannot say. */
  hint?: string;
  /** Shown on the management form and never typed into: what the site works
   *  out (an order's late flag), what happened (when it was changed). */
  readonly?: boolean;
}

export interface Collection {
  label?: string;
  fields: Field[];
}

export const schema = schemaFile as { collections: Record<string, Collection> };

/** The long-data pass's filler (stretched, below). Declared before anything
 *  reads it: a const read before its line is a ReferenceError. */
export const LONG_WORD = "Supercalifragilisticexpialidocious";
const LONG_TAIL = ` ${LONG_WORD} with a far longer name than this place was drawn for, and more words after it`;

function flag(name: string): boolean {
  try {
    return typeof localStorage !== "undefined" && localStorage.getItem(name) === "1";
  } catch {
    return false;
  }
}

/**
 * THE WALK'S LONG-DATA PASS. With `agentteam:long-data` in localStorage every
 * text a record shows is made as long as its field allows, with one word too
 * long for any line, so the walk can see what a long name does to a card, a
 * table and a page. Applied to rows as they arrive from the API.
 */
export function stretched(all: Record<string, Row[]>): Record<string, Row[]> {
  const out: Record<string, Row[]> = {};
  for (const [name, rows] of Object.entries(all)) {
    const fields = (schema.collections[name]?.fields ?? []).filter((f) =>
      (f.type === "text" || f.type === "longtext") && !f.hidden && !f.options && !f.key.startsWith("_") &&
      !f.key.endsWith("_at") && f.key !== "id");
    out[name] = rows.map((row) => {
      const next: Row = { ...row };
      for (const f of fields) {
        const v = row[f.key];
        if (typeof v !== "string" || !v.trim() || /^(\/|https?:|#|var\()/.test(v)) continue;
        const limit = Math.min(f.max ?? (f.type === "longtext" ? 600 : 200), f.type === "longtext" ? 600 : 200);
        let long = v + LONG_TAIL;
        while (long.length < limit) long += LONG_TAIL;
        next[f.key] = long.slice(0, limit);
      }
      return next;
    });
  }
  return out;
}

/**
 * THE WALK'S SLOW-DATA PASS. With `agentteam:slow-data` in localStorage every
 * request waits SLOW_DATA_MS first, as the API will at first — nothing, and
 * loading — so the walk can measure how far the page moves when records land.
 */
export const SLOW_DATA_MS = 1200;

const slow: Promise<void> = flag("agentteam:slow-data")
  ? track(new Promise<void>((resolve) => window.setTimeout(resolve, SLOW_DATA_MS)))
  : Promise.resolve();

function read<T>(path: string, signal: AbortSignal): Promise<T> {
  return slow.then(() => request<T>("GET", path, { signal }));
}

const enc = encodeURIComponent;

/** The last rows read or written per collection: a read-through cache that the
 *  management area reads to infer choices. No hook reads its rows from here. */
let cache: Record<string, Row[]> = {};

export function setCollection(name: string, rows: Row[]) {
  cache = { ...cache, [name]: rows };
}

export function collections(): Record<string, Row[]> {
  return cache;
}

function remember(name: string, rows: Row[]) {
  const held = new Map((cache[name] ?? []).map((r) => [r.id, r] as const));
  for (const r of rows) held.set(r.id, r);
  setCollection(name, [...held.values()]);
}

/** Rows as they arrive: stretched in the long-data pass, and kept in the cache. */
function arrive(name: string, rows: Row[]): Row[] {
  const seen = flag("agentteam:long-data") ? stretched({ [name]: rows })[name] : rows;
  remember(name, seen);
  return seen;
}

/** A counter per collection, bumped by every successful write; the hooks refetch when it moves. */
const versions = new Map<string, number>();
const listeners = new Set<() => void>();

function subscribe(l: () => void) {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
}

function useVersion(name: string): number {
  return useSyncExternalStore(subscribe, () => versions.get(name) ?? 0);
}

function bump(name: string) {
  versions.set(name, (versions.get(name) ?? 0) + 1);
  listeners.forEach((l) => l());
}

/** Every mounted hook reading `name` reads it again: for a change the server made through its own route (deliver, undo), not through saveRecord. */
export function refetch(name: string): void {
  bump(name);
}

/*
 * WRITES: POST /v1/<name> to add, PUT /v1/<name>/<id> to change, DELETE
 * /v1/<name>/<id>. Each sends the session cookie and throws an Error whose
 * message is the server's on any answer that is not 2xx. The late flag is the
 * server's: this layer never adds one.
 */

let made = 0;

/** A new record's key on the screen until the server makes its id. */
export function newId(collection: string): string {
  made += 1;
  return `${collection}-${Date.now().toString(36)}-${made}`;
}

/** What the server owns is never sent: the schema's `readonly` fields (the late flag) and the write's own stamp. */
function payload(name: string, row: Row): Record<string, unknown> {
  const owned = new Set((schema.collections[name]?.fields ?? []).filter((f) => f.readonly).map((f) => f.key));
  const out: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(row)) {
    if (key.startsWith("_") || key === "created_at" || key === "updated_at" || owned.has(key) || (key === "id" && !value)) continue;
    out[key] = value;
  }
  return out;
}

/** Adds a record (no id) or changes one, and answers it as the server stored it. */
export async function saveRecord(name: string, row: Row): Promise<Row> {
  const body = payload(name, row);
  const saved = row.id
    ? await request<Row>("PUT", `${enc(name)}/${enc(row.id)}`, { body })
    : await request<Row>("POST", enc(name), { body });
  remember(name, [saved]);
  bump(name);
  return saved;
}

export async function deleteRecord(name: string, id: string): Promise<void> {
  await request<void>("DELETE", `${enc(name)}/${enc(id)}`);
  setCollection(name, (cache[name] ?? []).filter((r) => r.id !== id));
  bump(name);
}

/** No collection has a picture field and the server has no upload route. */
export async function uploadPicture(_file: File): Promise<string> {
  throw new Error("Pictures are not supported.");
}

interface Page<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
}

/** Pages `from`..`to` read together. A page past the end shows the last one: the person narrowed a filter on page 7. */
async function readPages<T>(name: string, query: Query, limit: number, from: number, to: number, signal: AbortSignal) {
  const numbers = Array.from({ length: to - from + 1 }, (_, i) => from + i);
  const path = (n: number) => `${enc(name)}?${listParams(query, n, limit)}`;
  const results = await Promise.all(numbers.map((n) => read<Page<T>>(path(n), signal)));
  const last = results[results.length - 1];
  if (query.page !== undefined && to > 1 && last.items.length === 0 && last.total > 0) {
    const final = Math.ceil(last.total / limit);
    const again = await read<Page<T>>(path(final), signal);
    return { rows: again.items, total: again.total, page: final };
  }
  return { rows: results.flatMap((r) => r.items), total: last.total, page: to };
}

interface Held {
  key: string;
  version: number;
  pages: number;
}

/** What the effect must fetch given what the hook already holds; null = nothing. */
function plan(h: Held, key: string, version: number, pages: number, page: number | undefined) {
  const sameKey = h.key === key;
  if (page !== undefined) return { from: page, to: page, replace: true };
  if (!sameKey) return { from: 1, to: 1, replace: true };
  if (h.version !== version) return { from: 1, to: h.pages, replace: true };
  if (pages > h.pages) return { from: h.pages + 1, to: pages, replace: false };
  return null;
}

interface ListState<T> {
  items: T[];
  total: number;
  page: number;
  loading: boolean;
  error: Error | null;
}

function waiting<T>(): ListState<T> {
  return { items: [], total: 0, page: 0, loading: true, error: null };
}

function distinct<T extends { id: string }>(rows: T[]): T[] {
  const seen = new Set<string>();
  return rows.filter((r) => {
    if (seen.has(r.id)) return false;
    seen.add(r.id);
    return true;
  });
}

function asError(err: unknown): Error {
  return err instanceof Error ? err : new Error(String(err));
}

/**
 * A page at a time. Returns { items, total, pages, page, hasMore, loading, error, loadMore }:
 * - `items` — the page asked for (`query.page`), or the records loaded so far,
 *   which grow by `pageSize` with each `loadMore()`;
 * - `total` — how many records match in all, loaded or not: the API's `total`.
 *   A count a person reads ("24 orders") is `total`, never `items.length`;
 * - `pages` — how many pages of `pageSize` those matches make;
 * - `page` — the page `items` holds, clamped into range;
 * - `error` — set when a request fails, with `loading` back to false.
 */
// T is the record's shape as the page reads it. Any shape with an id will do —
// an interface included: `T extends Row` asked for Row's index signature,
// which no interface has.
export function useCollection<T extends { id: string } = Row>(name: string, query: Query = {}) {
  const limit = Math.min(Math.max(Math.floor(query.pageSize ?? 12), 1), 100);
  const key = JSON.stringify([name, query.where ?? {}, query.q ?? "", query.search ?? null, query.sort ?? "", limit, query.page ?? null]);
  const version = useVersion(name);
  const [grown, setGrown] = useState({ key, pages: 1 });
  const pages = grown.key === key ? grown.pages : 1;
  const [state, setState] = useState<ListState<T>>(waiting);
  const held = useRef<Held>({ key: "", version: -1, pages: 0 });
  const busy = useRef(true);

  useEffect(() => {
    const next = plan(held.current, key, version, pages, query.page);
    if (!next) return;
    const ctl = new AbortController();
    busy.current = true;
    setState((s) => ({ ...(held.current.key === key ? s : waiting<T>()), loading: true, error: null }));
    readPages<Row>(name, query, limit, next.from, next.to, ctl.signal)
      .then(({ rows, total, page }) => {
        if (ctl.signal.aborted) return;
        const fresh = arrive(name, rows) as unknown as T[];
        held.current = { key, version, pages: query.page === undefined ? next.to : page };
        busy.current = false;
        setState((s) => ({
          items: next.replace ? fresh : distinct([...s.items, ...fresh]), total, page, loading: false, error: null,
        }));
      })
      .catch((err: unknown) => {
        if (ctl.signal.aborted) return;
        busy.current = false;
        setState((s) => ({ ...s, loading: false, error: asError(err) }));
      });
    return () => {
      ctl.abort();
    };
    // `query` is read through `key`, which holds every part of it that decides a request.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, version, pages]);

  const loadMore = useCallback(() => {
    if (!busy.current) setGrown({ key, pages: pages + 1 });
  }, [key, pages]);

  const total = state.total;
  return {
    items: state.items,
    total,
    pages: Math.max(1, Math.ceil(total / limit)),
    page: query.page === undefined ? 1 : state.page || query.page,
    hasMore: query.page === undefined && state.items.length < total,
    loading: state.loading,
    error: state.error,
    loadMore,
  };
}

interface RecordState<T> {
  key: string;
  item?: T;
  loading: boolean;
  error: Error | null;
}

/** One record by id. A 404 is not an error: `item` is undefined and `loading` false — the screens draw "not found". */
export function useRecord<T extends { id: string } = Row>(name: string, id: string | undefined) {
  const version = useVersion(name);
  const key = `${name}/${id ?? ""}`;
  const [state, setState] = useState<RecordState<T>>({ key: "", loading: true, error: null });

  useEffect(() => {
    if (!id) return;
    const ctl = new AbortController();
    read<Row>(`${enc(name)}/${enc(id)}`, ctl.signal)
      .then((row) => {
        if (ctl.signal.aborted) return;
        const [item] = arrive(name, [row]);
        setState({ key, item: item as unknown as T, loading: false, error: null });
      })
      .catch((err: unknown) => {
        if (ctl.signal.aborted) return;
        const missing = err instanceof ApiError && err.status === 404;
        setState({ key, loading: false, error: missing ? null : asError(err) });
      });
    return () => {
      ctl.abort();
    };
    // `key` is name and id together.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, version]);

  if (!id) return { item: undefined, loading: false, error: null as Error | null };
  const current = state.key === key;
  return {
    item: current ? state.item : undefined,
    loading: current ? state.loading : true,
    error: current ? state.error : (null as Error | null),
  };
}
