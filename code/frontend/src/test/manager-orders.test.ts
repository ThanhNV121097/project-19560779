import { afterEach, describe, expect, it, vi } from "vitest";
import { exportOrders } from "../lib/manager-orders-add-edit-and-assign-to-drivers";
import { createOrder, OrderRefusal, updateOrder, type OrderInput } from "../lib/orderWrites";
import { ApiError } from "../data";

const input: OrderInput = {
  code: "#1211", customer: "Harbour Cafe", address: "3 Quay Street", date: "2026-12-31",
  dueBy: "", items: "", notes: "", driverId: "",
};

const answer = (status: number, body?: unknown, headers?: Record<string, string>) =>
  vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status, headers }));

const refusal = (status: number, code: string, message: string, field: string, detail: string) =>
  answer(status, { error: { code, message, details: [{ field, code: detail, message }] } });

afterEach(() => vi.unstubAllGlobals());

describe("the order writes", () => {
  it("adds an order without sending the preview code and returns what the server saved", async () => {
    const saved = { ...input, id: "o1", code: "#1212", status: "waiting" };
    const fetcher = answer(201, saved);
    vi.stubGlobal("fetch", fetcher);
    expect(await createOrder(input)).toEqual(saved);
    const [url, init] = fetcher.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("/api/v1/orders");
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(String(init.body))).not.toHaveProperty("code");
  });

  it("changes an order with PUT /v1/orders/<id>", async () => {
    const fetcher = answer(200, { ...input, id: "o1" });
    vi.stubGlobal("fetch", fetcher);
    await updateOrder("o1", { ...input, address: "9 Mill Road" });
    const [url, init] = fetcher.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("/api/v1/orders/o1");
    expect(init.method).toBe("PUT");
    expect(JSON.parse(String(init.body))).toMatchObject({ code: "#1211", address: "9 Mill Road" });
  });

  it("turns a 422 and the 409 into refusals that name their field and say the server's words", async () => {
    vi.stubGlobal("fetch", refusal(422, "VALIDATION_FAILED", "Customer is at most 60 characters.", "customer", "TOO_LONG"));
    await expect(createOrder(input)).rejects.toMatchObject({ status: 422, field: "customer", message: "Customer is at most 60 characters." });

    const locked = "A delivered order cannot be reassigned. Undo the delivery first.";
    vi.stubGlobal("fetch", refusal(409, "CONFLICT", locked, "driverId", "DELIVERED_LOCKED"));
    const err = await updateOrder("o1", input).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(OrderRefusal);
    expect(err).toMatchObject({ status: 409, field: "driverId", message: locked });
  });

  it("leaves a server that failed or could not be reached as it is", async () => {
    vi.stubGlobal("fetch", answer(503, { error: { code: "UNAVAILABLE", message: "The service is unavailable. Try again shortly." } }));
    const down = await createOrder(input).catch((e: unknown) => e);
    expect(down).toBeInstanceOf(ApiError);
    expect(down).not.toBeInstanceOf(OrderRefusal);
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")));
    await expect(updateOrder("o1", input)).rejects.toMatchObject({ code: "UNREACHABLE" });
  });
});

describe("the CSV export", () => {
  function stubFile() {
    const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => undefined);
    // jsdom has no object URLs, so there is nothing to spy on: define them.
    Object.defineProperty(URL, "createObjectURL", { value: vi.fn(() => "blob:orders"), configurable: true, writable: true });
    Object.defineProperty(URL, "revokeObjectURL", { value: vi.fn(), configurable: true, writable: true });
    const fetcher = answer(200, undefined, {
      "Content-Type": "text/csv; charset=utf-8",
      "Content-Disposition": 'attachment; filename="orders-2026-12-31.csv"',
      "X-Row-Count": "7",
    });
    vi.stubGlobal("fetch", fetcher);
    return { click, fetcher };
  }

  it("asks for every order the filters match, with no page", async () => {
    const { click, fetcher } = stubFile();
    const rows = await exportOrders({ q: "cafe", search: ["code", "customer"], sort: "-date", where: { status: "waiting", driverId: "" } });
    expect(rows).toBe(7);
    const url = String((fetcher.mock.calls[0] as [string])[0]);
    expect(url.startsWith("/api/v1/orders/export?")).toBe(true);
    const params = new URL(url, "http://x").searchParams;
    expect(Object.fromEntries(params)).toEqual({ q: "cafe", search: "code,customer", sort: "-date", status: "waiting" });
    expect(click).toHaveBeenCalledOnce();
    click.mockRestore();
  });

  it("asks for one page of the table for \"Export these N\"", async () => {
    const { click, fetcher } = stubFile();
    await exportOrders({ sort: "customer" }, { page: 2, size: 20 });
    const params = new URL(String((fetcher.mock.calls[0] as [string])[0]), "http://x").searchParams;
    expect(Object.fromEntries(params)).toEqual({ sort: "customer", page: "2", limit: "20" });
    click.mockRestore();
  });

  it("says why when the server refuses", async () => {
    vi.stubGlobal("fetch", answer(403, { error: { code: "PERMISSION_DENIED", message: "You do not have access to this." } }));
    await expect(exportOrders({})).rejects.toMatchObject({ status: 403, message: "You do not have access to this." });
  });
});
