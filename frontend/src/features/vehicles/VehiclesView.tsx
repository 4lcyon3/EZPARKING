import { useCallback, useEffect, useState } from "react";
import { api, toAppError, type Catalog, type Stay } from "./api";
import { EntryDialog } from "./EntryDialog";
import { resolveState } from "./state";
import { elapsedSeconds, formatDateTime, formatDuration } from "../../lib/format";
import "./vehicles.css";

const ICONS: Record<string, string> = { car: "🚗", suv: "🚙", motorcycle: "🏍️", bike: "🚲", truck: "🚚" };
const PAGE = 25;

export function VehiclesView() {
  const [catalog, setCatalog] = useState<Catalog | null>(null);
  const [items, setItems] = useState<Stay[]>([]);
  const [total, setTotal] = useState(0);
  const [plate, setPlate] = useState("");
  const [typeId, setTypeId] = useState(0);
  const [onlyInside, setOnlyInside] = useState(false);
  const [offset, setOffset] = useState(0);
  const [dialog, setDialog] = useState<{ editing?: Stay } | null>(null);
  const [error, setError] = useState("");
  const [, setTick] = useState(0);

  const [sortBy, setSortBy] = useState("ingreso");
  const [sortDesc, setSortDesc] = useState(true);

  function toggleSort(col: string) {
    if (sortBy === col) setSortDesc(!sortDesc);
    else { setSortBy(col); setSortDesc(false); }
    setOffset(0);
  }

  const load = useCallback(async () => {
    try {
      const page = await api.list({ plate, vehicleTypeId: typeId, onlyInside, limit: PAGE, offset, sortBy, sortDesc, financial: "" });
      setItems(page.items);
      setTotal(page.total);
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    }
  }, [plate, typeId, onlyInside, offset]);

    const loadCatalog = useCallback(async () => {
    try {
      setCatalog(await api.catalog());
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    }
  }, []);

  useEffect(() => { loadCatalog(); }, [loadCatalog]);

  useEffect(() => { api.catalog().then(setCatalog).catch((e) => setError(toAppError(e).message)); }, []);
  useEffect(() => { const id = setTimeout(load, 200); return () => clearTimeout(id); }, [load]);

  // Refresco del tiempo de permanencia sin volver a consultar al backend.
  useEffect(() => { const id = setInterval(() => setTick((n) => n + 1), 1000); return () => clearInterval(id); }, []);

   if (!catalog) {
    return (
      <section>
        <h1 style={{ fontSize: 20, margin: "0 0 var(--s4)" }}>Vehículos</h1>
        {error ? (
          <div className="alert alert-error">
            <p>No se pudo cargar el catálogo: {error}</p>
            <button className="btn-ghost" onClick={loadCatalog}>Reintentar</button>
          </div>
        ) : (
          <p className="muted">Cargando catálogo…</p>
        )}
      </section>
    );
  }

  return (
    <section>
      <header className="toolbar">
        <h1>Vehículos</h1>
        <input placeholder="Buscar placa…" value={plate} onChange={(e) => { setPlate(e.target.value); setOffset(0); }} />
        <select value={typeId} onChange={(e) => { setTypeId(Number(e.target.value)); setOffset(0); }}>
          <option value={0}>Todos los tipos</option>
          {catalog.types.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
        </select>
        <label className="check">
          <input type="checkbox" checked={onlyInside} onChange={(e) => { setOnlyInside(e.target.checked); setOffset(0); }} />
          Solo dentro
        </label>
        <button className="btn-primary" onClick={() => setDialog({})}>+ Nuevo ingreso</button>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <table className="grid">
        <thead>
          <tr>
            {[["tipo", "Vehículo"], ["placa", "Placa"], ["ingreso", "Ingreso"], ["estado", "Estado"]].map(([k, label]) => (
              <th key={k} onClick={() => toggleSort(k)} style={{ cursor: "pointer" }}>
                {label} {sortBy === k ? (sortDesc ? "▾" : "▴") : ""}
              </th>
            ))}
            <th>Acciones</th>
          </tr>
        </thead>
        <tbody>
          {items.map((s) => {
            const st = resolveState(s.occupancy, s.financial, s.incident);
            return (
              <tr key={s.id}>
                <td>
                  <span className="veh">{ICONS[s.iconKey] ?? "🚘"}</span>
                  <span className="muted"> {s.vehicleTypeName}</span>
                </td>
                <td className="mono">{s.plate || "—"}</td>
                <td>
                  {formatDateTime(s.entryAt)}
                  <div className="muted">{formatDuration(elapsedSeconds(s.entryAt, s.exitAt))}</div>
                </td>
                <td>
                  <span className={`badge badge-${st.tone}`}>{st.label}</span>
                  {st.secondary.length > 0 && <div className="muted">{st.secondary.join(" · ")}</div>}
                </td>
                <td>
                  <button className="btn-ghost" onClick={() => setDialog({ editing: s })}
                          disabled={s.financial !== "PENDIENTE"}>Editar</button>
                </td>
              </tr>
            );
          })}
          {items.length === 0 && <tr><td colSpan={5} className="muted">Sin registros para este filtro.</td></tr>}
        </tbody>
      </table>

      <footer className="pager">
        <span className="muted">{total} registros</span>
        <button className="btn-ghost" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - PAGE))}>Anterior</button>
        <button className="btn-ghost" disabled={offset + PAGE >= total} onClick={() => setOffset(offset + PAGE)}>Siguiente</button>
      </footer>

      {dialog && (
        <EntryDialog catalog={catalog} editing={dialog.editing} onClose={() => setDialog(null)} onSaved={load} />
      )}
    </section>
  );
}