import { useCallback, useEffect, useMemo, useState } from "react";
import { blacklistApi, toAppError, type Entry } from "./api";
import { formatDateTime } from "../../lib/format";
import { useDialog } from "../../lib/useDialog";
import "../vehicles/vehicles.css";
import "./blacklist.css";

const PAGE = 25;

type Editing = Entry | null | "new";

export function BlacklistView() {
  const [items, setItems] = useState<Entry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [search, setSearch] = useState("");
  const [showActive, setShowActive] = useState(true);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [editing, setEditing] = useState<Editing>(null);
  const [confirming, setConfirming] = useState<Entry | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const page = await blacklistApi.list(showActive, search.trim(), PAGE, offset);
      setItems(page.items);
      setTotal(page.total);
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, [showActive, search, offset]);

  const removeRef = useDialog<HTMLDivElement>({
    active: !!confirming,
    onEscape: busy ? undefined : () => setConfirming(null),
  });

  useEffect(() => { const id = setTimeout(load, 200); return () => clearTimeout(id); }, [load]);
  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(""), 3200);
    return () => clearTimeout(id);
  }, [notice]);

  useEffect(() => {
    const openBlacklist = () => setEditing("new");
    window.addEventListener("ezparking:new-blacklist", openBlacklist);
    return () => window.removeEventListener("ezparking:new-blacklist", openBlacklist);
  }, []);

  const range = useMemo(() => {
    if (total === 0) return "Sin registros";
    return `${offset + 1}–${Math.min(offset + items.length, total)} de ${total}`;
  }, [offset, items.length, total]);

  async function save(plate: string, reason: string) {
    setBusy(true);
    try {
      if (editing && editing !== "new") {
        await blacklistApi.update({ plate, reason, operator: "admin" });
        setNotice(`Actualizada ${plate}`);
      } else {
        await blacklistApi.add({ plate, reason, operator: "admin" });
        setNotice(`Agregada ${plate}`);
      }
      setEditing(null);
      load();
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setBusy(false);
    }
  }

  async function removeEntry(entry: Entry) {
    setBusy(true);
    try {
      await blacklistApi.remove(entry.plate, "admin");
      setNotice(`Retirada ${entry.plate}`);
      setConfirming(null);
      load();
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Lista negra</h1>
          <span className="veh-count" aria-live="polite">{range}</span>
        </div>
        <button className="btn-primary btn-new" onClick={() => setEditing("new")}>
          <span aria-hidden className="plus">+</span> Agregar placa
        </button>
      </div>

      <div className="filters" role="search" aria-label="Filtros de lista negra">
        <div className="field field-search">
          <label htmlFor="bl-search">Buscar placa o motivo</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id="bl-search" value={search} placeholder="ABC-123 o robo"
                   onChange={(e) => { setSearch(e.target.value); setOffset(0); }} />
            {search && (
              <button className="input-clear" onClick={() => { setSearch(""); setOffset(0); }}
                      aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field field-toggle">
          <span className="field-label">Mostrar</span>
          <label className="switch">
            <input type="checkbox" checked={showActive}
                   onChange={(e) => { setShowActive(e.target.checked); setOffset(0); }} />
            <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
            <span className="switch-text">{showActive ? "Activas" : "Desactivadas"}</span>
          </label>
        </div>

        <button className="btn-ghost btn-reset"
                onClick={() => { setSearch(""); setShowActive(true); setOffset(0); }}
                disabled={search === "" && showActive}>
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
              <th className="th-plain">Placa</th>
              <th className="th-plain">Motivo</th>
              <th className="th-plain">Registrada</th>
              <th className="th-plain th-center">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {items.map((e) => (
              <tr key={e.id}>
                <td><div className="mono cell-plate">{e.plate}</div></td>
                <td>{e.reason}</td>
                <td>
                  <div>{formatDateTime(e.createdAt)}</div>
                  <div className="muted">{e.active ? "Activa" : "Desactivada"}</div>
                </td>
                <td className="cell-center">
                  <div className="row-actions row-actions-center">
                    <button className="btn-ghost btn-sm" onClick={() => setEditing(e)}>Editar</button>
                    <button className="btn-ghost btn-sm btn-danger-ghost"
                            onClick={() => setConfirming(e)}>Retirar</button>
                  </div>
                </td>
              </tr>
            ))}
            {items.length === 0 && !loading && (
              <tr>
                <td colSpan={4}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>⛔</span>
                    <p className="empty-title">
                      {search ? "Ningún registro coincide con la búsqueda"
                              : showActive ? "No hay placas activas" : "No hay placas desactivadas"}
                    </p>
                    <p className="muted">
                      {search
                        ? "Prueba con otra placa o motivo, o limpia el filtro."
                        : showActive
                          ? "Agrega una placa para advertir al trabajador cuando intente ingresar."
                          : "Las placas retiradas quedan aquí para mantener el historial."}
                    </p>
                    {!search && showActive && (
                      <button className="btn-primary" onClick={() => setEditing("new")}>+ Agregar placa</button>
                    )}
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

      {editing && (
        <EntryDialog existing={editing === "new" ? null : editing}
                     onClose={() => setEditing(null)} onSave={save} busy={busy} />
      )}

      {confirming && (
        <div className="overlay" role="dialog" aria-modal="true" aria-label="Retirar de la lista negra">
          <div className="dialog exit-dialog" ref={removeRef} tabIndex={-1}>
            <h2>Retirar de la lista negra</h2>
            <div className="exit-summary">
              <strong className="mono">{confirming.plate}</strong>
              <span className="muted">{confirming.reason}</span>
            </div>
            <p>
              El registro se desactivará pero <strong>se conservará</strong> en el historial.
              Se podrá reactivar en cualquier momento.
            </p>
            <div className="actions">
              <button className="btn-ghost" onClick={() => setConfirming(null)} disabled={busy}>Cancelar</button>
              <button className="btn-primary" onClick={() => removeEntry(confirming)} disabled={busy}>
                {busy ? "Procesando…" : "Retirar placa"}
              </button>
            </div>
          </div>
        </div>
      )}

      {notice && (
        <div className="toast" role="status">
          <span className="toast-mark" aria-hidden>✓</span>
          <span className="toast-text">{notice}</span>
          <button className="toast-close" onClick={() => setNotice("")} aria-label="Cerrar">×</button>
        </div>
      )}
    </section>
  );
}

type DialogProps = {
  existing: Entry | null;
  onClose: () => void;
  onSave: (plate: string, reason: string) => void;
  busy: boolean;
};

function EntryDialog({ existing, onClose, onSave, busy }: DialogProps) {
  const [plate, setPlate] = useState(existing?.plate ?? "");
  const [reason, setReason] = useState(existing?.reason ?? "");
  const canSave = plate.trim() !== "" && reason.trim() !== "" && !busy;

  const panelRef = useDialog<HTMLDivElement>({ onEscape: busy ? undefined : onClose });

  return (
    <div className="overlay" role="dialog" aria-modal="true"
         aria-label={existing ? "Editar placa" : "Agregar placa a la lista negra"}>
      <div className="dialog" ref={panelRef} tabIndex={-1}>
        <h2>{existing ? "Editar placa" : "Agregar placa a la lista negra"}</h2>
        <div className="field">
          <label htmlFor="bl-plate">Placa</label>
          <input id="bl-plate" autoFocus value={plate} disabled={!!existing}
                 onChange={(e) => setPlate(e.target.value.toUpperCase())}
                 placeholder="ABC-123" />
        </div>
        <div className="field">
          <label htmlFor="bl-reason">Motivo</label>
          <textarea id="bl-reason" rows={4} value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    placeholder="Explica por qué esta placa está restringida" />
        </div>
        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-primary" onClick={() => onSave(plate.trim(), reason.trim())}
                  disabled={!canSave}>
            {busy ? "Guardando…" : existing ? "Guardar cambios" : "Agregar placa"}
          </button>
        </div>
      </div>
    </div>
  );
}