import {
  useCallback, useEffect, useMemo, useRef, useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from "react";
import { createPortal } from "react-dom";
import { prettyShortcut } from "../lib/keyboard";
import { announce } from "../lib/announce";
import { pushRecent, readRecent, searchCommands, type Command, type Match } from "./commands";
import "./ui-system.css";

type Props = { commands: Command[]; onClose: () => void };

type Row = { match: Match; group: string; recent: boolean };

export function CommandPalette({ commands, onClose }: Props) {
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const [recent, setRecent] = useState<string[]>(readRecent);

  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const restoreTo = useRef<HTMLElement | null>(null);

  const recentSet = useMemo(() => new Set(recent), [recent]);

  const rows = useMemo<Row[]>(() => {
    if (query.trim()) {
      return searchCommands(commands, query).map((m) => ({
        match: m, group: m.command.group, recent: recentSet.has(m.command.id),
      }));
    }

    const byId = new Map(commands.map((c) => [c.id, c]));
    const shortcuts: Row[] = [];
    for (const id of recent) {
      const c = byId.get(id);
      if (c) shortcuts.push({ match: { command: c, score: 0, hits: [] }, group: "Recientes", recent: true });
    }

    // Los recientes son un atajo visual, no un traslado: cada comando sigue
    // apareciendo en su grupo original para que el mapa mental no se rompa.
    const all = commands.map((c) => ({
      match: { command: c, score: 0, hits: [] } as Match,
      group: c.group,
      recent: recentSet.has(c.id),
    }));

    return [...shortcuts, ...all];
  }, [commands, query, recent, recentSet]);

  const grouped = useMemo(() => {
    const out: Array<{ group: string; items: Row[] }> = [];
    for (const r of rows) {
      const last = out[out.length - 1];
      if (last && last.group === r.group) last.items.push(r);
      else out.push({ group: r.group, items: [r] });
    }
    return out;
  }, [rows]);

  useEffect(() => {
    restoreTo.current = document.activeElement as HTMLElement | null;
    inputRef.current?.focus();
    return () => { restoreTo.current?.focus?.(); };
  }, []);

  useEffect(() => { setActive(0); }, [query]);

  useEffect(() => {
    const el = listRef.current?.querySelector<HTMLElement>(`[data-index="${active}"]`);
    el?.scrollIntoView({ block: "nearest" });
  }, [active]);

  const execute = useCallback((index: number) => {
    const row = rows[index];
    if (!row) return;
    setRecent(pushRecent(row.match.command.id));
    announce(row.match.command.title);
    onClose();
    // La acción corre tras cerrar: si abre un diálogo, el foco no compite.
    window.setTimeout(() => row.match.command.run(), 0);
  }, [rows, onClose]);

  function onKeyDown(e: ReactKeyboardEvent) {
    if (e.key === "Escape") { e.preventDefault(); onClose(); return; }
    if (e.key === "ArrowDown" || (e.key === "Tab" && !e.shiftKey)) {
      e.preventDefault();
      setActive((i) => (rows.length ? (i + 1) % rows.length : 0));
      return;
    }
    if (e.key === "ArrowUp" || (e.key === "Tab" && e.shiftKey)) {
      e.preventDefault();
      setActive((i) => (rows.length ? (i - 1 + rows.length) % rows.length : 0));
      return;
    }
    if (e.key === "Home") { e.preventDefault(); setActive(0); return; }
    if (e.key === "End") { e.preventDefault(); setActive(Math.max(0, rows.length - 1)); return; }
    if (e.key === "Enter") { e.preventDefault(); execute(active); }
  }

  let cursor = -1;

  const panel = (
    <div className="cmdk-scrim" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <div className="cmdk" role="dialog" aria-modal="true" aria-label="Paleta de comandos" onKeyDown={onKeyDown}>
        <div className="cmdk-search">
          <svg viewBox="0 0 20 20" aria-hidden focusable="false">
            <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
            <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
          </svg>
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar un módulo o una acción…"
            role="combobox"
            aria-expanded="true"
            aria-controls="cmdk-list"
            aria-activedescendant={rows[active] ? `cmdk-opt-${active}` : undefined}
            aria-label="Buscar comandos"
            spellCheck={false}
            autoComplete="off"
          />
          <span className="cmdk-count">{rows.length}</span>
        </div>

        <div className="cmdk-list" id="cmdk-list" role="listbox" aria-label="Resultados" ref={listRef}>
          {rows.length === 0 && (
            <div className="cmdk-empty">
              <span aria-hidden>🔍</span>
              <p className="cmdk-empty-title">Sin coincidencias para “{query}”</p>
              <p className="cmdk-empty-hint">
                Prueba con el nombre de un módulo: vehículos, tarifas, egresos, reportes.
              </p>
            </div>
          )}

          {grouped.map((g) => (
            <section key={g.group} className="cmdk-group">
              <h3>
                {g.group}
                {g.group === "Recientes" && <em>atajo a lo último que usaste</em>}
              </h3>
              {g.items.map((row) => {
                cursor += 1;
                const index = cursor;
                const isActive = index === active;
                const c = row.match.command;
                return (
                  <div
                    key={`${g.group}-${c.id}`}
                    id={`cmdk-opt-${index}`}
                    data-index={index}
                    role="option"
                    aria-selected={isActive}
                    className={`cmdk-item ${isActive ? "is-active" : ""}`}
                    onMouseEnter={() => setActive(index)}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => execute(index)}
                  >
                    <span className="cmdk-mark" aria-hidden>{markFor(g.group)}</span>
                    <span className="cmdk-text">
                      <strong>
                        <Highlighted text={c.title} hits={row.match.hits} />
                        {row.recent && g.group !== "Recientes" && (
                          <span className="cmdk-recent-flag" title="Usado recientemente">reciente</span>
                        )}
                      </strong>
                      <span className="cmdk-hint">{c.hint}</span>
                    </span>
                    {c.shortcut && (
                      <span className="cmdk-keys">
                        {c.shortcut.split("+").map((k, i) => (
                          <kbd key={i}>{prettyShortcut(k)}</kbd>
                        ))}
                      </span>
                    )}
                  </div>
                );
              })}
            </section>
          ))}
        </div>

        <footer className="cmdk-foot">
          <span><kbd>↑</kbd><kbd>↓</kbd> navegar</span>
          <span><kbd>↵</kbd> ejecutar</span>
          <span><kbd>Esc</kbd> cerrar</span>
          <span className="cmdk-foot-tip">Escribe para filtrar por nombre o por lo que hace</span>
        </footer>
      </div>
    </div>
  );

  return createPortal(panel, document.body);
}

function markFor(group: string): string {
  if (group === "Recientes") return "🕘";
  if (group === "Ir a") return "→";
  if (group === "Crear") return "+";
  if (group === "Revisar") return "🔔";
  return "⌘";
}

function Highlighted({ text, hits }: { text: string; hits: number[] }) {
  if (hits.length === 0) return <>{text}</>;
  const set = new Set(hits);
  return (
    <>
      {Array.from(text).map((ch, i) =>
        set.has(i) ? <mark key={i}>{ch}</mark> : <span key={i}>{ch}</span>,
      )}
    </>
  );
}