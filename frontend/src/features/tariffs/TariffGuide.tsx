import { useEffect, useRef, useState } from "react";
import { useDialog } from "../../lib/useDialog";
import "./tariffs.css";

const SECTIONS = [
  { id: "modelo", label: "Cómo funciona", icon: "🧩" },
  { id: "tramos", label: "Tipos de tramo", icon: "🧱" },
  { id: "recetas", label: "Recetas listas", icon: "📐" },
  { id: "estados", label: "Estados y botones", icon: "🔀" },
  { id: "retiro", label: "Eliminar o archivar", icon: "🗂" },
  { id: "versiones", label: "Cambiar precios", icon: "🛡" },
] as const;

type SectionId = (typeof SECTIONS)[number]["id"];

export function TariffGuide({ onClose }: { onClose: () => void }) {
  const [section, setSection] = useState<SectionId>("modelo");
  const panel = useRef<HTMLDivElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const panelRef = useDialog<HTMLDivElement>({ onEscape: onClose });
  const index = SECTIONS.findIndex((s) => s.id === section);

  useEffect(() => { panel.current?.focus(); }, []);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "ArrowRight" || e.key === "ArrowDown") {
        e.preventDefault();
        setSection(SECTIONS[Math.min(SECTIONS.length - 1, index + 1)].id);
      }
      if (e.key === "ArrowLeft" || e.key === "ArrowUp") {
        e.preventDefault();
        setSection(SECTIONS[Math.max(0, index - 1)].id);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [index, onClose]);

  useEffect(() => { content.current?.scrollTo({ top: 0 }); }, [section]);

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Cómo funcionan las tarifas"
         ref={panelRef} tabIndex={-1}>
      <div className="dialog guide-dialog" ref={panel} tabIndex={-1}>
        <header className="tariff-head">
          <div className="guide-title">
            <span className="guide-badge" aria-hidden>💲</span>
            <div>
              <h2>Guía del sistema de tarifas</h2>
              <p className="muted">Seis pasos cortos · usa ← → para avanzar</p>
            </div>
          </div>
          <button className="dialog-close" onClick={onClose} aria-label="Cerrar guía">×</button>
        </header>

        <div className="guide-layout">
          <nav className="guide-nav" aria-label="Secciones de la guía">
            {SECTIONS.map((s, i) => (
              <button key={s.id} className={`guide-nav-item ${s.id === section ? "is-on" : ""}`}
                      onClick={() => setSection(s.id)}
                      aria-current={s.id === section ? "step" : undefined}>
                <span className="guide-nav-num">{i + 1}</span>
                <span className="guide-nav-icon" aria-hidden>{s.icon}</span>
                <span className="guide-nav-label">{s.label}</span>
              </button>
            ))}
          </nav>

          <div className="guide-content" ref={content}>
            {section === "modelo" && <Modelo />}
            {section === "tramos" && <Tramos />}
            {section === "recetas" && <Recetas />}
            {section === "estados" && <Estados />}
            {section === "retiro" && <Retiro />}
            {section === "versiones" && <Versiones />}
          </div>
        </div>

        <footer className="guide-footer">
          <span className="guide-progress">
            {SECTIONS.map((s, i) => (
              <span key={s.id} className={`guide-dot ${i === index ? "is-on" : ""} ${i < index ? "is-done" : ""}`} />
            ))}
            <span className="muted">{index + 1} / {SECTIONS.length}</span>
          </span>
          <div className="row-actions">
            <button className="btn-ghost btn-sm" onClick={() => setSection(SECTIONS[Math.max(0, index - 1)].id)}
                    disabled={index === 0}>← Anterior</button>
            {index < SECTIONS.length - 1 ? (
              <button className="btn-primary btn-sm"
                      onClick={() => setSection(SECTIONS[index + 1].id)}>Siguiente →</button>
            ) : (
              <button className="btn-primary btn-sm" onClick={onClose}>Entendido</button>
            )}
          </div>
        </footer>
      </div>
    </div>
  );
}

