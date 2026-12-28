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

const NAV = [
  { id: "panel", label: "Panel", icon: "📊", hint: "Indicadores y evolución de ingresos" },
  { id: "vehiculos", label: "Vehículos", icon: "🚗", hint: "Ingresos, cobros y salidas del turno" },
  { id: "egresos", label: "Egresos", icon: "🧾", hint: "Gastos del establecimiento" },
  { id: "tarifas", label: "Tarifas", icon: "💲", hint: "Esquemas y tramos de precio" },
  { id: "listanegra", label: "Lista negra", icon: "⛔", hint: "Placas restringidas" },
  { id: "reportes", label: "Reportes", icon: "📈", hint: "Balance y exportación" },
  { id: "config", label: "Configuración", icon: "⚙️", hint: "Negocio, catálogos, horarios y seguridad" },
] as const;

type ViewId = (typeof NAV)[number]["id"];

type Props = { version: string; vendor: string };

function emit(name: string) {
  window.dispatchEvent(new CustomEvent(`ezparking:${name}`));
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

        <nav className="shell-nav" aria-label="Módulos">
          {NAV.slice(0, 6).map((n) => (
            <button key={n.id} className={`shell-link ${n.id === view ? "is-active" : ""}`}
                    onClick={() => go(n.id)} title={n.label}
                    aria-current={n.id === view ? "page" : undefined}>
              <span aria-hidden>{n.icon}</span>
              <span className="shell-link-label">{n.label}</span>
            </button>
          ))}
          <NotificationBell onGoToVehicles={() => go("vehiculos")} onCountChange={onCounts} />

          <button className={`shell-link ${view === "config" ? "is-active" : ""}`}
                  onClick={() => go("config")} title="Configuración"
                  aria-current={view === "config" ? "page" : undefined}>
            <span aria-hidden>⚙️</span>
            <span className="shell-link-label">Configuración</span>
          </button>

          <button className="shell-link" onClick={openHelp} title="Atajos de teclado">
            <span aria-hidden>⌨️</span>
            <span className="shell-link-label">Atajos</span>
          </button>

          <HelpGuideButton />
        </nav>

        <button className="shell-hint" onClick={openPalette} aria-label="Abrir la paleta de comandos">
          <kbd>{prettyShortcut("ctrl")}</kbd>
          <kbd>K</kbd>
          <span>Buscar o ejecutar</span>
        </button>

        <p className="shell-foot">v{version} · by {vendor}</p>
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