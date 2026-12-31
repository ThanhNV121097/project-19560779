import { lazy, Suspense } from "react";
import { Outlet, Route, Routes } from "react-router-dom";
import Home from "./pages/Home";
import NotFound from "./pages/NotFound";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import AccessNotice from "./components/AccessNotice";
import BoardShell from "./components/BoardShell";
import OrderKeeper from "./components/OrderKeeper";
import PublicShell from "./components/PublicShell";
import RequireRole from "./components/RequireRole";
import MyOrders from "./pages/MyOrders";
import Report from "./pages/Report";
import Today from "./pages/Today";
import { Motion } from "./motion";
import { signIn } from "./lib/session"; // TEMPORARY-PREVIEW

// The management screens carry the whole kit: a visitor who never signs in does not download it.
const Orders = lazy(() => import("./pages/Orders"));
const OrderRecord = lazy(() => import("./pages/OrderRecord"));
const Team = lazy(() => import("./pages/Team"));
const Settings = lazy(() => import("./pages/Settings"));

// TEMPORARY-PREVIEW
if (window.location.pathname === "/my-orders") signIn("priya@example.com", "Priya Nair", "driver");
else signIn("mira@example.com", "Mira Okafor", "manager");

export default function App() {
  return (
    <div className="min-h-screen bg-ground font-body text-[length:var(--size-body)] text-ink">
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <OrderKeeper />
      <Routes>
        <Route element={<RequireRole roles={["manager"]} fallback={<AccessNotice role="manager" />}><BoardShell /></RequireRole>}>
          <Route path="/today" element={<Today />} />
          <Route path="/report" element={<Report />} />
        </Route>
        <Route element={<RequireRole roles={["manager"]} fallback={<AccessNotice role="manager" />}><Suspense fallback={null}><Outlet /></Suspense></RequireRole>}>
          <Route path="/orders" element={<Orders />} />
          <Route path="/orders/:id" element={<OrderRecord />} />
          <Route path="/team" element={<Team />} />
          <Route path="/settings" element={<Settings />} />
        </Route>
        <Route path="/my-orders" element={<RequireRole roles={["driver"]} fallback={<AccessNotice role="driver" />}><MyOrders /></RequireRole>} />
        <Route element={<PublicShell />}>
          <Route path="/" element={<Home />} />
          <Route path="/sign-in" element={<SignIn />} />
          <Route path="/sign-up" element={<SignUp />} />
          {/* An address the site does not have: keep this the last route. */}
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </div>
  );
}