function Modelo() {
  return (
    <>
      <h3 className="guide-h">Una tarifa es una lista ordenada de tramos</h3>
      <p>
        El tiempo del vehículo se consume <b>tramo por tramo, de arriba hacia abajo</b>. Cada tramo
        cubre un pedazo de la permanencia y aporta su importe. La suma es lo que se cobra.
      </p>

      <div className="guide-flow">
        <div className="guide-flow-step">
          <span className="guide-flow-n">1</span>
          <div>
            <strong>Entra el vehículo</strong>
            <span className="muted">se guarda la hora exacta y la tarifa vigente</span>
          </div>
        </div>
        <span className="guide-flow-arrow" aria-hidden>↓</span>
        <div className="guide-flow-step">
          <span className="guide-flow-n">2</span>
          <div>
            <strong>Se recorren los tramos</strong>
            <span className="muted">cada uno consume el tiempo que le corresponde</span>
          </div>
        </div>
        <span className="guide-flow-arrow" aria-hidden>↓</span>
        <div className="guide-flow-step">
          <span className="guide-flow-n">3</span>
          <div>
            <strong>Se suma el importe</strong>
            <span className="muted">con desglose auditable tramo por tramo</span>
          </div>
        </div>
      </div>

      <div className="guide-rule">
        <strong>La regla que no puedes romper</strong>
        <p>
          El <b>último tramo</b> debe cubrir todo el tiempo que quede: un tramo recurrente, o un
          bloque con <i>repetir</i> activado. Si no, habría vehículos sin precio y el sistema
          rechaza la tarifa antes de guardarla.
        </p>
      </div>

      <p className="guide-note">
        El orden se cambia con las flechas ↑ ↓ de cada tramo en el editor. Un bloque que va primero
        se consume antes que el recurrente que lo sigue.
      </p>
    </>
  );
}

function Tramos() {
  return (
    <>
      <h3 className="guide-h">Dos tipos de tramo, dos formas de cobrar</h3>

      <div className="guide-cards">
        <article className="guide-card is-block">
          <header><span aria-hidden>🧱</span><strong>Bloque</strong></header>
          <p>Un periodo completo por un precio fijo. Se cobra <b>entero</b> aunque se use parcialmente.</p>
          <dl>
            <dt>Duración en minutos</dt>
            <dd>1440 min = 1 día. Útil para tarifas por día o por paquete.</dd>
            <dt>Hora del reloj</dt>
            <dd>«hasta las 08:00», en la zona horaria del establecimiento.</dd>
            <dt>Forzar día siguiente</dt>
            <dd>Si la hora ya pasó hoy, el límite salta al día siguiente.</dd>
            <dt>Repetir</dt>
            <dd>El bloque se aplica tantas veces como quepa en el tiempo restante.</dd>
          </dl>
        </article>

        <article className="guide-card is-recurring">
          <header><span aria-hidden>🔁</span><strong>Recurrente</strong></header>
          <p>Se cobra por cada unidad de tiempo. Nunca se agota: por eso suele cerrar la tarifa.</p>
          <dl>
            <dt>Cada (minutos)</dt>
            <dd>60 = por hora, 30 = por media hora, 1440 = por día.</dd>
            <dt>Precio por unidad</dt>
            <dd>Lo que cuesta cada unidad de ese tamaño.</dd>
            <dt>Unidad iniciada completa</dt>
            <dd>2 h 03 min con tarifa por hora se cobra como 3 horas.</dd>
            <dt>Proporcional</dt>
            <dd>2 h 30 min se cobra como 2,5 horas.</dd>
          </dl>
        </article>
      </div>

      <div className="guide-rule is-warn">
        <strong>Cantidad contratada</strong>
        <p>
          Solo aparece si la tarifa tiene bloques. Al activarla, el trabajador puede elegir
          «2 noches» o «3 días» al ingresar. El sistema calcula hasta cuándo llega esa cobertura
          y cobra exceso únicamente después de ese momento.
        </p>
      </div>
    </>
  );
}

