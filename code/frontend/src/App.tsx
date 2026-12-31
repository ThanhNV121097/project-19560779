import { Route, Routes } from "react-router-dom";
import Home from "./pages/Home";
import NotFound from "./pages/NotFound";
import SignIn from "./pages/SignIn";
import SignUp from "./pages/SignUp";
import OrderKeeper from "./components/OrderKeeper";
import PublicShell from "./components/PublicShell";
import { Motion } from "./motion";

export default function App() {
  return (
    <div className="min-h-screen bg-ground font-body text-[length:var(--size-body)] text-ink">
      {/* The motion the owner chose, on every page: keep this one line. */}
      <Motion />
      <OrderKeeper />
      <Routes>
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
