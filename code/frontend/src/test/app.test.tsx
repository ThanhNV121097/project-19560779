import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import App from "../App";
import { signIn, signOut } from "../lib/session";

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
    ["/team", /Priya Nair/],
    ["/settings", /When an order is late/],
  ])("draws %s for the manager", async (path, text) => {
    manager();
    open(path);
    await shows(text);
  }, 15000);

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
    fireEvent.click(document.getElementById("assign-ord-1211")!);
    fireEvent.click(document.querySelector("#assign-ord-1211-list li")!);
    expect((await screen.findByTestId("assigned-note")).textContent).toContain("#1211");
    expect(document.getElementById("assign-ord-1211")).toBeNull();
  });

  it("keeps a driver off the manager's board", async () => {
    driver();
    open("/today");
    await shows(/This page is for the manager/);
  });
});
