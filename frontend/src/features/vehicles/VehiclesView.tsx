import { useCallback, useEffect, useMemo, useState } from "react";
import { api, toAppError, type Catalog, type Stay } from "./api";
import { EntryDialog } from "./EntryDialog";
import { resolveState } from "./state";
import { elapsedSeconds, formatDateTime, formatDuration } from "../../lib/format";
import "./vehicles.css";

const ICONS: Record<string, string> = {
  car: "🚗", suv: "🚙", motorcycle: "🏍️", bike: "🚲", truck: "🚚",
};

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
  { value: "ANULADO", label: "Anulado" },
];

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

  const [dialog, setDialog] = useState<{ editing?: Stay } | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [, setTick] = useState(0);

  const loadCatalog = useCallback(async () => {
    try {
      setCatalog(await api.catalog());
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    }
  }, []);

  // Toda variable que afecte la consulta debe estar en las dependencias:
  // si falta una, cambiarla no dispara una nueva consulta y la tabla no reacciona.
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

  const hasFilters = plate !== "" || typeId !== 0 || financial !== "" || onlyInside;

  const range = useMemo(() => {
    if (total === 0) return "Sin resultados";
    const from = offset + 1;
    const to = Math.min(offset + items.length, total);
    return `${from}–${to} de ${total}`;
  }, [offset, items.length, total]);

  function toggleSort(col: string) {
    if (sortBy === col) setSortDesc((d) => !d);
    else { setSortBy(col); setSortDesc(false); }
    setOffset(0);
  }

  function resetFilters() {
    setPlate(""); setTypeId(0); setFinancial(""); setOnlyInside(false); setOffset(0);
  }

  if (!catalog) {
    return (
      <section className="veh">
        <div className="veh-head">
          <div className="veh-title"><h1>Vehículos</h1></div>
        </div>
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
        <button className="btn-primary btn-new" onClick={() => setDialog({})}>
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
            <input
              id="f-plate" value={plate} placeholder="ABC-123"
              onChange={(e) => { setPlate(e.target.value.toUpperCase()); setOffset(0); }}
            />
            {plate && (
              <button className="input-clear" onClick={() => { setPlate(""); setOffset(0); }}
                      aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field">
          <label htmlFor="f-type">Tipo de vehículo</label>
          <select id="f-type" value={typeId}
                  onChange={(e) => { setTypeId(Number(e.target.value)); setOffset(0); }}>
            <option value={0}>Todos los tipos</option>
            {catalog.types.map((t) => (
              <option key={t.id} value={t.id}>{t.name}</option>
            ))}
          </select>
        </div>

        <div className="field">
          <label htmlFor="f-fin">Estado de pago</label>
          <select id="f-fin" value={financial}
                  onChange={(e) => { setFinancial(e.target.value); setOffset(0); }}>
            {FINANCIAL_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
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
                  <th key={c.key}
                      aria-sort={active ? (sortDesc ? "descending" : "ascending") : "none"}>
                    <button className={`th-sort ${active ? "is-active" : ""}`}
                            onClick={() => toggleSort(c.key)}
                            title={`Ordenar por ${c.label.toLowerCase()}`}>
                      {c.label}
                      <span className="sort-mark" aria-hidden>
                        {active ? (sortDesc ? "▾" : "▴") : "↕"}
                      </span>
                    </button>
                  </th>
                );
              })}
              <th className="th-actions">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {items.map((s) => {
              const st = resolveState(s.occupancy, s.financial, s.incident);
              const pending = s.financial === "PENDIENTE";
              return (
                <tr key={s.id}>
                  <td>
                    <div className="cell-vehicle">
                      <span className="veh-icon" aria-hidden>{ICONS[s.iconKey] ?? "🚘"}</span>
                      <span className="veh-name">{s.vehicleTypeName || "Vehículo"}</span>
                    </div>
                  </td>
                  <td>
                    <div className="mono cell-plate">{s.plate || "—"}</div>
                    <div className="muted">{s.ticket}</div>
                  </td>
                  <td>
                    <div>{formatDateTime(s.entryAt)}</div>
                    <div className="muted tabular">
                      {formatDuration(elapsedSeconds(s.entryAt, s.exitAt))}
                    </div>
                  </td>
                  <td>
                    <span className={`badge badge-${st.tone}`}>{st.label}</span>
                    {st.secondary.length > 0 && (
                      <div className="muted">{st.secondary.join(" · ")}</div>
                    )}
                  </td>
                  <td className="cell-actions">
                    <button className="btn-ghost btn-sm"
                            onClick={() => setDialog({ editing: s })}
                            disabled={!pending}
                            title={pending ? "Editar placa, tipo o tarifa" : "No editable: el cobro ya fue registrado"}>
                      Editar
                    </button>
                  </td>
                </tr>
              );
            })}

            {items.length === 0 && !loading && (
              <tr>
                <td colSpan={5}>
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
                      <button className="btn-primary" onClick={() => setDialog({})}>+ Nuevo ingreso</button>
                    )}
                  </div>
                </td>
              </tr>
            )}

            {items.length === 0 && loading && (
              <tr>
                <td colSpan={5}>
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

      {dialog && (
        <EntryDialog catalog={catalog} editing={dialog.editing}
                     onClose={() => setDialog(null)} onSaved={load} />
      )}
    </section>
  );
}