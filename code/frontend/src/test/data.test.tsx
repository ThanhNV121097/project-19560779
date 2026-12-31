import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, deleteRecord, saveRecord, useCollection, useRecord, type Row } from "../data";
import { listParams } from "../lib/site-data-from-the-database";
import { json, stubFetch } from "./fake-api";

afterEach(() => { vi.unstubAllGlobals(); });

const orders: Row[] = Array.from({ length: 30 }, (_, i) => ({ id: `o${i + 1}`, code: `#${1001 + i}`, customer: `Customer ${i + 1}` }));

/** An orders endpoint over `orders`: page and limit only. */
function serveOrders() {
  return stubFetch((url) => {
    if (!url.pathname.endsWith("/v1/orders")) return json(404, { error: { code: "NOT_FOUND", message: "Not found." } });
    const limit = Number(url.searchParams.get("limit"));
    const page = Number(url.searchParams.get("page"));
    return json(200, { items: orders.slice((page - 1) * limit, page * limit), total: orders.length, page, limit });
  });
}

const askedFor = (stub: ReturnType<typeof stubFetch>) =>
  stub.mock.calls.map(([url]) => new URL(String(url), "http://localhost"));

describe("the query the server is sent", () => {
  it("repeats a list, bounds a range, drops what is empty and keeps the search words", () => {
    const p = new URLSearchParams(listParams({
      where: { driverId: ["a", "b"], status: "", late: undefined, date: { from: "2026-12-28", to: "2026-12-30" }, open: false },
      q: "  cafe leon ", search: ["customer", "code"], sort: "-updated_at",
    }, 3, 12));
    expect(p.getAll("driverId")).toEqual(["a", "b"]);
    expect(p.has("status")).toBe(false);
    expect(p.has("late")).toBe(false);
    expect(p.get("date_from")).toBe("2026-12-28");
    expect(p.get("date_to")).toBe("2026-12-30");
    expect(p.get("open")).toBe("false");
    expect(p.get("q")).toBe("cafe leon");
    expect(p.get("search")).toBe("customer,code");
    expect(p.get("sort")).toBe("-updated_at");
    expect([p.get("page"), p.get("limit")]).toEqual(["3", "12"]);
  });

  it("sends neither search nor sort that was not asked for", () => {
    const p = new URLSearchParams(listParams({ search: ["customer"] }, 1, 12));
    expect([...p.keys()]).toEqual(["page", "limit"]);
  });
});