function Recetas() {
  const rows = [
    {
      name: "Por hora", icon: "⏱",
      tiers: ["Recurrente · cada 60 min · 5.00"],
      case: "Entra 10:00 · sale 12:03",
      result: "15.00",
      why: "3 horas iniciadas × 5.00",
    },
    {
      name: "Por día", icon: "📅",
      tiers: ["Bloque · 1440 min · 20.00 · repite"],
      case: "Entra lunes 09:00 · sale martes 10:00",
      result: "40.00",
      why: "2 bloques completos: el segundo se cobra entero aunque se usen 60 min",
    },
    {
      name: "Nocturna", icon: "🌙",
      tiers: ["Bloque · hasta 08:00 · 10.00", "Recurrente · cada 60 min · 3.00"],
      case: "Entra 22:00 · sale 09:30 del día siguiente",
      result: "16.00",
      why: "10.00 del bloque + 2 horas iniciadas de exceso × 3.00",
    },
    {
      name: "Fracción proporcional", icon: "⚖️",
      tiers: ["Recurrente · cada 60 min · 5.00 · proporcional"],
      case: "Entra 10:00 · sale 12:30",
      result: "12.50",
      why: "2,5 horas × 5.00",
    },
  ];

  return (
    <>
      <h3 className="guide-h">Cuatro puntos de partida ya válidos</h3>
      <p>
        En el editor, la fila <b>«Empezar desde una plantilla»</b> carga estos tramos. Después
        cambias los precios a los de tu operación.
      </p>

      <div className="guide-recipes-grid">
        {rows.map((r) => (
          <article key={r.name} className="guide-recipe">
            <header>
              <span aria-hidden>{r.icon}</span>
              <strong>{r.name}</strong>
            </header>
            <ul className="guide-recipe-tiers">
              {r.tiers.map((t) => <li key={t}>{t}</li>)}
            </ul>
            <div className="guide-recipe-case">
              <span className="muted">{r.case}</span>
              <strong className="tabular">{r.result}</strong>
            </div>
            <p className="muted">{r.why}</p>
          </article>
        ))}
      </div>

      <div className="guide-rule">
        <strong>Compruébalo sin guardar</strong>
        <p>
          La <b>vista previa</b> del editor usa el mismo motor que el cobro real. Escribes horas y
          minutos y ves el importe con su desglose. Nada se guarda al previsualizar.
        </p>
      </div>
    </>
  );
}

