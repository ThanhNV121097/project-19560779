import { describe, expect, it } from "vitest";
import {
  assign, deliver, driverRows, figures, isLate, minutesOver, normalise, onTimeRate, sampleDay,
  series, undoDeliver, weekStart, workedDays, type Account, type Order, type Rules,
} from "../lib/orders";
import { niceMax, smoothPath, toPoints } from "../lib/chart";

const rules: Rules = { graceMinutes: 10, dayCutoff: "18:00" };
const now = { day: "2026-12-31", time: "13:20" };
const order = (over: Partial<Order> = {}): Order => ({
  id: "o1", code: "#1", customer: "C", address: "A", date: "2026-12-31", dueBy: "13:00", driverId: "d", status: "assigned", ...over,
});

describe("late rule", () => {
  it("is not late exactly at the end of the grace time", () => {
    expect(isLate(order({ dueBy: "13:10" }), rules, now)).toBe(false);
    expect(isLate(order({ dueBy: "13:09" }), rules, now)).toBe(true);
  });
  it("uses the day's cut-off when an order has no time", () => {
    expect(isLate(order({ dueBy: "" }), rules, now)).toBe(false);
    expect(isLate(order({ dueBy: "" }), rules, { ...now, time: "18:01" })).toBe(true);
  });
  it("carries an undelivered order from an earlier day as late, and never a future one", () => {
    expect(isLate(order({ date: "2026-12-30", dueBy: "23:00" }), rules, now)).toBe(true);
    expect(isLate(order({ date: "2027-01-01", dueBy: "00:00" }), rules, now)).toBe(false);
  });
  it("keeps how a delivered order arrived, whatever the time is now", () => {
    expect(isLate(order({ status: "delivered", late: "ok" }), rules, now)).toBe(false);
    expect(minutesOver(order({ status: "delivered", late: "overdue" }), rules, now)).toBe(0);
    expect(minutesOver(order(), rules, now)).toBe(20);
  });
});

describe("assigning and delivering", () => {
  it("sets the status with the driver", () => {
    expect(assign(order({ driverId: "", status: "waiting" }), "d", rules, now).status).toBe("assigned");
    expect(assign(order(), "", rules, now).status).toBe("waiting");
  });
  it("stamps late on delivery and can be undone", () => {
    const done = deliver(order(), rules, now);
    expect(done).toMatchObject({ status: "delivered", late: "overdue" });
    expect(undoDeliver(done, rules, now).status).toBe("assigned");
  });
  it("only changes an order that is out of date", () => {
    expect(normalise(order({ late: "overdue" }), rules, now)).toBeNull();
    expect(normalise(order({ status: "waiting", late: "overdue" }), rules, now)?.status).toBe("assigned");
  });
});

describe("figures", () => {
  const list = [
    order({ id: "a", status: "delivered", late: "ok" }),
    order({ id: "b", status: "delivered", late: "overdue" }),
    order({ id: "c" }),
    order({ id: "d", driverId: "", status: "waiting", dueBy: "17:00" }),
  ];
  it("counts the day", () => {
    expect(figures(list, rules, now)).toEqual({ total: 4, delivered: 2, open: 2, waiting: 1, lateNow: 1, late: 2 });
  });
  it("has no on-time share with nothing delivered", () => {
    expect(onTimeRate([])).toBeNull();
    expect(onTimeRate(list)).toBe(50);
  });
  it("counts each driver, and not the manager", () => {
    const team: Account[] = [
      { id: "d", name: "D", email: "d@example.com", role: "driver" },
      { id: "m", name: "M", email: "m@example.com", role: "manager" },
    ];
    expect(driverRows(list, team, rules, now)).toHaveLength(1);
    expect(driverRows(list, team, rules, now)[0].total).toBe(3);
  });
  it("finds the week and the days worked", () => {
    expect(weekStart("2026-12-31")).toBe("2026-12-28");
    expect(weekStart("2027-01-03")).toBe("2026-12-28");
    expect(workedDays(list, "2026-12-31", 5)).toEqual(["2026-12-31"]);
    expect(series(list, ["2026-12-30"], rules, now)).toEqual([{ day: "2026-12-30", delivered: 0, late: 0 }]);
  });
  it("takes the sample day from sample records only", () => {
    expect(sampleDay([order({ _source: "assumed" }), order({ date: "2027-02-01" })])).toBe("2026-12-31");
    expect(sampleDay([])).toBe("");
  });
});

describe("chart", () => {
  it("draws nothing for no points and a curve for some", () => {
    expect(smoothPath([])).toBe("");
    expect(smoothPath(toPoints([1, 3, 2], niceMax([1, 3, 2]))).startsWith("M 0")).toBe(true);
    expect(niceMax([0])).toBe(4);
    expect(niceMax([13])).toBe(16);
  });
});
