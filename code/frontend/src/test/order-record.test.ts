import { afterEach, describe, expect, it, vi } from "vitest";
import { json, stubFetch } from "./fake-api";
import { collections, setCollection, type Row } from "../data";
import { deleteOrder, failureText, orderActions } from "../lib/order-record";
import type { Order } from "../lib/orders";

const open: Order = { id: "o1", code: "#1001", customer: "Harbour Cafe", address: "3 Quay Street", date: "2026-12-31", driverId: "d1", status: "assigned" };

const ids = () => collections().orders.map((r) => r.id);

afterEach(() => { vi.unstubAllGlobals(); });

describe("deleting an order", () => {
  it("sends DELETE and drops the order from the cache", async () => {
    setCollection("orders", [open as unknown as Row]);
    const fetchStub = stubFetch(() => json(204));
    await deleteOrder(open);
    const [url, init] = fetchStub.mock.calls[0] as unknown as [string, RequestInit];
    expect(String(url)).toContain("/v1/orders/o1");
    expect(init.method).toBe("DELETE");
    expect(ids()).toEqual([]);
  });

  it("shows the server's words for a delivered order and keeps it", async () => {
    setCollection("orders", [{ ...open, status: "delivered" } as unknown as Row]);
    stubFetch(() => json(409, { error: { code: "CONFLICT", message: "A delivered order stays in the records." } }));
    await expect(deleteOrder(open)).rejects.toThrow("A delivered order stays in the records.");
    expect(ids()).toEqual(["o1"]);
  });
});

describe("the manager's delivered mark", () => {
  it("posts deliver and undo with no body and answers the server's order", async () => {
    const delivered = { ...open, status: "delivered" as const };
    const fetchStub = stubFetch((url) => json(200, url.pathname.endsWith("/deliver") ? delivered : open));
    expect(await orderActions.deliver(open)).toEqual(delivered);
    expect(await orderActions.undo(delivered)).toEqual(open);
    const calls = fetchStub.mock.calls as unknown as [string, RequestInit][];
    expect(calls.map(([url]) => new URL(String(url), "http://localhost").pathname.replace(/^.*\/v1/, ""))).toEqual([
      "/orders/o1/deliver", "/orders/o1/undo-delivery",
    ]);
    expect(calls.every(([, init]) => init.method === "POST" && init.body === undefined)).toBe(true);
  });

  it("refuses with the server's message and changes nothing", async () => {
    stubFetch(() => json(409, { error: { code: "CONFLICT", message: "A driver is needed before an order can be marked delivered." } }));
    await expect(orderActions.deliver({ ...open, driverId: undefined })).rejects.toThrow("A driver is needed");
  });
});

describe("failureText", () => {
  it("says the server's words, else the fallback", () => {
    expect(failureText(new Error("nope"), "x")).toBe("nope");
    expect(failureText("boom", "x")).toBe("x");
  });
});
