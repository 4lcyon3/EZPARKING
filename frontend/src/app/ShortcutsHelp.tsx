import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { prettyShortcut } from "../lib/keyboard";
import "./ui-system.css";

type Props = { onClose: () => void; onOpenPalette: () => void };

const GROUPS: Array<{ title: string; note: string; items: Array<{ keys: string[]; label: string }> }> = [
  {
    title: "Buscar y navegar",
    note: "La paleta encuentra cualquier módulo o acción escribiendo parte de su nombre.",
    items: [
      { keys: ["ctrl+k"], label: "Abrir la paleta de comandos" },
      { keys: ["ctrl+1"], label: "Panel" },
      { keys: ["ctrl+2"], label: "Vehículos" },
      { keys: ["ctrl+3"], label: "Egresos" },
      { keys: ["ctrl+4"], label: "Tarifas" },
      { keys: ["ctrl+5"], label: "Lista negra" },
      { keys: ["ctrl+6"], label: "Reportes" },
      { keys: ["ctrl+7"], label: "Configuración" },
    ],
  },
  {
    title: "Operación diaria",
    note: "Funcionan desde cualquier módulo; te llevan al sitio correcto antes de actuar.",
    items: [
      { keys: ["ctrl+n"], label: "Registrar un nuevo ingreso" },
      { keys: ["ctrl+b"], label: "Buscar por placa en Vehículos" },
      { keys: ["ctrl+e"], label: "Registrar un egreso" },
      { keys: ["ctrl+l"], label: "Agregar placa a lista negra" },
      { keys: ["ctrl+shift+n"], label: "Abrir la bandeja de notificaciones" },
    ],
  },
  {
    title: "Ayuda y cierre",
    note: "Escape cierra siempre la capa superior: paleta, diálogo o menú lateral.",
    items: [
      { keys: ["f1"], label: "Mostrar esta ayuda" },
      { keys: ["shift+?"], label: "Mostrar esta ayuda" },
      { keys: ["esc"], label: "Cerrar la capa abierta" },
    ],
  },
];

export function ShortcutsHelp({ onClose, onOpenPalette }: Props) {
  const panelRef = useRef<HTMLDivElement>(null);
  const restoreTo = useRef<HTMLElement | null>(null);

  useEffect(() => {
    restoreTo.current = document.activeElement as HTMLElement | null;
    panelRef.current?.focus();
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") { e.preventDefault(); onClose(); }
    }
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      restoreTo.current?.focus?.();
    };
  }, [onClose]);

  const panel = (
    <div className="help-scrim" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <div className="help" role="dialog" aria-modal="true" aria-label="Atajos de teclado"
           ref={panelRef} tabIndex={-1}>
        <header className="help-head">
          <div>
            <h2>Atajos de teclado</h2>
            <p>Pensados para operar sin soltar el teclado durante el turno.</p>
          </div>
          <button className="help-close" onClick={onClose} aria-label="Cerrar ayuda">×</button>
        </header>

        <div className="help-body">
          {GROUPS.map((g) => (
            <section key={g.title} className="help-group">
              <h3>{g.title}</h3>
              <p className="help-note">{g.note}</p>
              <ul>
                {g.items.map((it) => (
                  <li key={it.label}>
                    <span>{it.label}</span>
                    <span className="help-keys">
                      {it.keys.map((combo) => (
                        <kbd key={combo}>{prettyShortcut(combo)}</kbd>
                      ))}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          ))}

          <section className="help-group help-access">
            <h3>Accesibilidad</h3>
            <p className="help-note">
              Toda la aplicación se recorre con <kbd>Tab</kbd>. El foco siempre es visible,
              los diálogos lo retienen mientras están abiertos y lo devuelven al cerrarse.
              Un enlace al inicio permite saltar directo al contenido, y los cambios de
              módulo se anuncian a los lectores de pantalla.
            </p>
          </section>
        </div>

        <footer className="help-foot">
          <span>Los atajos con letras no se disparan mientras escribes en un campo.</span>
          <button className="help-cta" onClick={() => { onClose(); onOpenPalette(); }}>
            Abrir la paleta
          </button>
        </footer>
      </div>
    </div>
  );

  return createPortal(panel, document.body);
}