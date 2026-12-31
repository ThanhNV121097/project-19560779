/**
 * The Today screen's one way to the server (GET /v1/board/today, and PUT /v1/orders/{id}
 * to give an order a driver). The server decides what is late; nothing here does.
 */
import { useCallback, useEffect, useState } from "react";
import { ApiError, request } from "./site-data-from-the-database";

export interface BoardOrder {
  id: string;
  code: string;
  customer: string;
  address: string;
  driverId: string | null;
  driverName: string | null;
  dueBy: string | null;
  date: string;
  status: "waiting" | "assigned" | "delivered";
  /** Server-decided. A delivered order reads `overdue` only if it was delivered late. */
  late: "overdue" | "ok";
  /** Set only for an open late order dated today. */
  minutesPast: number | null;
}

export interface BoardDriver {
  id: string;
  name: string;
  open: number;
  delivered: number;
  orderIds: string[];
}

export interface ChartDay {
  date: string;
  delivered: number;
  late: number;
}

export interface TodayView {
  today: string;
  weekStart: string;
  orders: BoardOrder[];
  figures: { total: number; delivered: number; open: number; assigned: number; noDriver: number; lateNow: number };
  drivers: BoardDriver[];
  lineChart: ChartDay[];
  weekChart: ChartDay[];
  onTimeRate: number | null;
}

export const REFRESH_MS = 60_000;

function fetchToday(): Promise<TodayView> {
  return request<TodayView>("GET", "board/today");
}

/** The view, read again every minute and when the window is focused. A failed read leaves the last data in place. */
export function useToday(initial?: TodayView) {
  const [view, setView] = useState<TodayView | undefined>(initial);

  const refresh = useCallback(async () => {
    try {
      setView(await fetchToday());
    } catch {
      // The last data stays on screen.
    }
  }, []);

  useEffect(() => {
    void refresh();
    const timer = window.setInterval(() => void refresh(), REFRESH_MS);
    const onFocus = () => void refresh();
    window.addEventListener("focus", onFocus);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener("focus", onFocus);
    };
  }, [refresh]);

  /**
   * Gives a waiting order to a driver by the Orders page's own rule and reads the view again,
   * whatever happened, so a stale queue corrects itself. Null when the server took it; else the
   * server's refusal, or "" when it could not be reached.
   */
  const give = useCallback(async (orderId: string, driverId: string): Promise<string | null> => {
    let refusal: string | null = null;
    try {
      await request("PUT", `orders/${encodeURIComponent(orderId)}`, { body: { driverId } });
    } catch (e) {
      refusal = e instanceof ApiError && e.status > 0 ? e.message : "";
    }
    await refresh();
    return refusal;
  }, [refresh]);

  return { view, refresh, give };
}
