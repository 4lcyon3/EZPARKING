import { useState } from "react";
import { VehiclesView } from "../features/vehicles/VehiclesView";
import { BlacklistView } from "../features/blacklist/BlacklistView";
import { DashboardView } from "../features/dashboard/DashboardView";
import { ExpensesView } from "../features/expenses/ExpensesView";

const NAV = [
  { id: "panel", label: "Panel", icon: "📊", note: "" },
  { id: "vehiculos", label: "Vehículos", icon: "🚗", note: "" },
  { id: "egresos", label: "Egresos", icon: "🧾", note: "" },
  { id: "tarifas", label: "Tarifas", icon: "💲", note: "El editor de tarifas por tramos llega en la Fase 7." },
  { id: "listanegra", label: "Lista negra", icon: "⛔", note: "" },
  { id: "reportes", label: "Reportes", icon: "📈", note: "Los reportes y la exportación llegan en la Fase 6C." },
  { id: "config", label: "Configuración", icon: "⚙️", note: "La configuración general llega en la Fase 7." },
] as const;

type ViewId = (typeof NAV)[number]["id"];

type Props = { version: string; vendor: string };

export function AppShell({ version, vendor }: Props) {
  // Se abre en Vehículos: el operador entra a registrar, no a mirar estadísticas.
  const [view, setView] = useState<ViewId>("vehiculos");
  const current = NAV.find((n) => n.id === view) ?? NAV[0];

  return (
    <div style={{ display: "grid", gridTemplateColumns: "232px 1fr", height: "100%" }}>
      <aside style={{
        background: "var(--surface)", borderRight: "1px solid var(--border)",
        padding: "var(--s4)", display: "flex", flexDirection: "column",
      }}>
        <div style={{ display: "flex", alignItems: "center", gap: "var(--s2)", marginBottom: "var(--s5)" }}>
          <div style={{
            width: 32, height: 32, borderRadius: "var(--r-sm)", background: "var(--brand)",
            color: "#fff", display: "grid", placeItems: "center", fontWeight: 700,
          }}>e</div>
          <strong>ezparking</strong>
        </div>

        <nav style={{ display: "grid", gap: "var(--s1)" }}>
          {NAV.map((n) => {
            const active = n.id === view;
            return (
              <button key={n.id} onClick={() => setView(n.id)}
                      aria-current={active ? "page" : undefined}
                      style={{
                        display: "flex", gap: "var(--s3)", alignItems: "center",
                        padding: "10px var(--s3)", border: 0, borderRadius: "var(--r-sm)",
                        background: active ? "var(--neutral-bg)" : "transparent",
                        color: active ? "var(--brand-dark)" : "var(--text)",
                        fontWeight: active ? 600 : 400, textAlign: "left", cursor: "pointer",
                      }}>
                <span aria-hidden>{n.icon}</span>{n.label}
              </button>
            );
          })}
        </nav>

        <p style={{ marginTop: "auto", marginBottom: 0, color: "var(--text-muted)", fontSize: 12 }}>
          v{version} · by {vendor}
        </p>
      </aside>

      <main style={{ padding: "var(--s5)", overflow: "auto" }}>
        {view === "panel" ? (
          <DashboardView />
        ) : view === "vehiculos" ? (
          <VehiclesView />
        ) : view === "egresos" ? (
          <ExpensesView />
        ) : view === "listanegra" ? (
          <BlacklistView />
        ) : (
          <>
            <h1 style={{ margin: "0 0 var(--s4)", fontSize: 20 }}>{current.label}</h1>
            <div style={{
              background: "var(--surface)", border: "1px solid var(--border)",
              borderRadius: "var(--r-md)", padding: "var(--s5)", boxShadow: "var(--shadow)",
              color: "var(--text-muted)",
            }}>
              {current.note}
            </div>
          </>
        )}
      </main>
    </div>
  );
}