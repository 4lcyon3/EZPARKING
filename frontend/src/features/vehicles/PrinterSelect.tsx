import { useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { PrinterIcon } from "@/components/ActionIcons";
import { defaultPrinter, type Printer } from "./ticketApi";

type Props = {
  printers: Printer[];
  value: string;
  onChange: (name: string) => void;
  disabled?: boolean;
  loading?: boolean;
};

function badges(p: Printer) {
  const out: Array<{ text: string; tone: string }> = [];
  if (p.default) out.push({ text: "Predeterminada", tone: "is-default" });
  if (p.offline) out.push({ text: "Sin conexión", tone: "is-off" });
  if (p.shared) out.push({ text: "Compartida", tone: "is-shared" });
  return out;
}

// PrinterSelect es un desplegable propio, no una lista expandida: el diálogo
// mantiene su altura aunque haya diez impresoras. El menú vive DENTRO del
// panel del diálogo para que el foco atrapado no lo expulse, y se abre sobre
// el cuerpo porque la barra que lo contiene no recorta su desbordamiento.
export function PrinterSelect({ printers, value, onChange, disabled, loading }: Props) {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const wrapRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const typed = useRef({ text: "", at: 0 });
  const listId = useId();

  const ordered = useMemo(() => [...printers].sort((a, b) => {
    if (a.default !== b.default) return a.default ? -1 : 1;
    if (a.offline !== b.offline) return a.offline ? 1 : -1;
    return a.name.localeCompare(b.name);
  }), [printers]);

  const selected = useMemo(
    () => ordered.find((p) => p.name === value) ?? defaultPrinter(ordered),
    [ordered, value],
  );
  const none = !loading && ordered.length === 0;

  const close = useCallback((restoreFocus = true) => {
    setOpen(false);
    if (restoreFocus) triggerRef.current?.focus();
  }, []);

  const openMenu = useCallback(() => {
    if (disabled || ordered.length === 0) return;
    const idx = ordered.findIndex((p) => p.name === selected?.name);
    setActive(idx >= 0 ? idx : 0);
    setOpen(true);
  }, [disabled, ordered, selected]);

  const commit = useCallback((index: number) => {
    const p = ordered[index];
    if (!p) return;
    onChange(p.name);
    close();
  }, [ordered, onChange, close]);

  useEffect(() => {
    if (!open) return;
    menuRef.current?.focus();
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const el = menuRef.current?.querySelector<HTMLElement>(`[data-index="${active}"]`);
    el?.scrollIntoView({ block: "nearest" });
  }, [open, active]);

  // Teclado en fase de captura: el diálogo escucha Escape en burbuja y cerraría
  // todo el diálogo. Aquí se consume primero para que Escape cierre solo el menú.
  useEffect(() => {
    if (!open) return;

    function onKey(e: KeyboardEvent) {
      switch (e.key) {
        case "Escape":
          e.preventDefault(); e.stopPropagation(); close(); return;
        case "ArrowDown":
          e.preventDefault(); e.stopPropagation();
          setActive((i) => (i + 1) % ordered.length); return;
        case "ArrowUp":
          e.preventDefault(); e.stopPropagation();
          setActive((i) => (i - 1 + ordered.length) % ordered.length); return;
        case "Home":
          e.preventDefault(); e.stopPropagation(); setActive(0); return;
        case "End":
          e.preventDefault(); e.stopPropagation(); setActive(ordered.length - 1); return;
        case "Enter":
        case " ":
          e.preventDefault(); e.stopPropagation(); commit(active); return;
        case "Tab":
          close(false); return;
        default:
          break;
      }
      if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const now = Date.now();
        typed.current.text = now - typed.current.at < 700 ? typed.current.text + e.key : e.key;
        typed.current.at = now;
        const q = typed.current.text.toLowerCase();
        const hit = ordered.findIndex((p) => p.name.toLowerCase().startsWith(q));
        if (hit >= 0) { e.preventDefault(); setActive(hit); }
      }
    }

    function onDown(e: MouseEvent) {
      if (!wrapRef.current?.contains(e.target as Node)) close(false);
    }

    window.addEventListener("keydown", onKey, true);
    window.addEventListener("mousedown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("mousedown", onDown);
    };
  }, [open, ordered, active, commit, close]);

  useEffect(() => {
    if (disabled) setOpen(false);
  }, [disabled]);

  const tags = selected ? badges(selected) : [];

  return (
    <div className={`ps ${open ? "is-open" : ""}`} ref={wrapRef}>
      <button
        type="button"
        ref={triggerRef}
        className={`ps-trigger ${none ? "is-empty" : ""}`}
        disabled={disabled || loading || none}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? listId : undefined}
        aria-label="Impresora de destino"
        onClick={() => (open ? close() : openMenu())}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); openMenu(); }
        }}
      >
        <span className="ps-trigger-icon" aria-hidden><PrinterIcon size={17} /></span>
        <span className="ps-trigger-text">
          <span className="ps-trigger-label">Impresora</span>
          <strong>
            {loading ? "Buscando impresoras…"
              : none ? "Ninguna detectada"
              : selected?.name ?? "Elegir impresora"}
          </strong>
        </span>
        {tags.length > 0 && (
          <span className="ps-trigger-tags">
            {tags.slice(0, 2).map((t) => (
              <em key={t.text} className={`ps-tag ${t.tone}`}>{t.text}</em>
            ))}
          </span>
        )}
        {ordered.length > 1 && <span className="ps-count">{ordered.length}</span>}
        <span className="ps-chevron" aria-hidden>▾</span>
      </button>

      {open && (
        <div className="ps-menu" id={listId} ref={menuRef} tabIndex={-1} role="listbox"
             aria-label="Impresoras instaladas" aria-activedescendant={`${listId}-${active}`}>
          {ordered.map((p, i) => {
            const on = p.name === selected?.name;
            return (
              <div
                key={p.name}
                id={`${listId}-${i}`}
                data-index={i}
                role="option"
                aria-selected={on}
                className={`ps-option ${i === active ? "is-active" : ""} ${on ? "is-on" : ""}`}
                onMouseEnter={() => setActive(i)}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => commit(i)}
              >
                <span className="ps-check" aria-hidden>{on ? "✓" : ""}</span>
                <span className="ps-option-text">
                  <strong>{p.name}</strong>
                  <span className="ps-option-tags">
                    {badges(p).map((t) => (
                      <em key={t.text} className={`ps-tag ${t.tone}`}>{t.text}</em>
                    ))}
                    {badges(p).length === 0 && <em className="ps-tag is-plain">Disponible</em>}
                  </span>
                </span>
              </div>
            );
          })}
          <p className="ps-menu-hint">↑ ↓ navegar · Enter elegir · Esc cerrar</p>
        </div>
      )}

      {none && (
        <p className="ps-note is-warn">
          No se detectó ninguna impresora. El ticket se guarda igual: ábrelo y envíalo
          desde el visor, o instala la impresora en Windows.
        </p>
      )}
      {selected?.offline && !none && (
        <p className="ps-note is-warn">
          Esta impresora figura sin conexión. Revisa el encendido y el cable antes de enviar.
        </p>
      )}
    </div>
  );
}