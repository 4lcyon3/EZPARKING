import { useCallback, useEffect, useState } from "react";
import { settingsApi, settingsErrorText, toAppError, type CatalogKind, type Overview } from "./api";
import { CatalogPanel } from "./CatalogPanel";
import { BackupsPanel } from "../maintenance/BackupsPanel";
import { DiagnosticsPanel } from "../diagnostics/DiagnosticsPanel";
import {
  BusinessPanel, OperationPanel, SecurityPanel, HoursPanel, NotificationsPanel,
} from "./SettingsPanels";
import "../vehicles/vehicles.css";
import "../tariffs/tariffs.css";
import "./settings.css";

const TABS = [
  { id: "negocio", label: "Negocio", icon: "🏢" },
  { id: "tipos", label: "Tipos de vehículo", icon: "🚗" },
  { id: "metodos", label: "Métodos de pago", icon: "💳" },
  { id: "penalidades", label: "Penalidades", icon: "🧾" },
  { id: "categorias", label: "Categorías de egreso", icon: "🗂" },
  { id: "operacion", label: "Operación", icon: "⚙️" },
  { id: "seguridad", label: "Seguridad", icon: "🔒" },
  { id: "horarios", label: "Horarios", icon: "🕒" },
  { id: "notificaciones", label: "Notificaciones", icon: "🔔" },
  { id: "diagnostico", label: "Ayuda y soporte", icon: "📝" },
  { id: "respaldos", label: "Respaldos/Backups", icon: "💾" },
] as const;

type TabId = (typeof TABS)[number]["id"];

const CATALOGS: Record<string, { kind: CatalogKind; title: string; hint: string; fields: Array<"icon" | "plate" | "description" | "money"> }> = {
  tipos: {
    kind: "types", title: "Tipos de vehículo",
    hint: "Define qué entra al establecimiento y si necesita placa para registrarse.",
    fields: ["icon", "plate"],
  },
  metodos: {
    kind: "methods", title: "Métodos de pago",
    hint: "Las formas de pago que el trabajador puede elegir al cobrar.",
    fields: ["icon"],
  },
  penalidades: {
    kind: "penalties", title: "Penalidades",
    hint: "Cargos adicionales aplicables al cobrar. El importe aplica a usos futuros; lo ya cobrado queda congelado.",
    fields: ["money", "description"],
  },
  categorias: {
    kind: "categories", title: "Categorías de egreso",
    hint: "Clasifica los gastos para entender en qué se va el dinero.",
    fields: [],
  },
};

export function SettingsView() {
  const [tab, setTab] = useState<TabId>("negocio");
  const [overview, setOverview] = useState<Overview | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = useCallback(async () => {
    try {
      setOverview(await settingsApi.overview());
      setError("");
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    }
  }, []);

  useEffect(() => { load(); }, [load]);
  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(""), 3600);
    return () => clearTimeout(id);
  }, [notice]);

  const catalog = CATALOGS[tab];

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Configuración</h1>
          {overview && (
            <span className="veh-count">
              {overview.business.name || "Sin nombre"} · {overview.currency}
            </span>
          )}
        </div>
      </div>

      {error && (
        <div className="alert alert-error">
          <p>{error}</p>
          <button className="btn-ghost" onClick={load}>Reintentar</button>
        </div>
      )}

      {!overview ? (
        <div className="skeleton-card" aria-busy="true">
          <span className="skeleton-line w40" />
          <span className="skeleton-line w70" />
          <span className="skeleton-line w55" />
          <p className="muted">Cargando configuración…</p>
        </div>
      ) : (
        <div className="cfg-layout">
          <nav className="cfg-nav" aria-label="Apartados de configuración">
            {TABS.map((t) => (
              <button key={t.id} className={`cfg-nav-item ${t.id === tab ? "is-on" : ""}`}
                      onClick={() => setTab(t.id)} aria-current={t.id === tab ? "page" : undefined}>
                <span className="cfg-nav-icon" aria-hidden>{t.icon}</span>
                <span className="cfg-nav-label">{t.label}</span>
              </button>
            ))}
          </nav>

          <div className="cfg-content">
            {tab === "negocio" && <BusinessPanel overview={overview} onNotice={setNotice} onReload={load} />}
            {tab === "operacion" && <OperationPanel overview={overview} onNotice={setNotice} onReload={load} />}
            {tab === "seguridad" && <SecurityPanel overview={overview} onNotice={setNotice} onReload={load} />}
            {tab === "horarios" && <HoursPanel overview={overview} onNotice={setNotice} />}
            {tab === "notificaciones" && <NotificationsPanel onNotice={setNotice} />}
            {catalog && (
              <CatalogPanel
                key={catalog.kind}
                kind={catalog.kind} title={catalog.title} hint={catalog.hint} fields={catalog.fields}
                icons={catalog.kind === "methods" ? overview.methodIcons : overview.vehicleIcons}
                currency={overview.currency} digits={overview.minorDigits}
                onNotice={setNotice} />
            )}
            {tab === "diagnostico" && <DiagnosticsPanel />}
            {tab === "respaldos" && <BackupsPanel />}
          </div>
        </div>
      )}

      {notice && (
        <div className="toast" role="status">
          <span className="toast-mark" aria-hidden>✓</span>
          <span className="toast-text">{notice}</span>
          <button className="toast-close" onClick={() => setNotice("")} aria-label="Cerrar">×</button>
        </div>
      )}
    </section>
  );
}