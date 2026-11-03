import { useCallback, useState } from "react";
import { NavLink, Outlet } from "react-router";
import { api, type PortalConfig } from "../api";
import { usePolling } from "../hooks";

export default function Layout() {
  const [cfg, setCfg] = useState<PortalConfig | null>(null);
  const load = useCallback(() => {
    api.config().then(setCfg).catch(() => {});
  }, []);
  usePolling(load, 3000, cfg === null);
  return (
    <>
      <nav className="navbar">
        <div className="navbar-inner">
          <NavLink to="/" className="brand">
            {cfg?.title ?? "ISUCON"} Practice
          </NavLink>
          <NavLink to="/" end className="navlink">
            <span className="icon">▦</span> ダッシュボード
          </NavLink>
          <NavLink to="/benchmark_jobs" className="navlink">
            <span className="icon">🔥</span> ベンチマーク
          </NavLink>
          <div className="spacer" />
          {cfg && (
            <div className="team">
              <div className="team-name">{cfg.contest}</div>
              <div className="team-sub">bench: {cfg.bench_ip}</div>
            </div>
          )}
        </div>
      </nav>
      <main className="container">
        <Outlet context={cfg} />
      </main>
    </>
  );
}