describe("useCollection", () => {
  it("fetches page 1 on mount and appends the next page on loadMore", async () => {
    const stub = serveOrders();
    const { result } = renderHook(() => useCollection("orders"));
    expect(result.current.loading).toBe(true);
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.items).toHaveLength(12);
    expect(result.current.total).toBe(30);
    expect(result.current.pages).toBe(3);
    expect(result.current.hasMore).toBe(true);
    const first = result.current.items.slice();

    act(() => { result.current.loadMore(); });
    await waitFor(() => expect(result.current.items).toHaveLength(24));
    expect(result.current.items.slice(0, 12)).toEqual(first);
    expect(askedFor(stub).map((u) => u.searchParams.get("page"))).toEqual(["1", "2"]);
    expect(askedFor(stub)[1].searchParams.get("limit")).toBe("12");
  });

  it("holds the limit at 100 and sends it", async () => {
    const stub = serveOrders();
    renderHook(() => useCollection("orders", { pageSize: 5000 }));
    await waitFor(() => expect(stub).toHaveBeenCalled());
    expect(askedFor(stub)[0].searchParams.get("limit")).toBe("100");
  });

  it("answers the page asked for alone, and the last page when it is past the end", async () => {
    const stub = serveOrders();
    const { result } = renderHook(() => useCollection("orders", { page: 9 }));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.page).toBe(3);
    expect(result.current.items).toHaveLength(6);
    expect(askedFor(stub).map((u) => u.searchParams.get("page"))).toEqual(["9", "3"]);
  });

  it("asks the server again when the search changes, from page 1, and never filters the page it holds", async () => {
    const stub = serveOrders();
    const { result, rerender } = renderHook(({ q }) => useCollection("orders", { q, search: ["customer"] }), { initialProps: { q: "" } });
    await waitFor(() => expect(result.current.loading).toBe(false));
    rerender({ q: "customer 7" });
    await waitFor(() => expect(askedFor(stub)).toHaveLength(2));
    const last = askedFor(stub)[1].searchParams;
    expect([last.get("q"), last.get("search"), last.get("page")]).toEqual(["customer 7", "customer", "1"]);
    await waitFor(() => expect(result.current.loading).toBe(false));
  });

  it("reports an error, not an endless loading, when the API is unreachable", async () => {
    stubFetch(() => { throw new TypeError("Failed to fetch"); });
    const { result } = renderHook(() => useCollection("orders"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.error?.message).toContain("could not be reached");
    expect(result.current.items).toEqual([]);
  });

  it("reports the server's refusal of a list", async () => {
    stubFetch(() => json(404, { error: { code: "NOT_FOUND", message: "Not found." } }));
    const { result } = renderHook(() => useCollection("orders"));
    await waitFor(() => expect(result.current.error).not.toBeNull());
    expect(result.current.error).toBeInstanceOf(ApiError);
    expect((result.current.error as ApiError).status).toBe(404);
    expect(result.current.loading).toBe(false);
  });

  it("fetches again, from the first page, after a write on its collection", async () => {
    const stub = serveOrders();
    const { result } = renderHook(() => useCollection("orders"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    stub.mockImplementation(async (input, init) => {
      const url = new URL(String(input), "http://localhost");
      return init?.method === "POST" ? json(201, { id: "o31", code: "#1031" }) :
        json(200, { items: orders.slice(0, 12), total: 31, page: Number(url.searchParams.get("page")), limit: 12 });
    });
    await act(async () => { await saveRecord("orders", { id: "", code: "#1031" }); });
    await waitFor(() => expect(result.current.total).toBe(31));
  });
});

describe("useRecord", () => {
  it("answers the record", async () => {
    stubFetch(() => json(200, { id: "rules", graceMinutes: 10 }));
    const { result } = renderHook(() => useRecord("settings", "rules"));
    expect(result.current.loading).toBe(true);
    await waitFor(() => expect(result.current.item?.graceMinutes).toBe(10));
    expect(result.current.loading).toBe(false);
  });

  it("reports not found for a 404, which is not an error", async () => {
    stubFetch(() => json(404, { error: { code: "NOT_FOUND", message: "Not found." } }));
    const { result } = renderHook(() => useRecord("orders", "nobody"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.item).toBeUndefined();
    expect(result.current.error).toBeNull();
  });

  it("sends nothing without an id", () => {
    const stub = stubFetch(() => json(200, {}));
    const { result } = renderHook(() => useRecord("orders", undefined));
    expect(result.current).toEqual({ item: undefined, loading: false, error: null });
    expect(stub).not.toHaveBeenCalled();
  });
});

describe("a write's body", () => {
  it("never carries the late flag or updated_at, on a change or an add", async () => {
    const stub = stubFetch((_url, init) => json(init.method === "POST" ? 201 : 200, { id: "o1" }));
    const row = { id: "o1", code: "#1", customer: "Cafe", late: "overdue", updated_at: "2026-12-31T08:00:00+00:00" };
    await saveRecord("orders", row);
    await saveRecord("orders", { ...row, id: "" });
    const sent = stub.mock.calls.map(([, init]) => JSON.parse(String(init?.body)) as Record<string, unknown>);
    expect(stub.mock.calls.map(([, init]) => init?.method)).toEqual(["PUT", "POST"]);
    for (const body of sent) {
      expect(body).not.toHaveProperty("late");
      expect(body).not.toHaveProperty("updated_at");
      expect(body).toHaveProperty("customer", "Cafe");
    }
  });
});

describe("a refused write", () => {
  it("carries the server's words, status and code", async () => {
    stubFetch(() => json(401, { error: { code: "UNAUTHENTICATED", message: "Sign in to do this." } }));
    const err = await saveRecord("orders", { id: "o1", code: "#1" }).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ message: "Sign in to do this.", status: 401, code: "UNAUTHENTICATED" });
  });

  it("falls back to the status when the answer is not the server's", async () => {
    stubFetch(() => new Response("<html>Bad gateway</html>", { status: 502 }));
    await expect(deleteRecord("orders", "o1")).rejects.toThrow("The server answered 502.");
  });
});
