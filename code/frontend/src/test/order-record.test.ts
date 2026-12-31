import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { serveSampleBoard } from "./fake-api";
import { collections, setCollection, type Row } from "../data";
import { deleteOrder, failureText, orderActions } from "../lib/order-record";
import { DEFAULT_RULES, type Order } from "../lib/orders";

const now = { day: "2026-12-31", time: "18:25" };
const open: Order = { id: "o1", code: "#1001", customer: "Harbour Cafe", address: "3 Quay Street", date: now.day, driverId: "d1", status: "assigned" };
const waiting: Order = { ...open, id: "o2", code: "#1002", driverId: undefined, status: "waiting" };

function seed(...orders: Order[]) {
  setCollection("orders", orders as unknown as Row[]);
}
const ids = () => collections().orders.map((r) => r.id);

beforeEach(() => { serveSampleBoard(); });
afterEach(() => { vi.unstubAllGlobals(); });

describe("deleting an order", () => {
  it("removes an open order", async () => {
    seed(open, waiting);
    await deleteOrder(open);
    expect(ids()).toEqual(["o2"]);
  });

  it("refuses a delivered order and keeps it", async () => {
    const done: Order = { ...open, status: "delivered" };
    seed(done);
    await expect(deleteOrder(done)).rejects.toThrow("A delivered order stays in the records.");
    expect(ids()).toEqual(["o1"]);
  });
});

describe("the manager's delivered mark", () => {
  const act = orderActions(DEFAULT_RULES, now);

  it("delivers an assigned order, keeps its driver, and undo clears the mark", async () => {
    seed(open);
    const delivered = await act.deliver(open);
    expect(delivered.status).toBe("delivered");
    expect(delivered.driverId).toBe("d1");
    expect(delivered.late).toBe("overdue");
    const undone = await act.undo(delivered);
    expect(undone.status).toBe("assigned");
    expect(undone.driverId).toBe("d1");
  });

  it("refuses an order with no driver", async () => {
    seed(waiting);
    await expect(act.deliver(waiting)).rejects.toThrow("A driver is needed");
    expect(collections().orders[0].status).toBe("waiting");
  });

  it("counts minutes past only for an open late order of today", () => {
    expect(act.minutesPast(open)).toBe(25);
    expect(act.minutesPast({ ...open, date: "2026-12-30" })).toBeNull();
    expect(act.minutesPast({ ...open, status: "delivered" })).toBeNull();
  });
});

describe("failureText", () => {
  it("says the server's words, else the fallback", () => {
    expect(failureText(new Error("nope"), "x")).toBe("nope");
    expect(failureText("boom", "x")).toBe("x");
  });
});
