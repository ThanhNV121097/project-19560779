import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, requestSession, requestSignIn, requestSignUp } from "../lib/account-sign-up-sign-in-and-manager-driver-roles";

const answer = (status: number, body?: unknown) =>
  vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status }));

afterEach(() => vi.unstubAllGlobals());

describe("the auth client", () => {
  it("signs in through /v1/auth/sign-in with the cookie", async () => {
    const fetcher = answer(200, { id: "1", name: "Mira", email: "mira@example.com", role: "manager" });
    vi.stubGlobal("fetch", fetcher);
    expect(await requestSignIn("mira@example.com", "correct horse")).toEqual({
      account: { id: "1", name: "Mira", email: "mira@example.com", role: "manager" },
    });
    const [url, init] = fetcher.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("/api/v1/auth/sign-in");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(String(init.body))).toEqual({ email: "mira@example.com", password: "correct horse" });
  });

  it("reads a 401 as the one mismatch and any other failure as a throw", async () => {
    vi.stubGlobal("fetch", answer(401, { error: { code: "UNAUTHENTICATED", message: "That email and password do not match." } }));
    expect(await requestSignIn("a@b.co", "x")).toEqual({ error: "mismatch" });
    vi.stubGlobal("fetch", answer(429, { error: { code: "RATE_LIMITED", message: "Too many requests." } }));
    await expect(requestSignIn("a@b.co", "x")).rejects.toMatchObject({ status: 429, code: "RATE_LIMITED" });
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
    await expect(requestSignIn("a@b.co", "x")).rejects.toBeInstanceOf(ApiError);
  });

  it("reads a 409 EMAIL_TAKEN as taken and a 422 as a throw", async () => {
    vi.stubGlobal("fetch", answer(409, { error: { code: "CONFLICT", message: "x", details: [{ field: "email", code: "EMAIL_TAKEN" }] } }));
    expect(await requestSignUp("Kit", "kit@example.com", "12345678")).toEqual({ error: "taken" });
    vi.stubGlobal("fetch", answer(422, { error: { code: "VALIDATION_FAILED", message: "x", details: [{ field: "name", code: "REQUIRED" }] } }));
    await expect(requestSignUp("", "kit@example.com", "12345678")).rejects.toMatchObject({ status: 422 });
  });

  it("answers null for a session lookup with no session", async () => {
    vi.stubGlobal("fetch", answer(401, { error: { code: "UNAUTHENTICATED", message: "Sign in to do this." } }));
    expect(await requestSession()).toBeNull();
  });
});