function Estados() {
  return (
    <>
      <h3 className="guide-h">Tres estados y qué permite cada uno</h3>

      <div className="guide-diagram">
        <svg viewBox="0 0 780 320" role="img"
             aria-label="Diagrama: activa se desactiva a inactiva; inactiva se archiva o se elimina; archivada se restaura a inactiva">
          <defs>
            <marker id="ar-green" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
              <path d="M0 0 L10 5 L0 10 z" fill="#16A34A" />
            </marker>
            <marker id="ar-red" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
              <path d="M0 0 L10 5 L0 10 z" fill="#DC2626" />
            </marker>
            <marker id="ar-lead" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
              <path d="M0 0 L10 5 L0 10 z" fill="#64748B" />
            </marker>
            <marker id="ar-blue" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
              <path d="M0 0 L10 5 L0 10 z" fill="#2563EB" />
            </marker>
          </defs>

          <rect x="30" y="70" width="160" height="60" rx="12" fill="#DCFCE7" stroke="#86EFAC" strokeWidth="1.5" />
          <text x="110" y="96" textAnchor="middle" fontSize="15" fontWeight="700" fill="#166534">ACTIVA</text>
          <text x="110" y="115" textAnchor="middle" fontSize="11" fill="#15803D">se ofrece en el ingreso</text>

          <rect x="310" y="70" width="160" height="60" rx="12" fill="#FEE2E2" stroke="#FCA5A5" strokeWidth="1.5" />
          <text x="390" y="96" textAnchor="middle" fontSize="15" fontWeight="700" fill="#991B1B">INACTIVA</text>
          <text x="390" y="115" textAnchor="middle" fontSize="11" fill="#B91C1C">fuera del ingreso</text>

          <rect x="590" y="70" width="160" height="60" rx="12" fill="#E2E8F0" stroke="#CBD5E1" strokeWidth="1.5" />
          <text x="670" y="96" textAnchor="middle" fontSize="15" fontWeight="700" fill="#334155">ARCHIVADA</text>
          <text x="670" y="115" textAnchor="middle" fontSize="11" fill="#475569">oculta, con historial</text>

          <rect x="310" y="230" width="160" height="60" rx="12" fill="#F1F5F9" stroke="#94A3B8" strokeWidth="1.5" strokeDasharray="5 4" />
          <text x="390" y="256" textAnchor="middle" fontSize="15" fontWeight="700" fill="#334155">ELIMINADA</text>
          <text x="390" y="275" textAnchor="middle" fontSize="11" fill="#475569">no vuelve</text>

          <line x1="190" y1="88" x2="304" y2="88" stroke="#DC2626" strokeWidth="2" markerEnd="url(#ar-red)" />
          <text x="250" y="80" textAnchor="middle" fontSize="11" fontWeight="600" fill="#991B1B">casilla ✕</text>

          <line x1="310" y1="118" x2="196" y2="118" stroke="#16A34A" strokeWidth="2" markerEnd="url(#ar-green)" />
          <text x="250" y="136" textAnchor="middle" fontSize="11" fontWeight="600" fill="#166534">casilla ✓</text>

          <line x1="470" y1="88" x2="584" y2="88" stroke="#64748B" strokeWidth="2" markerEnd="url(#ar-lead)" />
          <text x="530" y="80" textAnchor="middle" fontSize="11" fontWeight="600" fill="#334155">Archivar</text>

          <line x1="590" y1="118" x2="476" y2="118" stroke="#2563EB" strokeWidth="2" markerEnd="url(#ar-blue)" />
          <text x="530" y="136" textAnchor="middle" fontSize="11" fontWeight="600" fill="#1E40AF">Restaurar</text>

          <line x1="390" y1="130" x2="390" y2="224" stroke="#DC2626" strokeWidth="2" markerEnd="url(#ar-red)" />
          <text x="400" y="172" fontSize="11" fontWeight="600" fill="#991B1B">Eliminar</text>
          <text x="400" y="188" fontSize="10" fill="#B91C1C">solo si nunca se usó</text>

          <text x="530" y="60" textAnchor="middle" fontSize="10" fill="#64748B">solo si ya tiene historial</text>
        </svg>
      </div>

      <h3 className="guide-h">Referencia de controles de la tabla</h3>
      <table className="guide-table">
        <thead>
          <tr><th>Control</th><th>Aparece en</th><th>Qué hace</th></tr>
        </thead>
        <tbody>
          <tr>
            <td><span className="state-box is-on is-sample" aria-hidden>✓</span></td>
            <td>Activa</td>
            <td>Clic la <b>desactiva</b>: deja de ofrecerse al registrar un ingreso.</td>
          </tr>
          <tr>
            <td><span className="state-box is-off is-sample" aria-hidden>✕</span></td>
            <td>Inactiva</td>
            <td>Clic la <b>activa</b>: vuelve a aparecer en el ingreso.</td>
          </tr>
          <tr>
            <td><span className="btn-act btn-edit is-sample">Editar</span></td>
            <td>Activa e inactiva</td>
            <td>Abre el editor de tramos. <b>Deshabilitado si está inactiva</b>: actívala primero.</td>
          </tr>
          <tr>
            <td><span className="btn-act btn-duplicate is-sample">Duplicar</span></td>
            <td>Activa e inactiva</td>
            <td>Crea una copia con otro nombre para partir de algo ya hecho. También requiere activa.</td>
          </tr>
          <tr>
            <td><span className="btn-act btn-delete is-sample">Eliminar</span></td>
            <td>Solo inactiva <b>sin uso</b></td>
            <td>Borra el esquema y todas sus versiones. <b>Irreversible.</b></td>
          </tr>
          <tr>
            <td><span className="btn-act btn-archive is-sample">Archivar</span></td>
            <td>Solo inactiva <b>con historial</b></td>
            <td>Sale de la lista. Conserva las versiones para reportes y cobros ya registrados.</td>
          </tr>
          <tr>
            <td><span className="btn-act btn-restore is-sample">Restaurar</span></td>
            <td>Solo archivada</td>
            <td>La devuelve a la lista como <b>inactiva</b>. Tú decides si la reactivas.</td>
          </tr>
          <tr>
            <td><span className="badge badge-neutral">Archivada</span></td>
            <td>Solo archivada</td>
            <td>Etiqueta informativa en la columna Estado. No es clicable.</td>
          </tr>
        </tbody>
      </table>

      <p className="guide-note">
        Una tarifa <b>activa nunca muestra botón de retiro</b>: primero se desactiva con la casilla.
        Es una precondición deliberada para no retirar del ingreso algo que se está vendiendo.
      </p>
    </>
  );
}

