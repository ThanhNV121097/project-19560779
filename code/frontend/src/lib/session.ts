import { useSyncExternalStore } from "react";
import { demoMode } from "./demo";
import { track } from "./first-data";
import { requestSession, requestSignOut } from "./account-sign-up-sign-in-and-manager-driver-roles";

/**
 * Who is signed in, on this browser.
 *
 * On the running site the server decides: sign-in and sign-up answer the
 * person and set an HTTP-only cookie, and every page load asks
 * GET /v1/auth/session who that cookie belongs to (a 401 means nobody). The
 * answer is kept in memory only; the browser stores no token and no role.
 *
 * In demo mode (the Studio's preview, the walk) the design's own sample
 * visitor is read from localStorage "agentteam:session" as {"email","name","role"},
 * which src/canvas-mode.ts writes before the page starts.
 *
 *   useSession()         the person signed in, or null.
 *   useSessionReady()    false until the first lookup has ended, so a page
 *                        gated by role draws nothing rather than a refusal.
 *   startSession(s)      keeps the person sign-in or sign-up answered.
 *   signIn(email, name?, role?)  demo mode's local sign-in (the sample buttons).
 *   signOut()            ends the session here at once and on the server.
 *   useRole(), allowed() the role the person acts as, and the role check.
 */

export interface Session {
  email: string;
  name: string;
  /** The account's id, when the server made the session. */
  id?: string;
  /** "manager" or "driver"; absent on a visitor with none. */
  role?: string;
}

const KEY = "agentteam:session";

/** Where the demo session is kept when the browser refuses storage: this page only. */
let memory: string | null = null;

function load(): string | null {
  try {
    return localStorage.getItem(KEY);
  } catch {
    return memory;
  }
}

function store(raw: string | null) {
  memory = raw;
  try {
    if (raw === null) localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, raw);
  } catch {
    // Storage refused (a private window, a sandbox): the session lasts this page.
  }
}

/** "lan.tran@example.com" → "Lan Tran": a name to greet with when none was given. */
function nameFrom(email: string): string {
  const words = email.split("@")[0].split(/[._-]+/).filter(Boolean);
  return words.map((w) => w[0].toUpperCase() + w.slice(1)).join(" ") || email;
}

function parse(raw: string | null): Session | null {
  if (!raw) return null;
  try {
    const v = JSON.parse(raw) as { email?: unknown; name?: unknown; role?: unknown } | null;
    const email = typeof v?.email === "string" ? v.email.trim() : "";
    if (!email) return null;
    const name = typeof v?.name === "string" ? v.name.trim() : "";
    const session: Session = { email, name: name || nameFrom(email) };
    const role = typeof v?.role === "string" ? v.role.trim().toLowerCase() : "";
    if (role) session.role = role;
    return session;
  } catch {
    return null;
  }
}

// The demo session as read last, kept while its text is the same: React asks
// for it on every render and must get the same object back when nothing changed.
let lastRaw: string | null | undefined;
let last: Session | null = null;

function readDemo(): Session | null {
  const raw = load();
  if (raw !== lastRaw) {
    lastRaw = raw;
    last = parse(raw);
  }
  return last;
}

/** The person the server (or sign-in) named; the one source outside demo mode. */
let server: Session | null = null;
let ready = false;
/** Bumped by every change made here, so a slower lookup never undoes a newer sign-in or sign-out. */
let epoch = 0;

const listeners = new Set<() => void>();

function changed() {
  listeners.forEach((l) => l());
}

function read(): Session | null {
  return demoMode() ? readDemo() : server;
}

function subscribe(onChange: () => void) {
  listeners.add(onChange);
  // Another tab signing in or out, or the Studio's frame setting the visitor.
  const onStorage = (e: StorageEvent) => {
    if (e.key === KEY || e.key === null) onChange();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(onChange);
    window.removeEventListener("storage", onStorage);
  };
}

/** The person signed in, or null. */
export function useSession(): Session | null {
  return useSyncExternalStore(subscribe, read, () => null);
}

const isReady = () => ready || demoMode();

/** False until the first session lookup has ended; a role-gated page waits for it. */
export function useSessionReady(): boolean {
  return useSyncExternalStore(subscribe, isReady, () => true);
}

/** Asks the server who is signed in. A failure is a signed-out screen, never an error page. */
async function lookup() {
  const asked = epoch;
  const found = await track(requestSession().catch(() => null));
  if (asked === epoch) {
    server = found ? { id: found.id, email: found.email, name: found.name, role: found.role } : null;
  }
  ready = true;
  changed();
}

/** Keeps the person the server signed in, answered by sign-in or sign-up. */
export function startSession(session: Session): void {
  epoch += 1;
  server = session;
  ready = true;
  changed();
}

if (typeof window !== "undefined") {
  if (!demoMode()) void lookup();
  // A role changed on another device, or a session that ran out, shows without a reload.
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible" && !demoMode() && server) void lookup();
  });
}

/**
 * Signs in as email without asking the server. Only demo mode's sample
 * buttons, the Studio's frame and the tests use it: the running site signs in
 * through requestSignIn and startSession.
 */
export function signIn(email: string, name?: string, role?: string): void {
  const address = email.trim();
  if (!address) return;
  const session: Session = { email: address, name: name?.trim() || nameFrom(address) };
  const acting = role?.trim().toLowerCase();
  if (acting) session.role = acting;
  store(JSON.stringify(session));
  startSession(session);
}

/** Signs the person out here at once, and on the server without waiting for it. */
export function signOut(): void {
  const wasServer = server !== null;
  store(null);
  epoch += 1;
  server = null;
  ready = true;
  changed();
  if (wasServer && !demoMode()) requestSignOut();
}

/**
 * The role the person acts as, lowercased, or "" when nobody is signed in.
 */
export function useRole(): string {
  return useSession()?.role ?? "";
}

/**
 * Whether the person may enter an area open to `roles`.
 *
 * An empty list is open to anyone signed in. Nobody signed in is never
 * allowed: a role check is not a sign-in check, and a page open to
 * ["manager"] must refuse a person with no role exactly as it refuses a driver.
 */
export function allowed(session: Session | null, roles?: readonly string[]): boolean {
  if (!session) return false;
  if (!roles || roles.length === 0) return true;
  const role = session.role ?? "";
  return roles.some((r) => r.trim().toLowerCase() === role);
}
