import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import App from "../App";
import { signIn, signOut } from "../lib/session";
import { serveSampleBoard } from "./fake-api";

// jsdom has none of these, and the motion kit and the management kit ask for them.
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

// The records come from the API; each test gets a fresh sample team and board to ask.
beforeEach(() => {
  serveSampleBoard();
});

afterEach(() => {
  cleanup();
  signOut();
});

const open = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );

const manager = () => signIn("mira@example.com", "Mira Okafor", "manager");
const driver = () => signIn("priya@example.com", "Priya Nair", "driver");
// The queue's heading is drawn before its orders arrive, so a click waits for the control itself.
const control = (id: string) => vi.waitFor(() => {
  const el = document.getElementById(id);
  if (!el) throw new Error(`#${id} is not drawn yet`);
  return el;
}, { timeout: 8000 });
const shows = async (text: RegExp) => expect((await screen.findAllByText(text, {}, { timeout: 8000 })).length).toBeGreaterThan(0);

describe("App", () => {
  it("draws the home page with its headline", async () => {
    open("/");
    expect(await screen.findByRole("heading", { level: 1 })).toBeInTheDocument();
  });

  it.each([
    ["/today", /Waiting for a driver/],
    ["/report", /By driver/],
    ["/orders", /Export all/],
    ["/orders/ord-1209", /Where it stands/],
    ["/settings", /When an order is late/],
  ])("draws %s for the manager", async (path, text) => {
    manager();
    open(path);
    await shows(text);
  }, 15000);

  it("draws /team from the accounts the server answers", async () => {
    const asked: string[] = [];
    const real = globalThis.fetch;
    globalThis.fetch = ((url: string) => {
      asked.push(String(url));
      if (!String(url).includes("/v1/accounts")) return Promise.resolve(new Response("{}", { status: 401 }));
      const items = [{ id: "a1", name: "Server Sam", email: "sam@example.com", role: "manager" }];
      return Promise.resolve(new Response(JSON.stringify({ items, total: 1, page: 1, limit: 20 }), { status: 200 }));
    }) as typeof fetch;
    try {
      manager();
      open("/team");
      await shows(/Server Sam/);
      expect(asked.some((u) => u.includes("/v1/accounts?"))).toBe(true);
      expect(screen.queryByText(/Priya Nair/)).not.toBeInTheDocument();
    } finally {
      globalThis.fetch = real;
    }
  });

  it("draws the driver's own stops and no one else's", async () => {
    driver();
    open("/my-orders");
    await shows(/#1209/);
    expect(screen.queryByText(/#1210/)).not.toBeInTheDocument();
  });

  it("gives a waiting order to a driver from the board", async () => {
    manager();
    open("/today");
    await shows(/Waiting for a driver/);
    fireEvent.click(await control("assign-ord-1211"));
    fireEvent.click(await control("assign-ord-1211-list-priya-nair"));
    expect((await screen.findByTestId("assigned-note")).textContent).toContain("#1211");
    // The order leaves the queue once the save lands and the list is read again.
    await vi.waitFor(() => expect(document.getElementById("assign-ord-1211")).toBeNull(), { timeout: 8000 });
  }, 20000);

  it("keeps the assign list open while the list scrolls", async () => {
    manager();
    open("/today");
    await shows(/Waiting for a driver/);
    fireEvent.click(await control("assign-ord-1214"));
    fireEvent.scroll(await control("assign-ord-1214-list"));
    expect(document.getElementById("assign-ord-1214-list")).not.toBeNull();
  });

  it("keeps the assign list open while the page scrolls under it", async () => {
    manager();
    open("/today");
    await shows(/Waiting for a driver/);
    const button = await control("assign-ord-1214");
    fireEvent.click(button);
    // Scrolling an option into view moves the button before the option is pressed.
    vi.spyOn(button.parentElement!, "getBoundingClientRect").mockReturnValue({ top: -40, left: 0, bottom: 0 } as DOMRect);
    fireEvent.scroll(window);
    expect(document.getElementById("assign-ord-1214-list")).not.toBeNull();
  });

  it("lists each driver's stops on the board", async () => {
    manager();
    open("/today");
    const card = await screen.findByTestId("driver-priya-nair");
    expect(card.querySelectorAll("li").length).toBeGreaterThan(1);
    expect(card.querySelector("a")?.getAttribute("href")).toMatch(/date=\d{4}-\d{2}-\d{2}/);
  });

  it("shows a visitor an example board, never the team's orders", async () => {
    open("/");
    await shows(/#2041/);
    expect(screen.queryByText(/#1211/)).not.toBeInTheDocument();
    expect(screen.queryByText(/people on the team/)).not.toBeInTheDocument();
  });

  it("edits an order's date and time with native inputs and no raw flag", async () => {
    manager();
    open("/orders/ord-1209");
    await shows(/Where it stands/);
    expect(document.querySelector('input[type="date"]')).not.toBeNull();
    expect(document.querySelector('input[type="time"]')).not.toBeNull();
    expect(screen.queryByText("overdue")).not.toBeInTheDocument();
  }, 15000);

  it.each([
    [820, false],
    [390, true],
  ])("at %ipx wide hides the report's extra columns only on a phone", async (width, hidden) => {
    const was = window.innerWidth;
    window.innerWidth = width;
    manager();
    open("/report");
    const head = await screen.findByRole("columnheader", { name: /On time/ }, { timeout: 8000 });
    expect(head.classList.contains("hidden")).toBe(hidden);
    window.innerWidth = was;
  }, 15000);

  it("keeps a driver off the manager's board", async () => {
    driver();
    open("/today");
    await shows(/This page is for the manager/);
  });
});
