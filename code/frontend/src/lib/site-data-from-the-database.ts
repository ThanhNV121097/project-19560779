/**
 * The API client of the data layer (src/data/index.ts). Every request the
 * hooks and the writes make goes through request(), which is wrapped in
 * track() so that on the first load the page's content waits (at most 1.5 s)
 * for its records instead of being pushed down when they land.
 *
 * Base: import.meta.env.VITE_API_URL ?? "/api". The edge strips "/api" before
 * the server sees the path, so a path here is always "/v1/...".
 */
import { track } from "./first-data";

const base = ((import.meta.env.VITE_API_URL as string | undefined) ?? "/api").replace(/\/+$/, "");

/**
 * One condition on a field. A plain value is an exact match; a list is "any
 * of" (a status filter with three boxes ticked); a range is from/to
 * inclusive, for dates and prices.
 *
 * An empty value — "", an empty list, a range with neither end — filters
 * nothing. A filter the person has not set yet must not empty the table.
 */
export type Filter =
  | string
  | number
  | boolean
  | readonly (string | number)[]
  | { from?: string | number; to?: string | number };

export interface Query {
  /** Records whose field matches, e.g. { driverId: ["a", "b"], date: { from: "2026-12-28" } }. */
  where?: Record<string, Filter | undefined>;
  /** Free text, matched against `search` fields — accents and case ignored by the database. */
  q?: string;
  /** Which fields `q` searches. Every text field when not given. */
  search?: readonly string[];
  /** "date" ascending, "-updated_at" descending. */
  sort?: string;
  /**
   * The page to return, 1-based. Given, `items` is THAT page alone — the
   * shape a table needs. Left out, `items` grows with loadMore(), which is
   * what a catalogue's "Show more" needs.
   */
  page?: number;
  /** How many a page holds: 12 unless given, at most 100. */
  pageSize?: number;
}

export interface ApiDetail {
  field?: string;
  code?: string;
  message?: string;
}

/** A refused request: the server's own words in `message`, the rest to branch on. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: ApiDetail[];
  readonly requestId: string;

  constructor(message: string, status: number, code = "", details: ApiDetail[] = [], requestId = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
    this.requestId = requestId;
  }
}

const UNREACHABLE = "The server could not be reached. Check the connection and try again.";

interface Envelope {
  error?: { code?: string; message?: unknown; details?: ApiDetail[]; request_id?: string };
}

/** The server's text: a 422's field messages, else the envelope's message, else the bare status. */
async function failure(res: Response): Promise<ApiError> {
  const body = (await res.json().catch(() => null)) as Envelope | null;
  const e = body?.error;
  if (!e || typeof e.message !== "string") return new ApiError(`The server answered ${res.status}.`, res.status);
  const details = e.details ?? [];
  const texts = details.map((d) => d.message).filter((m): m is string => Boolean(m));
  const message = e.code === "VALIDATION_FAILED" && texts.length > 0 ? texts.join(" ") : e.message;
  return new ApiError(message, res.status, e.code, details, e.request_id);
}

interface Options {
  body?: unknown;
  signal?: AbortSignal;
}

async function send<T>(method: string, path: string, opts: Options): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${base}/v1/${path}`, {
      method,
      credentials: "include",
      signal: opts.signal,
      headers: opts.body === undefined ? undefined : { "Content-Type": "application/json" },
      body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
    });
  } catch (err) {
    if (opts.signal?.aborted) throw err;
    throw new ApiError(UNREACHABLE, 0, "UNREACHABLE");
  }
  if (!res.ok) throw await failure(res);
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

/** The one function every request goes through: `path` is relative to /v1. */
export function request<T>(method: string, path: string, opts: Options = {}): Promise<T> {
  return track(send<T>(method, path, opts));
}

/** A file the server answers with: its bytes untouched (a CSV's byte-order mark must survive), its name and its row count. */
export interface Download {
  blob: Blob;
  filename: string;
  rows: number;
}

/** GET <path> as a file, with the session and the same error mapping as request(). */
export function download(path: string): Promise<Download> {
  return track(
    (async () => {
      let res: Response;
      try {
        res = await fetch(`${base}/v1/${path}`, { credentials: "include" });
      } catch {
        throw new ApiError(UNREACHABLE, 0, "UNREACHABLE");
      }
      if (!res.ok) throw await failure(res);
      const named = /filename="?([^";]+)"?/.exec(res.headers.get("Content-Disposition") ?? "");
      return { blob: await res.blob(), filename: named?.[1] ?? "download.csv", rows: Number(res.headers.get("X-Row-Count")) || 0 };
    })(),
  );
}

function addFilter(params: URLSearchParams, field: string, filter: Filter | undefined) {
  if (filter === undefined || filter === "") return;
  if (Array.isArray(filter)) {
    for (const one of filter as readonly (string | number)[]) if (one !== "") params.append(field, String(one));
    return;
  }
  if (typeof filter === "object") {
    const { from, to } = filter as { from?: string | number; to?: string | number };
    if (from !== undefined && from !== "") params.set(`${field}_from`, String(from));
    if (to !== undefined && to !== "") params.set(`${field}_to`, String(to));
    return;
  }
  params.set(field, String(filter));
}

/** The query string of one page: never invents a parameter the server does not define. */
export function listParams(query: Query, page: number, limit: number): string {
  const params = new URLSearchParams();
  for (const [field, filter] of Object.entries(query.where ?? {})) addFilter(params, field, filter);
  const q = (query.q ?? "").trim();
  if (q) {
    params.set("q", q);
    if (query.search && query.search.length > 0) params.set("search", query.search.join(","));
  }
  const sort = (query.sort ?? "").trim();
  if (sort) params.set("sort", sort);
  params.set("page", String(page));
  params.set("limit", String(limit));
  return params.toString();
}
