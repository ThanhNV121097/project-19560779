/**
 * The driver's phone, as the server tells it: GET /v1/me/stops answers only
 * the signed-in driver's own orders, already split into open and delivered,
 * with the late flag and the counts decided on the server. POST
 * /v1/orders/{id}/deliver and /undo-delivery are the only writes a driver can
 * make on an order. The device's clock decides nothing here.
 */
import { useCallback, useEffect, useRef, useState } from "react";
import { signOut } from "./session";
import { ApiError, request } from "./site-data-from-the-database";

/** One order as the stops list carries it (the API's Order, the fields the phone reads). */
export interface Stop {
  id: string;
  code: string;
  customer: string;
  address: string;
  /** null = any time that day. */
  dueBy: string | null;
  date: string;
  status: "waiting" | "assigned" | "delivered";
  late: "overdue" | "ok";
  /** Set only for an open late stop dated today. */
  minutesPast: number | null;
  items: string;
  notes: string;
}

export interface MyStops {
  today: string;
  figures: { total: number; left: number; delivered: number; late: number };
  open: Stop[];
  delivered: Stop[];
}

const AGAIN_MS = 60_000;

/** The driver's stops, read on opening, on coming back to the page, every minute, and after every press. */
export function useMyStops() {
  const [stops, setStops] = useState<MyStops | null>(null);
  const [failed, setFailed] = useState(false);
  const latest = useRef(0);
  const alive = useRef(true);

  /** Never rejects: a failed read keeps what is on screen and is tried again on the next one. */
  const refresh = useCallback(async () => {
    const mine = (latest.current += 1);
    try {
      const next = await request<MyStops>("GET", "me/stops");
      if (alive.current && mine === latest.current) {
        setStops(next);
        setFailed(false);
      }
    } catch (err) {
      if (!alive.current || mine !== latest.current) return;
      if (err instanceof ApiError && err.status === 401) signOut();
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    alive.current = true;
    void refresh();
    const again = () => {
      if (document.visibilityState === "visible") void refresh();
    };
    const timer = window.setInterval(again, AGAIN_MS);
    window.addEventListener("focus", again);
    document.addEventListener("visibilitychange", again);
    return () => {
      alive.current = false;
      window.clearInterval(timer);
      window.removeEventListener("focus", again);
      document.removeEventListener("visibilitychange", again);
    };
  }, [refresh]);

  return { stops, loading: stops === null && !failed, refresh };
}

/** Marks the stop delivered; rejects on any refusal or lost connection. The server stamps the time. */
export async function sendDeliver(id: string): Promise<void> {
  await request<unknown>("POST", `orders/${encodeURIComponent(id)}/deliver`);
}

/** Returns a delivered stop to the open ones. */
export async function sendUndo(id: string): Promise<void> {
  await request<unknown>("POST", `orders/${encodeURIComponent(id)}/undo-delivery`);
}
