import { useEffect, useState } from "react";
import { VehiclesView } from "../features/vehicles/VehiclesView";
import { BlacklistView } from "../features/blacklist/BlacklistView";
import { DashboardView } from "../features/dashboard/DashboardView";
import { ExpensesView } from "../features/expenses/ExpensesView";
import { ReportsView } from "../features/reports/ReportsView";
import { TariffsView } from "../features/tariffs/TariffsView";
import { SettingsView } from "../features/settings/SettingsView";
import { SettingsGate } from "../features/settings/SettingsGate";
import "./app-shell.css";

const NAV = [
  { id: "panel", label: "Panel", icon: "📊", note: "" },
  { id: "vehiculos", label: "Vehículos", icon: "🚗", note: "" },
  { id: "egresos", label: "Egresos", icon: "🧾", note: "" },
  { id: "tarifas", label: "Tarifas", icon: "💲", note: "" },
  { id: "listanegra", label: "Lista negra", icon: "⛔", note: "" },
  { id: "reportes", label: "Reportes", icon: "📈", note: "" },
  { id: "config", label: "Configuración", icon: "⚙️", note: "" },
] as const;

type ViewId = (typeof NAV)[number]["id"];

type Props = { version: string; vendor: string };

export function AppShell({ version, vendor }: Props) {
  // Se abre en Vehículos: el operador entra a registrar, no a mirar estadísticas.
  const [view, setView] = useState<ViewId>("vehiculos");
  const [menuOpen, setMenuOpen] = useState(false);
  const current = NAV.find((n) => n.id === view) ?? NAV[0];

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape") setMenuOpen(false); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  function go(id: ViewId) {
    setView(id);
    setMenuOpen(false);
  }

  return (
    <div className={`shell ${menuOpen ? "is-open" : ""}`}>
      <header className="shell-topbar">
        <button className="shell-burger" onClick={() => setMenuOpen((v) => !v)}
                aria-label="Abrir menú" aria-expanded={menuOpen}>☰</button>
        <div className="shell-brand">
          <div className="shell-logo">e</div>
          <strong>{current.label}</strong>
        </div>
      </header>

      <div className="shell-backdrop" onClick={() => setMenuOpen(false)} aria-hidden />

      <aside className="shell-side">
        <div className="shell-brand">
          <div className="shell-logo">e</div>
          <strong>ezparking</strong>
        </div>
        <nav className="shell-nav">
          {NAV.map((n) => (
            <button key={n.id} className={`shell-link ${n.id === view ? "is-active" : ""}`}
                    onClick={() => go(n.id)} title={n.label}
                    aria-current={n.id === view ? "page" : undefined}>
              <span aria-hidden>{n.icon}</span>
              <span className="shell-link-label">{n.label}</span>
            </button>
          ))}
        </nav>
        <p className="shell-foot">v{version} · by {vendor}</p>
      </aside>

      <main className="shell-main">
        {view === "panel" ? (
          <DashboardView />
        ) : view === "vehiculos" ? (
          <VehiclesView />
        ) : view === "egresos" ? (
          <ExpensesView />
        ) : view === "tarifas" ? (
          <TariffsView />
        ) : view === "listanegra" ? (
          <BlacklistView />
        ) : view === "reportes" ? (
          <ReportsView />
        ) : view === "config" ? (
          <SettingsGate onExit={() => go("vehiculos")}>
            <SettingsView />
          </SettingsGate>
        ) : (
          <>
            <h1 style={{ margin: "0 0 var(--s4)", fontSize: 20 }}>{current.label}</h1>
            <div className="shell-placeholder">{current.note}</div>
          </>
        )}
      </main>
    </div>
  );
}