function Retiro() {
  return (
    <>
      <h3 className="guide-h">El botón decide por ti: archivar o eliminar</h3>
      <p>
        No eliges entre las dos acciones. El sistema mira el historial de la tarifa y muestra
        la que corresponde, con el color que le toca.
      </p>

      <ol className="guide-steps">
        <li>
          <span className="guide-step-n">1</span>
          <div>
            <strong>¿Está activa?</strong>
            <p className="muted">
              Sí → no hay botón de retiro. Desactívala con la casilla de Estado para dejar de
              ofrecerla en el ingreso.
            </p>
          </div>
        </li>
        <li>
          <span className="guide-step-n">2</span>
          <div>
            <strong>¿Hay vehículos dentro con ella?</strong>
            <p className="muted">
              Sí → el retiro se bloquea y el aviso dice cuántos son. Registra su salida o cobro;
              una tarifa inactiva puede tener vehículos que entraron antes de desactivarla.
            </p>
          </div>
        </li>
        <li>
          <span className="guide-step-n">3</span>
          <div>
            <strong>¿Se usó alguna vez en un vehículo?</strong>
            <p className="muted">
              Nunca → botón <b>Eliminar</b> rojo. Ya se usó → botón <b>Archivar</b> plomo.
              Debajo del nombre verás «sin uso» o el número de registros.
            </p>
          </div>
        </li>
      </ol>

      <div className="guide-cards">
        <article className="guide-card is-danger">
          <header><span className="btn-act btn-delete is-sample">Eliminar</span></header>
          <p>
            La tarifa nunca se vendió: era una prueba o un error de tipeo. Se borran el esquema,
            sus versiones y sus tramos. <b>No hay vuelta atrás.</b>
          </p>
        </article>
        <article className="guide-card is-lead">
          <header><span className="btn-act btn-archive is-sample">Archivar</span></header>
          <p>
            Ya hay cobros calculados con ella. Se oculta de la lista, pero sus versiones siguen
            existiendo: un reporte de un mes anterior mantiene la tarifa con la que se cobró.
            Puedes <b>restaurarla</b> cuando quieras.
          </p>
        </article>
      </div>

      <div className="guide-rule">
        <strong>Por qué no se borra todo</strong>
        <p>
          Cada estancia guarda la versión de tarifa con la que se calculó su importe. Borrar una
          tarifa usada dejaría esos registros sin origen y los reportes históricos perderían
          sentido. Archivar resuelve la limpieza de la lista sin tocar la contabilidad.
        </p>
      </div>

      <p className="guide-note">
        Las píldoras <b>Activas / Inactivas / Archivadas</b> de arriba filtran por estado con un
        clic y muestran cuántas hay en cada uno. La lista abre en «Activas», así lo retirado no
        se acumula a la vista.
      </p>
    </>
  );
}

function Versiones() {
  return (
    <>
      <h3 className="guide-h">Cambiar precios nunca altera lo ya vendido</h3>

      <div className="guide-versions">
        <article className="guide-version">
          <span className="tariff-version-num">v1</span>
          <strong>Recurrente · 60 min · 3.00</strong>
          <p className="muted">Un automóvil entró a las 22:00 con esta versión.</p>
        </article>
        <span className="guide-version-arrow" aria-hidden>→</span>
        <article className="guide-version is-current">
          <span className="tariff-version-num">v2</span>
          <strong>Recurrente · 60 min · 4.00</strong>
          <p className="muted">Publicada después. Aplica a los ingresos nuevos.</p>
        </article>
      </div>

      <div className="guide-rule is-safe">
        <strong>El automóvil de las 22:00 se cobra a 3.00</strong>
        <p>
          Al ingresar se congela una copia de las condiciones en la propia estancia. Ese
          «snapshot» es el que se usa al cobrar, aunque la tarifa cambie diez veces después.
          Es la garantía de que nunca le cobras a un cliente un precio distinto al que se le
          mostró al entrar.
        </p>
      </div>

      <h3 className="guide-h">Cuándo se publica una versión nueva</h3>
      <table className="guide-table">
        <thead><tr><th>Qué cambias</th><th>Resultado</th></tr></thead>
        <tbody>
          <tr>
            <td>Precio, minutos, hora límite, orden o tipo de un tramo</td>
            <td><b>Versión nueva</b> · el aviso dice «versión N publicada»</td>
          </tr>
          <tr>
            <td>Solo el nombre, el tipo de vehículo o la unidad</td>
            <td>Sin versión nueva · el aviso dice «sin cambios en los tramos»</td>
          </tr>
          <tr>
            <td>Activar o desactivar</td>
            <td>Sin versión nueva · solo cambia su disponibilidad</td>
          </tr>
        </tbody>
      </table>

      <p className="guide-note">
        Guardar siempre valida con el motor antes de escribir. Si el último tramo no cubre todo
        el tiempo restante, o una hora está mal escrita, la tarifa se rechaza y no se publica
        nada: nunca queda una tarifa a medias en la base.
      </p>
    </>
  );
}