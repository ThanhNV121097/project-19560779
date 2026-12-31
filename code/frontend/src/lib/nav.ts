import { useContent } from "../editable";

/** The manager's areas, the same list in the board's menu and the record screens'. */
export const AREAS = [
  { to: "/today", key: "today", icon: "dashboard" },
  { to: "/orders", key: "orders", icon: "orders" },
  { to: "/report", key: "report", icon: "reports" },
  { to: "/team", key: "team", icon: "people" },
  { to: "/settings", key: "settings", icon: "cog" },
] as const;

// Its type is inferred: naming the layout's would pull the management area into every visitor's script.
export function useAdminNav() {
  const labels = useContent<Record<string, string>>("board.nav");
  const heading = useContent("board.menu");
  return [{ heading, items: AREAS.map((a) => ({ to: a.to, label: labels[a.key], icon: a.icon })) }];
}
