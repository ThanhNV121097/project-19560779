import { afterEach, describe, expect, it, vi } from "vitest";
import { deleteOrder, failureText, orderActions } from "../lib/order-record";
import type { Order } from "../lib/orders";
import { json, stubFetch } from "./fake-api";

const order: Order = { id: "o1", code: "#1001", customer: "Harbour Cafe", address: "3 Quay Street", date: "2026-12-31", driverId: "d1", status: "assigned" };

afterEach(() => vi.unstubAllGlobals());

describe("deleting an order", () => {
  it("sends DELETE /v1/orders/{id} and resolves on 204", async () => {
    const fetchStub = stubFetch(() => json(204));
    await deleteOrder(order);
    const [url, init] = fetchStub.mock.calls[0] as unknown as [string, RequestInit];
    expect(String(url)).toBe("/api/v1/orders/o1");
    expect(init.method).toBe("DELETE");
  });

  it("throws the server's own words when it refuses a delivered order", async () => {
    stubFetch(() => json(409, { error: { code: "CONFLICT", message: "A delivered order stays in the records.", details: [{ code: "DELIVERED_LOCKED" }] } }));
    await expect(deleteOrder({ ...order, status: "delivered" })).rejects.toThrow("A delivered order stays in the records.");
  });
});

describe("the manager's delivered mark", () => {
  it("posts deliver and undo-delivery with no body and returns the server's order", async () => {
    const delivered = { ...order, status: "delivered", late: "ok", minutesPast: null };
    const fetchStub = stubFetch(() => json(200, delivered));
    await expect(orderActions.deliver(order)).resolves.toEqual(delivered);
    await orderActions.undo(order);
    const calls = fetchStub.mock.calls as unknown as [string, RequestInit][];
    expect(calls.map(([u, i]) => `${i.method} ${String(u)}`)).toEqual([
      "POST /api/v1/orders/o1/deliver",
      "POST /api/v1/orders/o1/undo-delivery",
    ]);
    expect(calls[0][1].body).toBeUndefined();
  });

  it("surfaces a refusal and leaves the order as it was", async () => {
    stubFetch(() => json(409, { error: { code: "CONFLICT", message: "A driver is needed before an order can be marked delivered.", details: [{ code: "NO_DRIVER" }] } }));
    await expect(orderActions.deliver({ ...order, driverId: undefined })).rejects.toThrow("A driver is needed");
  });
});

describe("failureText", () => {
  it("says the server's words, else the fallback", () => {
    expect(failureText(new Error("nope"), "x")).toBe("nope");
    expect(failureText("boom", "x")).toBe("x");
  });
});
