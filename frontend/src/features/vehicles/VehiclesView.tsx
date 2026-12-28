import { useCallback, useEffect, useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { InfoIcon, PrinterIcon } from "@/components/ActionIcons";
import { api, toAppError, type Catalog, type Stay } from "./api";
import { EntryDialog } from "./EntryDialog";
import { ChargeDialog } from "../billing/ChargeDialog";
import { VoidDialog } from "../billing/VoidDialog";
import { billingApi } from "../billing/api";
import { resolveState } from "./state";
import { InfoPopover } from "./InfoPopover";
import { PrintDialog } from "./PrintDialog";
import { elapsedSeconds, formatDateTime, formatDuration } from "@/lib/format";
import { useDialog } from "@/lib/useDialog";
import "./vehicles.css";
import "../billing/billing.css";
import "../billing/void.css";
import "./ticket.css";

const PAGE = 25;

const COLUMNS: Array<{ key: string; label: string }> = [
  { key: "tipo", label: "Vehículo" },
  { key: "placa", label: "Placa" },
  { key: "ingreso", label: "Ingreso" },
  { key: "estado", label: "Estado" },
];

const FINANCIAL_OPTIONS = [
  { value: "", label: "Todos los estados" },
  { value: "PENDIENTE", label: "Pendiente de pago" },
  { value: "PAGADO", label: "Pagado" },
];

type Notice = { text: string; undo?: Stay };
type InfoTarget = { stay: Stay; anchor: HTMLElement };

export function VehiclesView() {
  const [catalog, setCatalog] = useState<Catalog | null>(null);
  const [items, setItems] = useState<Stay[]>([]);
  const [total, setTotal] = useState(0);
  const [plate, setPlate] = useState("");
  const [typeId, setTypeId] = useState(0);
  const [financial, setFinancial] = useState("");
  const [onlyInside, setOnlyInside] = useState(false);
  const [sortBy, setSortBy] = useState("ingreso");
  const [sortDesc, setSortDesc] = useState(true);
  const [offset, setOffset] = useState(0);

  const [editing, setEditing] = useState<{ editing?: Stay } | null>(null);
  const [charging, setCharging] = useState<Stay | null>(null);
  const [voiding, setVoiding] = useState<Stay | null>(null);
  const [exiting, setExiting] = useState<Stay | null>(null);
  const [printing, setPrinting] = useState<Stay | null>(null);
  const [info, setInfo] = useState<InfoTarget | null>(null);

  const [notice, setNotice] = useState<Notice | null>(null);
  const [busyExit, setBusyExit] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [, setTick] = useState(0);

  const exitRef = useDialog<HTMLDivElement>({
    active: !!exiting,
    onEscape: busyExit ? undefined : () => setExiting(null),
  });

  const loadCatalog = useCallback(async () => {
    try {
      setCatalog(await api.catalog());
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    }
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const page = await api.list({
        plate, vehicleTypeId: typeId, onlyInside, financial,
        sortBy, sortDesc, limit: PAGE, offset,
      });
      setItems(page.items);
      setTotal(page.total);
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, [plate, typeId, onlyInside, financial, sortBy, sortDesc, offset]);

  useEffect(() => { loadCatalog(); }, [loadCatalog]);
  useEffect(() => { const id = setTimeout(load, 200); return () => clearTimeout(id); }, [load]);
  useEffect(() => {
    const id = setInterval(() => setTick((n) => n + 1), 1000);
    return () => clearInterval(id);
  }, []);
  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(null), notice.undo ? 9000 : 4200);
    return () => clearTimeout(id);
  }, [notice]);

  useEffect(() => {
    const openEntry = () => setEditing({});
    const focusSearch = () => {
      const el = document.getElementById("f-plate") as HTMLInputElement | null;
      el?.focus();
      el?.select();
    };
    window.addEventListener("ezparking:new-entry", openEntry);
    window.addEventListener("ezparking:focus-search", focusSearch);
    return () => {
      window.removeEventListener("ezparking:new-entry", openEntry);
      window.removeEventListener("ezparking:focus-search", focusSearch);
    };
  }, []);

  const hasFilters = plate !== "" || typeId !== 0 || financial !== "" || onlyInside;

  const range = useMemo(() => {
    if (total === 0) return "Sin resultados";
    return `${offset + 1}–${Math.min(offset + items.length, total)} de ${total}`;
  }, [offset, items.length, total]);

  function toggleSort(col: string) {
    if (sortBy === col) setSortDesc((d) => !d);
    else { setSortBy(col); setSortDesc(false); }
    setOffset(0);
  }

  function resetFilters() {
    setPlate(""); setTypeId(0); setFinancial(""); setOnlyInside(false); setOffset(0);
  }

  function afterChange(message?: string) {
    load();
    if (message) setNotice({ text: message });
  }

  function afterCharge(stay: Stay) {
    load();
    setNotice({ text: `Cobro registrado · ${stay.plate || stay.ticket}`, undo: stay });
  }

  function startUndo(stay: Stay) {
    setNotice(null);
    setCharging(null);
    setVoiding(stay);
  }

  function openInfo(stay: Stay, el: HTMLElement) {
    setInfo((cur) => (cur?.stay.id === stay.id ? null : { stay, anchor: el }));
  }

  function printFromInfo() {
    if (!info) return;
    const stay = info.stay;
    setInfo(null);
    setPrinting(stay);
  }

  async function confirmExit() {
    if (!exiting || busyExit) return;
    setBusyExit(true);
    try {
      await billingApi.registerExit(exiting.id);
      setNotice({ text: `Salida registrada · ${exiting.plate || exiting.ticket}` });
      setExiting(null);
      load();
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setBusyExit(false);
    }
  }

  if (!catalog) {
    return (
      <section className="veh">
        <div className="veh-head"><div className="veh-title"><h1>Vehículos</h1></div></div>
        {error ? (
          <div className="alert alert-error">
            <p>No se pudo cargar el catálogo: {error}</p>
            <button className="btn-ghost" onClick={loadCatalog}>Reintentar</button>
          </div>
        ) : (
          <div className="skeleton-card" aria-busy="true">
            <span className="skeleton-line w40" />
            <span className="skeleton-line w70" />
            <span className="skeleton-line w55" />
            <p className="muted">Cargando catálogo…</p>
          </div>
        )}
      </section>
    );
  }

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Vehículos</h1>
          <span className="veh-count" aria-live="polite">{range}</span>
        </div>
        <button className="btn-primary btn-new" onClick={() => setEditing({})}>
          <span aria-hidden className="plus">+</span> Nuevo ingreso
        </button>
      </div>

      <div className="filters" role="search" aria-label="Filtros de vehículos">
        <div className="field field-search">
          <label htmlFor="f-plate">Buscar placa</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id="f-plate" value={plate} placeholder="ABC-123"
                   onChange={(e) => { setPlate(e.target.value.toUpperCase()); setOffset(0); }} />
            {plate && (
              <button className="input-clear" onClick={() => { setPlate(""); setOffset(0); }}
                      aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field">
          <label htmlFor="f-type">Tipo de vehículo</label>
          <select id="f-type" value={typeId} onChange={(e) => { setTypeId(Number(e.target.value)); setOffset(0); }}>
            <option value={0}>Todos los tipos</option>
            {catalog.types.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="f-fin">Estado de pago</label>
          <select id="f-fin" value={financial} onChange={(e) => { setFinancial(e.target.value); setOffset(0); }}>
            {FINANCIAL_OPTIONS.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
          </select>
        </div>

        <div className="field field-toggle">
          <span className="field-label">Ocupación</span>
          <label className="switch">
            <input type="checkbox" checked={onlyInside}
                   onChange={(e) => { setOnlyInside(e.target.checked); setOffset(0); }} />
            <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
            <span className="switch-text">Solo dentro</span>
          </label>
        </div>

        <button className="btn-ghost btn-reset" onClick={resetFilters} disabled={!hasFilters}>
          Limpiar filtros
        </button>
      </div>

      {error && (
        <div className="alert alert-error">
          <p>{error}</p>
          <button className="btn-ghost" onClick={load}>Reintentar</button>
        </div>
      )}

      <div className={`grid-wrap ${loading ? "is-loading" : ""}`} aria-busy={loading}>
        <table className="grid">
          <thead>
            <tr>
              {COLUMNS.map((c) => {
                const active = sortBy === c.key;
                return (
                  <th key={c.key} aria-sort={active ? (sortDesc ? "descending" : "ascending") : "none"}>
                    <button className={`th-sort ${active ? "is-active" : ""}`} onClick={() => toggleSort(c.key)}
                            title={`Ordenar por ${c.label.toLowerCase()}`}>
                      {c.label}
                      <span className="sort-mark" aria-hidden>{active ? (sortDesc ? "▾" : "▴") : "↕"}</span>
                    </button>
                  </th>
                );
              })}
              <th className="th-info"><span className="vh-sr">Información</span></th>
              <th className="th-actions">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {items.map((s) => {
              const st = resolveState(s.occupancy, s.financial, s.incident);
              const inside = s.occupancy === "DENTRO";
              const pending = s.financial === "PENDIENTE";
              const paid = s.financial === "PAGADO";
              const infoOpen = info?.stay.id === s.id;
              return (
                <tr key={s.id}>
                  <td>
                    <div className="cell-vehicle">
                      <span className="veh-icon" aria-hidden><Icon name={s.iconKey} size={21} /></span>
                      <span className="veh-name">{s.vehicleTypeName || "Vehículo"}</span>
                    </div>
                  </td>
                  <td>
                    <div className="mono cell-plate">{s.plate || "—"}</div>
                    <div className="muted">{s.ticket}</div>
                  </td>
                  <td>
                    <div>{formatDateTime(s.entryAt)}</div>
                    <div className="muted tabular">{formatDuration(elapsedSeconds(s.entryAt, s.exitAt))}</div>
                  </td>
                  <td>
                    <span className={`badge badge-${st.tone}`}>{st.label}</span>
                    {st.secondary.length > 0 && <div className="muted">{st.secondary.join(" · ")}</div>}
                  </td>
                  <td className="cell-info">
                    <button
                      className={`btn-icon ${infoOpen ? "is-on" : ""}`}
                      onClick={(e) => openInfo(s, e.currentTarget)}
                      aria-expanded={infoOpen}
                      aria-label={`Información completa de ${s.plate || s.ticket}`}
                      title="Ver información completa"
                    >
                      <InfoIcon size={17} />
                    </button>
                  </td>
                  <td className="cell-actions">
                    <div className="row-actions row-actions-center">
                      {inside && pending && (
                        <button className="btn-charge" onClick={() => setCharging(s)}>Cobrar</button>
                      )}
                      {inside && paid && (
                        <button className="btn-exit" onClick={() => setExiting(s)}>Registrar salida</button>
                      )}
                      {paid && (
                        <button className="btn-void" onClick={() => setVoiding(s)}
                                title="Anular el cobro y reabrir el registro">Anular</button>
                      )}
                      <button className="btn-ghost btn-sm" onClick={() => setEditing({ editing: s })}
                              disabled={!pending}
                              title={pending ? "Editar placa, tipo o tarifa" : "No editable: el cobro ya fue registrado"}>
                        Editar
                      </button>
                      <button className="btn-icon btn-print" onClick={() => setPrinting(s)}
                              aria-label={`Imprimir ticket de ${s.plate || s.ticket}`}
                              title="Imprimir ticket">
                        <PrinterIcon size={17} />
                      </button>
                    </div>
                  </td>
                </tr>
              );
            })}

            {items.length === 0 && !loading && (
              <tr>
                <td colSpan={6}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>🅿️</span>
                    <p className="empty-title">
                      {hasFilters ? "Ningún vehículo coincide con los filtros" : "Todavía no hay vehículos registrados"}
                    </p>
                    <p className="muted">
                      {hasFilters
                        ? "Prueba con otro criterio o limpia los filtros para ver todo el historial."
                        : "Registra el primer ingreso para empezar a controlar la permanencia."}
                    </p>
                    {hasFilters ? (
                      <button className="btn-ghost" onClick={resetFilters}>Limpiar filtros</button>
                    ) : (
                      <button className="btn-primary" onClick={() => setEditing({})}>+ Nuevo ingreso</button>
                    )}
                  </div>
                </td>
              </tr>
            )}

            {items.length === 0 && loading && (
              <tr>
                <td colSpan={6}>
                  <div className="skeleton-rows">
                    <span className="skeleton-line w70" />
                    <span className="skeleton-line w55" />
                    <span className="skeleton-line w40" />
                  </div>
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <footer className="pager">
        <span className="muted">{loading ? "Actualizando…" : range}</span>
        <div className="pager-actions">
          <button className="btn-ghost btn-sm" disabled={offset === 0}
                  onClick={() => setOffset(Math.max(0, offset - PAGE))}>← Anterior</button>
          <button className="btn-ghost btn-sm" disabled={offset + PAGE >= total}
                  onClick={() => setOffset(offset + PAGE)}>Siguiente →</button>
        </div>
      </footer>

      {info && (
        <InfoPopover
          stayId={info.stay.id}
          anchor={info.anchor}
          onClose={() => setInfo(null)}
          onPrint={printFromInfo}
        />
      )}

      {printing && (
        <PrintDialog stayId={printing.id} onClose={() => setPrinting(null)} onPrinted={load} />
      )}

      {editing && (
        <EntryDialog catalog={catalog} editing={editing.editing}
                     onClose={() => setEditing(null)} onSaved={load} />
      )}

      {charging && (
        <ChargeDialog stay={charging} onClose={() => setCharging(null)}
                      onChanged={() => afterCharge(charging)} />
      )}

      {voiding && (
        <VoidDialog stay={voiding} onClose={() => setVoiding(null)} onChanged={afterChange} />
      )}

      {exiting && (
        <div className="overlay" role="dialog" aria-modal="true" aria-label="Confirmar salida física">
          <div className="dialog exit-dialog" ref={exitRef} tabIndex={-1}>
            <h2>Registrar salida física</h2>
            <div className="exit-summary">
              <strong className="mono">{exiting.plate || "—"}</strong>
              <span className="muted">{exiting.vehicleTypeName} · {exiting.ticket}</span>
            </div>
            <p>
              Se guardará la hora de salida y el registro quedará finalizado.
              Esta acción no genera ningún cobro adicional.
            </p>
            <div className="actions">
              <button className="btn-ghost" onClick={() => setExiting(null)} disabled={busyExit}>Cancelar</button>
              <button className="btn-primary" onClick={confirmExit} disabled={busyExit}>
                {busyExit ? "Registrando…" : "Confirmar salida"}
              </button>
            </div>
          </div>
        </div>
      )}

      {notice && (
        <div className="toast" role="status">
          <span className="toast-mark" aria-hidden>✓</span>
          <span className="toast-text">{notice.text}</span>
          {notice.undo && (
            <button className="toast-action" onClick={() => startUndo(notice.undo!)}>Anular</button>
          )}
          <button className="toast-close" onClick={() => setNotice(null)} aria-label="Cerrar aviso">×</button>
        </div>
      )}
    </section>
  );
}