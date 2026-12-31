/**
 * What the sign-in, sign-up and session code asks of the backend:
 * POST /v1/auth/sign-in, POST /v1/auth/sign-up, POST /v1/auth/sign-out and
 * GET /v1/auth/session. The session is the server's cookie (HTTP-only, sent
 * with `credentials: "include"`); nothing here stores a token.
 */
import type { Account } from "./orders";

/** The API's base: the scaffold's own contract. Every request is `${apiBase}/v1/...`. */
export const apiBase: string = String(import.meta.env.VITE_API_URL ?? "/api").replace(/\/+$/, "");

/** What the server answered, or why there was no answer. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly detail: string;
  /** The field a 422 names, and what the server said about it. */
  readonly field: string;
  readonly reason: string;

  constructor(status: number, code: string, message: string, detail = "", field = "", reason = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.detail = detail;
    this.field = field;
    this.reason = reason;
  }
}

/** The person the server says is signed in. */
export interface ServerSession {
  id: string;
  name: string;
  email: string;
  role: string;
}

export type SignInResult = { account: Account } | { error: "mismatch" };
export type SignUpResult = { account: Account } | { error: "taken" };

export async function send(method: string, path: string, body?: unknown, keepalive = false): Promise<Response> {
  try {
    return await fetch(`${apiBase}/v1${path}`, {
      method,
      credentials: "include",
      keepalive,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "NETWORK", "The server could not be reached. Check the connection and try again.");
  }
}

interface Envelope {
  error?: { code?: string; message?: string; details?: { code?: string; field?: string; message?: string }[] };
}

/** The error the server's envelope describes; a body that is not one still gives a status. */
export async function failure(res: Response): Promise<ApiError> {
  const body = (await res.json().catch(() => ({}))) as Envelope;
  const e = body.error;
  const d = e?.details?.[0];
  return new ApiError(res.status, e?.code ?? "UNKNOWN", e?.message ?? `The server answered ${res.status}.`, d?.code ?? "", d?.field ?? "", d?.message ?? "");
}

async function person(res: Response): Promise<Account> {
  return (await res.json()) as Account;
}

/** 200 → the account; 401 → the one mismatch message; anything else throws. */
export async function requestSignIn(email: string, password: string): Promise<SignInResult> {
  const res = await send("POST", "/auth/sign-in", { email, password });
  if (res.ok) return { account: await person(res) };
  if (res.status === 401) return { error: "mismatch" };
  throw await failure(res);
}

/** 201 → the account; 409 EMAIL_TAKEN → taken; anything else throws. */
export async function requestSignUp(name: string, email: string, password: string): Promise<SignUpResult> {
  const res = await send("POST", "/auth/sign-up", { name, email, password });
  if (res.ok) return { account: await person(res) };
  const error = await failure(res);
  if (error.status === 409 && error.detail === "EMAIL_TAKEN") return { error: "taken" };
  throw error;
}

/** Who is signed in: the person, or null for 401. Any other failure throws. */
export async function requestSession(): Promise<ServerSession | null> {
  const res = await send("GET", "/auth/session");
  if (res.ok) return (await res.json()) as ServerSession;
  if (res.status === 401) return null;
  throw await failure(res);
}

/** Ends the session on the server. The page does not wait for it, so it survives navigation. */
export function requestSignOut(): void {
  send("POST", "/auth/sign-out", undefined, true).catch(() => undefined);
}
