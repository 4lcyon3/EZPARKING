import { useCallback, useEffect, useMemo, useState } from "react";
import { VehiclesView } from "../features/vehicles/VehiclesView";
import { BlacklistView } from "../features/blacklist/BlacklistView";
import { DashboardView } from "../features/dashboard/DashboardView";
import { ExpensesView } from "../features/expenses/ExpensesView";
import { ReportsView } from "../features/reports/ReportsView";
import { TariffsView } from "../features/tariffs/TariffsView";
import { SettingsView } from "../features/settings/SettingsView";
import { SettingsGate } from "../features/settings/SettingsGate";
import { NotificationBell } from "../features/notifications/NotificationBell";
import { HelpGuideButton } from "../features/help/HelpGuide";
import { CommandPalette } from "./CommandPalette";
import { ErrorBoundary } from "./ErrorBoundary";
import { ShortcutsHelp } from "./ShortcutsHelp";
import { FocusGuard } from "./FocusGuard";
import { OnboardingGate } from "../features/onboarding/OnboardingGate";
import type { Command } from "./commands";
import { comboOf, isEditable, prettyShortcut } from "../lib/keyboard";
import { announce } from "../lib/announce";
import { signalReady } from "../lib/ready";
import "./app-shell.css";
import "./ui-system.css";

// El icono real de la aplicación vive en frontend/public: se sirve tal cual,
// sin pasar por el sistema de módulos. Si el archivo no estuviera, la marca
// cae a la letra "e" en lugar de mostrar una imagen rota.
const BRAND_ICON = "/brand.ico";

function BrandMark() {
  const [failed, setFailed] = useState(false);
  return (
    <span className="shell-logo" aria-hidden>
      {failed ? "e" : (
        <img src={BRAND_ICON} alt="" draggable={false} onError={() => setFailed(true)} />
      )}
    </span>
  );
}

// El orden de NAV fija los atajos Ctrl+1..7. Los grupos solo cambian cómo se
// presenta el menú, nunca la numeración.
const NAV = [
  { id: "panel", label: "Panel", icon: "📊", group: "Operación", accent: "#38BDF8", hint: "Indicadores y evolución de ingresos" },
  { id: "vehiculos", label: "Vehículos", icon: "🚗", group: "Operación", accent: "#60A5FA", hint: "Ingresos, cobros y salidas del turno" },
  { id: "egresos", label: "Egresos", icon: "🧾", group: "Operación", accent: "#FBBF24", hint: "Gastos del establecimiento" },
  { id: "tarifas", label: "Tarifas", icon: "💲", group: "Gestión", accent: "#A78BFA", hint: "Esquemas y tramos de precio" },
  { id: "listanegra", label: "Lista negra", icon: "⛔", group: "Gestión", accent: "#F87171", hint: "Placas restringidas" },
  { id: "reportes", label: "Reportes", icon: "📈", group: "Gestión", accent: "#34D399", hint: "Balance y exportación" },
  { id: "config", label: "Configuración", icon: "⚙️", group: "Sistema", accent: "#94A3B8", hint: "Negocio, catálogos, horarios y seguridad" },
] as const;

type ViewId = (typeof NAV)[number]["id"];

type Props = { version: string; vendor: string };

function emit(name: string) {
  window.dispatchEvent(new CustomEvent(`ezparking:${name}`));
}

function tint(hex: string, alpha: number): string {
  const n = parseInt(hex.slice(1), 16);
  return `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, ${alpha})`;
}

function accentVars(accent: string) {
  return {
    ["--sb-accent" as string]: accent,
    ["--sb-tint" as string]: tint(accent, 0.14),
  };
}

