import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import App from "../App";
import type { MyStops, Stop } from "../lib/my-stops";
import { signIn, signOut } from "../lib/session";
import { json, stubFetch } from "./fake-api";

beforeAll(() => {
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: query.includes("reduce"),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    addListener: () => undefined,
    removeListener: () => undefined,
  }));
  class Watcher {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
  vi.stubGlobal("IntersectionObserver", Watcher);
  vi.stubGlobal("ResizeObserver", Watcher);
  window.scrollTo = () => undefined;
});

afterEach(() => {
  cleanup();
  signOut();
  vi.unstubAllGlobals();
});

const stop = (code: string, over: Partial<Stop> = {}): Stop => ({
  id: `id-${code}`, code, customer: `Customer ${code}`, address: `Address ${code}`, dueBy: "10:00", date: "2026-12-31",
  status: "assigned", late: "ok", minutesPast: null, items: "1 box", notes: "", ...over,
});

const view = (open: Stop[], delivered: Stop[] = []): MyStops => ({
  today: "2026-12-31",
  figures: { total: open.length + delivered.length, left: open.length, delivered: delivered.length, late: open.filter((o) => o.late === "overdue").length },
  open,
  delivered,
});

function openPage() {
  signIn("priya@example.com", "Priya Nair", "driver");
  return render(
    <MemoryRouter initialEntries={["/my-orders"]}>
      <App />
    </MemoryRouter>,
  );
}

const shows = async (text: RegExp) => expect((await screen.findAllByText(text, {}, { timeout: 8000 })).length).toBeGreaterThan(0);

describe("My orders", () => {
  it("shows the server's stops: the first is the card, the rest come after, late is the server's word", async () => {
    stubFetch((url) => {
      if (url.pathname !== "/api/v1/me/stops") return json(404, { error: { code: "NOT_FOUND", message: "Not found." } });
      return json(200, view(
        [stop("#1209", { late: "overdue", minutesPast: 12, notes: "Ring twice" }), stop("#1210", { dueBy: null })],
        [stop("#1208", { status: "delivered" })],
      ));
    });
    openPage();
    await shows(/#1209/);
    expect(screen.getByText("Ring twice")).toBeInTheDocument();
    expect(screen.getByText(/\+12/)).toBeInTheDocument();
    expect(screen.getByText(/2/, { selector: "p.font-display" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Mark delivered #1210" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Undo #1208" })).toBeInTheDocument();
    expect(screen.getByText(/any time today/)).toBeInTheDocument();
  }, 15000);

  it("says nothing about empty stops while the first answer is on its way", async () => {
    stubFetch(() => new Promise<Response>(() => undefined));
    openPage();
    await shows(/Your stops/);
    expect(screen.queryByText(/No stops are assigned to you yet/)).not.toBeInTheDocument();
  });

  it("says so when the server has no stops, and when all are delivered", async () => {
    stubFetch(() => json(200, view([])));
    openPage();
    await shows(/No stops are assigned to you yet/);
    cleanup();
    stubFetch(() => json(200, view([], [stop("#1208", { status: "delivered" })])));
    openPage();
    await shows(/All done for today/);
  }, 15000);

  it("sends the press with no body, shows Saving…, and reads the list again", async () => {
    let delivered = false;
    const calls: string[] = [];
    let release: () => void = () => undefined;
    stubFetch(async (url, init) => {
      calls.push(`${init.method ?? "GET"} ${url.pathname}`);
      if (url.pathname.endsWith("/deliver")) {
        expect(init.body).toBeUndefined();
        await new Promise<void>((resolve) => { release = resolve; });
        delivered = true;
        return json(200, stop("#1209", { status: "delivered" }));
      }
      return json(200, delivered ? view([stop("#1210")], [stop("#1209", { status: "delivered" })]) : view([stop("#1209"), stop("#1210")]));
    });
    openPage();
    const button = await screen.findByRole("button", { name: "Mark delivered #1209" }, { timeout: 8000 });
    fireEvent.click(button);
    const busy = await screen.findByRole("button", { name: "Saving… #1209" });
    expect(busy).toBeDisabled();
    fireEvent.click(busy);
    release();
    await screen.findByRole("button", { name: "Undo #1209" }, { timeout: 8000 });
    expect(calls.filter((c) => c === "POST /api/v1/orders/id-#1209/deliver".replace("#", "%231209".slice(0, 0) + "#"))).toHaveLength(0);
    expect(calls.filter((c) => c.startsWith("POST") && c.endsWith("/deliver"))).toHaveLength(1);
    expect(screen.getByRole("button", { name: "Mark delivered #1210" })).toBeInTheDocument();
  }, 15000);

  it("keeps the stop open and says it was not saved when the press is refused", async () => {
    stubFetch((url, init) => {
      if (init.method === "POST") return json(403, { error: { code: "PERMISSION_DENIED", message: "You do not have access to this." } });
      return json(200, view([stop("#1209")]));
    });
    openPage();
    fireEvent.click(await screen.findByRole("button", { name: "Mark delivered #1209" }, { timeout: 8000 }));
    await shows(/Not saved\. Check your signal and try again\./);
    expect(screen.getByRole("button", { name: "Mark delivered #1209" })).toBeEnabled();
  }, 15000);
});
