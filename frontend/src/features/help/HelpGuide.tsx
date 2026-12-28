import { useEffect, useMemo, useState } from "react";
import { createPortal } from "react-dom";
import { useDialog } from "../../lib/useDialog";
import { SECTIONS, TOTAL_TOPICS, searchTopics, type Section } from "./guide";
import "./help.css";

// HelpGuideButton trae su propio botón, su estado y su atajo. Se monta con una
// línea en el menú lateral, sin envolver nada ni tocar la lógica existente:
// F1 sigue abriendo los atajos, Ctrl+F1 abre esta guía.
export function HelpGuideButton() {
  const [open, setOpen] = useState(false);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "F1" && (e.ctrlKey || e.metaKey)) {
        e.preventDefault();
        setOpen((v) => !v);
      }
    }
    const onOpen = () => setOpen(true);
    window.addEventListener("keydown", onKey);
    window.addEventListener("ezparking:open-guide", onOpen);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("ezparking:open-guide", onOpen);
    };
  }, []);

  return (
    <>
      <button className="shell-link" onClick={() => setOpen(true)} title="Guía de uso · Ctrl+F1">
        <span aria-hidden>📖</span>
        <span className="shell-link-label">Guía</span>
      </button>
      {open && <HelpGuide onClose={() => setOpen(false)} />}
    </>
  );
}

export function HelpGuide({ onClose }: { onClose: () => void }) {
  const [sectionId, setSectionId] = useState<string>(SECTIONS[0].id);
  const [query, setQuery] = useState("");
  const [openTopic, setOpenTopic] = useState<string | null>(SECTIONS[0].topics[0]?.id ?? null);

  const panelRef = useDialog<HTMLDivElement>({ onEscape: onClose });

  const searching = query.trim() !== "";
  const results = useMemo(() => searchTopics(query), [query]);

  const active: Section = SECTIONS.find((s) => s.id === sectionId) ?? SECTIONS[0];
  const rows = searching
    ? results
    : active.topics.map((topic) => ({ section: active, topic }));

  // Con una búsqueda activa las respuestas se muestran abiertas: quien busca
  // quiere leer la respuesta, no volver a pulsar para abrirla.
  const isOpen = (id: string) => searching || openTopic === id;

  function pickSection(id: string) {
    setSectionId(id);
    setQuery("");
    const first = SECTIONS.find((s) => s.id === id)?.topics[0];
    setOpenTopic(first?.id ?? null);
  }

  const panel = (
    <div className="hg-scrim" role="dialog" aria-modal="true" aria-labelledby="hg-title"
         onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}>
      <div className="hg" ref={panelRef} tabIndex={-1}>
        <header className="hg-head">
          <div className="hg-head-text">
            <h2 id="hg-title">Guía de uso</h2>
            <span className="hg-sub">{TOTAL_TOPICS} respuestas sobre el turno, las tarifas y tus datos</span>
          </div>
          <button className="hg-close" onClick={onClose} aria-label="Cerrar la guía">×</button>
        </header>

        <div className="hg-search">
          <svg viewBox="0 0 20 20" aria-hidden focusable="false">
            <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
            <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
          </svg>
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Escribe lo que ves: «placa ya dentro», «fuera de horario», «no cuadra»…"
            aria-label="Buscar en la guía"
            spellCheck={false}
          />
          {query && (
            <button className="hg-clear" onClick={() => setQuery("")} aria-label="Limpiar búsqueda">×</button>
          )}
        </div>

        <div className="hg-body">
          <nav className="hg-nav" aria-label="Secciones de la guía">
            {SECTIONS.map((s) => (
              <button key={s.id}
                      className={`hg-nav-item ${!searching && s.id === sectionId ? "is-on" : ""}`}
                      onClick={() => pickSection(s.id)}
                      aria-current={!searching && s.id === sectionId ? "true" : undefined}>
                <span className="hg-nav-icon" aria-hidden>{s.icon}</span>
                <span className="hg-nav-text">
                  <strong>{s.title}</strong>
                  <small>{s.topics.length} respuestas</small>
                </span>
              </button>
            ))}
          </nav>

          <div className="hg-content">
            {searching ? (
              <p className="hg-result-count" role="status">
                {rows.length === 0
                  ? "Ninguna respuesta coincide"
                  : `${rows.length} ${rows.length === 1 ? "respuesta" : "respuestas"} para «${query.trim()}»`}
              </p>
            ) : (
              <div className="hg-section-head">
                <span aria-hidden>{active.icon}</span>
                <div>
                  <h3>{active.title}</h3>
                  <p>{active.summary}</p>
                </div>
              </div>
            )}

            {rows.length === 0 && (
              <div className="hg-empty">
                <span aria-hidden>🔍</span>
                <p className="hg-empty-title">No encontramos «{query.trim()}»</p>
                <p className="hg-empty-hint">
                  Prueba con las palabras del mensaje que ves en pantalla, o recorre las
                  secciones de la izquierda. Si algo no está aquí, cuéntalo desde
                  Configuración → Ayuda y soporte.
                </p>
                <button className="hg-btn" onClick={() => setQuery("")}>Ver todas las secciones</button>
              </div>
            )}

            <ul className="hg-topics">
              {rows.map(({ section, topic }) => {
                const open = isOpen(topic.id);
                return (
                  <li key={topic.id} className={`hg-topic ${open ? "is-open" : ""}`}>
                    <button className="hg-q"
                            onClick={() => setOpenTopic(open && !searching ? null : topic.id)}
                            aria-expanded={open}
                            aria-controls={`hg-a-${topic.id}`}>
                      <span className="hg-q-mark" aria-hidden>{open ? "−" : "+"}</span>
                      <span className="hg-q-text">{topic.q}</span>
                      {searching && <span className="hg-q-tag">{section.title}</span>}
                    </button>

                    {open && (
                      <div className="hg-a" id={`hg-a-${topic.id}`}>
                        {topic.answer.text && <p>{topic.answer.text}</p>}
                        {topic.answer.steps && (
                          <ol>
                            {topic.answer.steps.map((s, i) => <li key={i}>{s}</li>)}
                          </ol>
                        )}
                        {topic.answer.note && (
                          <p className="hg-note">
                            <span aria-hidden>💡</span>
                            <span>{topic.answer.note}</span>
                          </p>
                        )}
                      </div>
                    )}
                  </li>
                );
              })}
            </ul>
          </div>
        </div>

        <footer className="hg-foot">
          <span><kbd>F1</kbd> atajos de teclado</span>
          <span><kbd>Ctrl</kbd><kbd>K</kbd> buscar o ejecutar</span>
          <span className="hg-foot-tip">
            ¿Falta algo? Configuración → Ayuda y soporte
          </span>
        </footer>
      </div>
    </div>
  );

  return createPortal(panel, document.body);
}