export function AppShell({ version, vendor }: Props) {
  // Se abre en Vehículos: el operador entra a registrar, no a mirar estadísticas.
  const [view, setView] = useState<ViewId>("vehiculos");
  const [menuOpen, setMenuOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [helpOpen, setHelpOpen] = useState(false);
  const [notifTotal, setNotifTotal] = useState(0);
  const [notifCritical, setNotifCritical] = useState(0);

  const current = NAV.find((n) => n.id === view) ?? NAV[0];

  // El nombre comercial es Genesys. Se normaliza aquí para que ninguna
  // capitalización heredada (GeneSYS) llegue a la interfaz, venga de donde venga.
  const vendorName = vendor.replace(/genesys/gi, "Genesys");

  const onCounts = useCallback((total: number, critical: number) => {
    setNotifTotal(total);
    setNotifCritical(critical);
  }, []);

  const go = useCallback((id: ViewId) => {
    setView(id);
    setMenuOpen(false);
    const label = NAV.find((n) => n.id === id)?.label ?? id;
    announce(`Sección ${label}`);
    window.requestAnimationFrame(() => {
      document.getElementById("contenido")?.focus({ preventScroll: true });
    });
  }, []);

  const openPalette = useCallback(() => { setHelpOpen(false); setPaletteOpen(true); }, []);
  const openHelp = useCallback(() => { setPaletteOpen(false); setHelpOpen(true); }, []);

  const newEntry = useCallback(() => { go("vehiculos"); window.setTimeout(() => emit("new-entry"), 90); }, [go]);
  const newExpense = useCallback(() => { go("egresos"); window.setTimeout(() => emit("new-expense"), 90); }, [go]);
  const newPlate = useCallback(() => { go("listanegra"); window.setTimeout(() => emit("new-blacklist"), 90); }, [go]);
  const findPlate = useCallback(() => { go("vehiculos"); window.setTimeout(() => emit("focus-search"), 90); }, [go]);
  const openTray = useCallback(() => emit("open-notifications"), []);

  const commands = useMemo<Command[]>(() => {
    const actions: Command[] = [
      {
        id: "do:entry", title: "Nuevo ingreso", hint: "Registrar la entrada de un vehículo",
        group: "Crear", keywords: "nuevo ingreso registrar vehiculo entrada alta coche moto",
        shortcut: "ctrl+n", run: newEntry,
      },
      {
        id: "do:expense", title: "Nuevo egreso", hint: "Registrar un gasto del establecimiento",
        group: "Crear", keywords: "nuevo egreso gasto pago servicio luz agua sueldo",
        shortcut: "ctrl+e", run: newExpense,
      },
      {
        id: "do:plate", title: "Agregar placa a lista negra", hint: "Restringir una placa con su motivo",
        group: "Crear", keywords: "lista negra placa restringir bloquear veto sancion",
        shortcut: "ctrl+l", run: newPlate,
      },
      {
        id: "do:search", title: "Buscar por placa", hint: "Enfocar el buscador de Vehículos",
        group: "Revisar", keywords: "buscar placa filtro encontrar vehiculo",
        shortcut: "ctrl+b", run: findPlate,
      },
      {
        id: "do:notify", title: "Ver notificaciones", hint: "Abrir la bandeja de avisos",
        group: "Revisar", keywords: "notificaciones avisos alertas bandeja pendientes",
        shortcut: "ctrl+shift+n", run: openTray,
      },
      {
        id: "do:help", title: "Atajos de teclado", hint: "Ver todos los atajos disponibles",
        group: "Ayuda", keywords: "atajos teclado ayuda shortcuts teclas",
        shortcut: "f1", run: openHelp,
      },
    ];

    const nav: Command[] = NAV.map((n, i) => ({
      id: `go:${n.id}`,
      title: n.label,
      hint: n.hint,
      group: "Ir a",
      keywords: `${n.label} ${n.hint} modulo seccion ir`,
      shortcut: `ctrl+${i + 1}`,
      run: () => go(n.id),
    }));

    return [...actions, ...nav];
  }, [go, openHelp, newEntry, newExpense, newPlate, findPlate, openTray]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const combo = comboOf(e);
      const editing = isEditable(e.target);
      const overlayOpen = paletteOpen || helpOpen;

      if (combo === "esc") {
        if (paletteOpen) { e.preventDefault(); setPaletteOpen(false); return; }
        if (helpOpen) { e.preventDefault(); setHelpOpen(false); return; }
        if (menuOpen) { e.preventDefault(); setMenuOpen(false); return; }
        return;
      }

      if (combo === "ctrl+k") { e.preventDefault(); overlayOpen ? setPaletteOpen(false) : openPalette(); return; }
      if (combo === "f1" || combo === "shift+?") { e.preventDefault(); openHelp(); return; }

      // Sin modificador y escribiendo en un campo: no secuestramos el teclado.
      if (editing || overlayOpen) return;
      if (e.ctrlKey || e.metaKey || e.altKey) {
        const digit = /^ctrl\+([1-7])$/.exec(combo);
        if (digit) { e.preventDefault(); go(NAV[Number(digit[1]) - 1].id); return; }
        if (combo === "ctrl+n") { e.preventDefault(); newEntry(); return; }
        if (combo === "ctrl+e") { e.preventDefault(); newExpense(); return; }
        if (combo === "ctrl+l") { e.preventDefault(); newPlate(); return; }
        if (combo === "ctrl+b") { e.preventDefault(); findPlate(); return; }
        if (combo === "ctrl+shift+n") { e.preventDefault(); openTray(); return; }
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [go, openHelp, openPalette, newEntry, newExpense, newPlate, findPlate, openTray, paletteOpen, helpOpen, menuOpen]);

  // La ventana se revela en cuanto este árbol está montado y pintado.
  useEffect(() => { signalReady(); }, []);

  const operation = NAV.filter((n) => n.group === "Operación");
  const management = NAV.filter((n) => n.group === "Gestión");
  const system = NAV.filter((n) => n.group === "Sistema");

  function renderItem(n: typeof NAV[number]) {
    const index = NAV.findIndex((x) => x.id === n.id);
    const active = n.id === view;
    return (
      <button
        key={n.id}
        className={`shell-link ${active ? "is-active" : ""}`}
        style={accentVars(n.accent)}
        onClick={() => go(n.id)}
        title={`${n.label} · ${n.hint}`}
        aria-current={active ? "page" : undefined}
      >
        <span aria-hidden>{n.icon}</span>
        <span className="shell-link-label">{n.label}</span>
        <span className="sb-key" aria-hidden>{prettyShortcut("ctrl")} {index + 1}</span>
      </button>
    );
  }

  return (
    <div className={`shell ${menuOpen ? "is-open" : ""}`}>
      <a className="skip-link" href="#contenido">Saltar al contenido</a>

      <header className="shell-topbar">
        <button className="shell-burger" onClick={() => setMenuOpen((v) => !v)}
                aria-label={notifTotal > 0 ? `Abrir menú · ${notifTotal} avisos sin leer` : "Abrir menú"}
                aria-expanded={menuOpen}>
          ☰
          {notifTotal > 0 && (
            <span className={`shell-burger-dot ${notifCritical > 0 ? "is-critical" : ""}`} aria-hidden />
          )}
        </button>
        <div className="shell-brand">
          <BrandMark />
          <strong>{current.label}</strong>
        </div>
      </header>

      <div className="shell-backdrop" onClick={() => setMenuOpen(false)} aria-hidden />

      <aside className="shell-side">
        <div className="shell-brand">
          <BrandMark />
          <div className="shell-brand-text">
            <strong>EZPARKING</strong>
            <span>Estacionamientos</span>
          </div>
        </div>

        <button className="sb-command" onClick={openPalette} aria-label="Abrir la paleta de comandos">
          <svg viewBox="0 0 20 20" aria-hidden focusable="false">
            <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.9" />
            <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" />
          </svg>
          <span className="sb-command-text">Buscar o ejecutar</span>
          <kbd>{prettyShortcut("ctrl")}</kbd>
          <kbd>K</kbd>
        </button>

        <nav className="shell-nav" aria-label="Módulos">
          <div className="sb-group">
            <h2 className="sb-group-title">Operación</h2>
            {operation.map(renderItem)}
            <NotificationBell onGoToVehicles={() => go("vehiculos")} onCountChange={onCounts} />
          </div>

          <div className="sb-group">
            <h2 className="sb-group-title">Gestión</h2>
            {management.map(renderItem)}
          </div>

          <div className="sb-group">
            <h2 className="sb-group-title">Sistema</h2>
            {system.map(renderItem)}
            <button className="shell-link" style={accentVars("#7DD3FC")}
                    onClick={openHelp} title="Atajos de teclado · F1">
              <span aria-hidden>⌨️</span>
              <span className="shell-link-label">Atajos</span>
              <span className="sb-key" aria-hidden>F1</span>
            </button>
            <HelpGuideButton />
          </div>
        </nav>

        <div className="sb-foot">
          <p className="sb-local">
            <svg viewBox="0 0 20 20" aria-hidden focusable="false">
              <path d="M5 9V6.5a5 5 0 0 1 10 0V9" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <rect x="3.5" y="9" width="13" height="8" rx="2" fill="currentColor" fillOpacity=".18"
                    stroke="currentColor" strokeWidth="1.6" />
            </svg>
            Los datos quedan en este equipo
          </p>
          <p className="shell-foot">v{version} · {vendorName}</p>
        </div>
      </aside>

      <main className="shell-main" id="contenido" tabIndex={-1}>
        <ErrorBoundary key={view}>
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
          ) : (
            <SettingsGate onExit={() => go("vehiculos")}>
              <SettingsView />
            </SettingsGate>
          )}
        </ErrorBoundary>
      </main>

      {paletteOpen && <CommandPalette commands={commands} onClose={() => setPaletteOpen(false)} />}
      {helpOpen && <ShortcutsHelp onClose={() => setHelpOpen(false)} onOpenPalette={openPalette} />}

      <OnboardingGate />
      <FocusGuard />
    </div>
  );
}