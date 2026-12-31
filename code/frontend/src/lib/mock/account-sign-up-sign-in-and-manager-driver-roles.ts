/**
 * The auth story's mock: what the sign-in and sign-up pages ask of the
 * backend. Deleted in the backend step, when these two calls become
 * POST /v1/auth/sign-in and POST /v1/auth/sign-up.
 *
 * Sample members (the design's own accounts) sign in with SAMPLE_PASSWORD;
 * anyone who signs up here signs in with the password they chose.
 */
import { collections, saveRecord, type Row } from "../../data";
import type { Account } from "../orders";

export const SAMPLE_PASSWORD = "sample-pass";

export type SignInResult = { account: Account } | { error: "mismatch" };
export type SignUpResult = { account: Account } | { error: "taken" };

const chosen = new Map<string, string>();

function byEmail(email: string): Row | undefined {
  return (collections().accounts ?? []).find((a) => String(a.email).toLowerCase() === email);
}

export async function requestSignIn(email: string, password: string): Promise<SignInResult> {
  const row = byEmail(email.trim().toLowerCase());
  const expected = row ? chosen.get(row.id) ?? (row._source === "assumed" ? SAMPLE_PASSWORD : undefined) : undefined;
  if (!row || expected !== password) return { error: "mismatch" };
  return { account: row as unknown as Account };
}

/** The first account becomes the manager when nobody can manage; every later one is a driver. */
export async function requestSignUp(name: string, email: string, password: string): Promise<SignUpResult> {
  const typed = email.trim().toLowerCase();
  if (byEmail(typed)) return { error: "taken" };
  const managed = (collections().accounts ?? []).some((a) => a.role === "manager");
  const saved = await saveRecord("accounts", { id: "", name: name.trim(), email: typed, role: managed ? "driver" : "manager" });
  chosen.set(saved.id, password);
  return { account: saved as unknown as Account };
}
