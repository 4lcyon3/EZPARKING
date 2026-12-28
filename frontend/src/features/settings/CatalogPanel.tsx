import { useCallback, useEffect, useMemo, useState } from "react";
import {
  settingsApi, settingsErrorText, toAppError, fromMinor, toMinor, STATE_FILTERS,
  type CatalogKind, type RemovalInfo, type Row,
} from "./api";
import { Icon, iconLabel } from "../../components/Icon";
import { formatMoney } from "../../lib/format";
import { useDialog } from "../../lib/useDialog";
import "./settings.css";

type Field = "icon" | "plate" | "description" | "money";

type Props = {
  kind: CatalogKind;
  title: string;
  hint: string;
  fields: Field[];
  icons: string[];
  currency: string;
  digits: number;
  onNotice: (msg: string) => void;
};

type Removing = { row: Row; info: RemovalInfo | null } | null;

export function CatalogPanel({ kind, title, hint, fields, icons, currency, digits, onNotice }: Props) {
  const [rows, setRows] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [stateFilter, setStateFilter] = useState("active");
  const [editing, setEditing] = useState<Row | null>(null);
  const [removing, setRemoving] = useState<Removing>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setRows(await settingsApi.catalog(kind));
      setError("");
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, [kind]);

  const removeRef = useDialog<HTMLDivElement>({
    active: !!removing,
    onEscape: busy ? undefined : () => setRemoving(null),
  });

  useEffect(() => { load(); }, [load]);

  const counts = useMemo(() => ({
    active: rows.filter((r) => r.active && !r.archived).length,
    inactive: rows.filter((r) => !r.active && !r.archived).length,
    archived: rows.filter((r) => r.archived).length,
  }), [rows]);

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows.filter((r) => {
      if (q && !r.name.toLowerCase().includes(q)) return false;
      if (stateFilter === "active" && (!r.active || r.archived)) return false;
      if (stateFilter === "inactive" && (r.active || r.archived)) return false;
      if (stateFilter === "archived" && !r.archived) return false;
      return true;
    });
  }, [rows, query, stateFilter]);

  const hasFilters = query !== "" || stateFilter !== "active";

  async function toggle(r: Row) {
    setBusy(true);
    try {
      await settingsApi.setCatalogActive(kind, r.id, !r.active);
      onNotice(`${r.name} · ${r.active ? "desactivado" : "activado"}`);
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  async function save(r: Row) {
    setBusy(true);
    try {
      await settingsApi.saveCatalog(kind, r);
      onNotice(`${r.name} · guardado`);
      setEditing(null);
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  async function askRemove(r: Row) {
    setRemoving({ row: r, info: null });
    try {
      const info = await settingsApi.removalInfo(kind, r.id);
      setRemoving((cur) => (cur && cur.row.id === r.id ? { row: r, info } : cur));
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
      setRemoving(null);
    }
  }

  async function confirmRemove(r: Row) {
    setBusy(true);
    try {
      const info = await settingsApi.removeCatalog(kind, r.id);
      onNotice(info.willDelete ? `${r.name} · eliminado` : `${r.name} · archivado`);
      setRemoving(null);
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
      setRemoving(null);
    } finally {
      setBusy(false);
    }
  }

  async function restore(r: Row) {
    setBusy(true);
    try {
      await settingsApi.restoreCatalog(kind, r.id);
      onNotice(`${r.name} · restaurado como inactivo`);
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  function blank(): Row {
    return {
      id: 0, name: "", iconKey: icons[0] ?? "car", requiresPlate: true,
      description: "", amountMinor: 0, active: true, archived: false,
      usageCount: 0, insideCount: 0,
    };
  }

  const columns = 3 + (fields.includes("money") ? 1 : 0) + (fields.includes("description") ? 1 : 0)
    + (fields.includes("plate") ? 1 : 0) + 1;

  const removalTitle = !removing?.info
    ? "Comprobando"
    : removing.info.mustDeactivate ? "Desactiva primero"
    : removing.info.blocked ? "No se puede archivar"
    : removing.info.willDelete ? "Eliminar registro"
    : "Archivar registro";

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>{title}</h2>
          <p className="muted">{hint}</p>
        </div>
        <button className="btn-primary btn-new" onClick={() => setEditing(blank())}>
          <span aria-hidden className="plus">+</span> Agregar
        </button>
      </header>

      <div className="tariff-stat-strip">
        <button className={`stat-pill is-active ${stateFilter === "active" ? "is-on" : ""}`}
                onClick={() => setStateFilter("active")}>
          <span className="stat-dot" aria-hidden /> Activos <b>{counts.active}</b>
        </button>
        <button className={`stat-pill is-inactive ${stateFilter === "inactive" ? "is-on" : ""}`}
                onClick={() => setStateFilter("inactive")}>
          <span className="stat-dot" aria-hidden /> Inactivos <b>{counts.inactive}</b>
        </button>
        <button className={`stat-pill is-archived ${stateFilter === "archived" ? "is-on" : ""}`}
                onClick={() => setStateFilter("archived")}>
          <span className="stat-dot" aria-hidden /> Archivados <b>{counts.archived}</b>
        </button>
      </div>

      <div className="filters">
        <div className="field field-search">
          <label htmlFor={`cat-q-${kind}`}>Buscar</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id={`cat-q-${kind}`} value={query} placeholder={title.toLowerCase()}
                   onChange={(e) => setQuery(e.target.value)} />
            {query && (
              <button className="input-clear" onClick={() => setQuery("")} aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>
        <div className="field">
          <label htmlFor={`cat-st-${kind}`}>Estado</label>
          <select id={`cat-st-${kind}`} value={stateFilter} onChange={(e) => setStateFilter(e.target.value)}>
            {STATE_FILTERS.map((s) => <option key={s.value} value={s.value}>{s.label}</option>)}
          </select>
        </div>
        <button className="btn-ghost btn-reset" disabled={!hasFilters}
                onClick={() => { setQuery(""); setStateFilter("active"); }}>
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
              <th className="th-plain">Nombre</th>
              {fields.includes("money") && <th className="th-plain th-right">Importe</th>}
              {fields.includes("description") && <th className="th-plain">Descripción</th>}
              {fields.includes("plate") && <th className="th-plain">Placa</th>}
              <th className="th-plain">Uso</th>
              <th className="th-plain th-center">Estado</th>
              <th className="th-plain th-center">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {visible.map((r) => {
              const used = r.usageCount > 0;
              const canRemove = !r.active && !r.archived;
              return (
                <tr key={r.id} className={r.active && !r.archived ? "" : "row-inactive"}>
                  <td>
                    <div className="cfg-name">
                      {fields.includes("icon") && (
                        <span className="cfg-glyph-lg">
                          <Icon name={r.iconKey} size={26} title={iconLabel(r.iconKey)} />
                        </span>
                      )}
                      <div>
                        <div className="tariff-name">{r.name}</div>
                        {fields.includes("icon") && (
                          <div className="muted">{iconLabel(r.iconKey)}</div>
                        )}
                      </div>
                    </div>
                  </td>
                  {fields.includes("money") && (
                    <td className="th-right">
                      <strong className="tabular">{formatMoney(r.amountMinor, currency, digits)}</strong>
                    </td>
                  )}
                  {fields.includes("description") && <td className="muted">{r.description || "—"}</td>}
                  {fields.includes("plate") && (
                    <td className="muted">{r.requiresPlate ? "Obligatoria" : "Opcional"}</td>
                  )}
                  <td className="muted">{used ? `${r.usageCount} registro(s)` : "sin uso"}</td>
                  <td className="cell-center">
                    {r.archived ? (
                      <span className="badge badge-neutral">Archivado</span>
                    ) : (
                      <button className={`state-box ${r.active ? "is-on" : "is-off"}`}
                              onClick={() => toggle(r)} disabled={busy} aria-pressed={r.active}
                              title={r.active ? "Activo · clic para desactivar" : "Inactivo · clic para activar"}>
                        <span aria-hidden>{r.active ? "✓" : "✕"}</span>
                      </button>
                    )}
                  </td>
                  <td className="cell-center">
                    <div className="row-actions row-actions-center tariff-actions">
                      {r.archived ? (
                        <button className="btn-act btn-restore" onClick={() => restore(r)} disabled={busy}>
                          Restaurar
                        </button>
                      ) : (
                        <>
                          <button className="btn-act btn-edit" onClick={() => setEditing(r)}
                                  disabled={!r.active}
                                  title={r.active ? "Editar" : "Actívalo para editarlo"}>Editar</button>
                          {canRemove && (
                            <button className={`btn-act ${used ? "btn-archive" : "btn-delete"}`}
                                    onClick={() => askRemove(r)} disabled={busy}
                                    title={used
                                      ? "Tiene historial: se archiva y conserva para los reportes"
                                      : "Nunca se usó: se elimina definitivamente"}>
                              {used ? "Archivar" : "Eliminar"}
                            </button>
                          )}
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              );
            })}
            {visible.length === 0 && !loading && (
              <tr>
                <td colSpan={columns}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>🗂</span>
                    <p className="empty-title">
                      {hasFilters ? "Ningún registro coincide con el filtro" : "Sin registros activos"}
                    </p>
                    <p className="muted">
                      {hasFilters
                        ? "Prueba con otro criterio o limpia los filtros."
                        : "Agrega el primero para poder usarlo en la operación."}
                    </p>
                    {hasFilters ? (
                      <button className="btn-ghost" onClick={() => { setQuery(""); setStateFilter("active"); }}>
                        Limpiar filtros
                      </button>
                    ) : (
                      <button className="btn-primary" onClick={() => setEditing(blank())}>+ Agregar</button>
                    )}
                  </div>
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <p className="cfg-note muted">
        Un registro activo no se retira: primero se desactiva con la casilla. Sin uso se elimina
        definitivamente; con historial se archiva y sale de esta lista, conservando los reportes
        y cobros ya registrados. Lo archivado puede restaurarse.
      </p>

      {editing && (
        <RowDialog row={editing} fields={fields} icons={icons} currency={currency} digits={digits}
                   busy={busy} onClose={() => setEditing(null)} onSave={save} />
      )}

      {removing && (
        <div className="overlay" role="dialog" aria-modal="true" aria-label="Retirar registro">
          <div className="dialog tariff-confirm" ref={removeRef} tabIndex={-1}>
            <header className="tariff-head">
              <h2>{removalTitle}</h2>
              <button className="dialog-close" onClick={() => setRemoving(null)} aria-label="Cerrar">×</button>
            </header>

            <div className="exit-summary">
              <strong>{removing.row.name}</strong>
              <span className="muted">{title}</span>
            </div>

            {!removing.info ? (
              <p className="muted">Comprobando el historial del registro…</p>
            ) : removing.info.mustDeactivate ? (
              <>
                <p className="muted">
                  Está <b>activo</b>. Desactívalo primero con la casilla de Estado para dejar de
                  ofrecerlo en la operación.
                </p>
                <div className="actions">
                  <button className="btn-primary" onClick={() => setRemoving(null)}>Entendido</button>
                </div>
              </>
            ) : removing.info.blocked ? (
              <>
                <p className="muted">
                  Hay <b>{removing.info.insideCount}</b> vehículo(s) dentro registrados con este tipo.
                  Registra su salida o cobro antes de archivarlo.
                </p>
                <div className="actions">
                  <button className="btn-primary" onClick={() => setRemoving(null)}>Entendido</button>
                </div>
              </>
            ) : removing.info.willDelete ? (
              <>
                <p className="muted">
                  Nunca se usó. Se eliminará definitivamente. La acción no se puede deshacer.
                </p>
                <div className="actions">
                  <button className="btn-ghost" onClick={() => setRemoving(null)} disabled={busy}>Cancelar</button>
                  <button className="btn-act btn-delete" disabled={busy}
                          onClick={() => confirmRemove(removing.row)}>
                    {busy ? "Eliminando…" : "Eliminar definitivamente"}
                  </button>
                </div>
              </>
            ) : (
              <>
                <p className="muted">
                  Ya se usó en <b>{removing.info.usageCount}</b> registro(s). No se borra: se
                  <b> archiva</b> y sale de esta lista. Los reportes históricos conservan el dato
                  con el que se calculó cada importe.
                </p>
                <div className="actions">
                  <button className="btn-ghost" onClick={() => setRemoving(null)} disabled={busy}>Cancelar</button>
                  <button className="btn-act btn-archive" disabled={busy}
                          onClick={() => confirmRemove(removing.row)}>
                    {busy ? "Archivando…" : "Archivar"}
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

type DialogProps = {
  row: Row; fields: Field[]; icons: string[]; currency: string; digits: number;
  busy: boolean; onClose: () => void; onSave: (r: Row) => void;
};

function RowDialog({ row, fields, icons, currency, digits, busy, onClose, onSave }: DialogProps) {
  const [draft, setDraft] = useState<Row>(row);
  const [amount, setAmount] = useState(fromMinor(row.amountMinor, digits));

  const panelRef = useDialog<HTMLDivElement>({ onEscape: busy ? undefined : onClose });

  const step = digits === 0 ? "1" : digits === 3 ? "0.001" : "0.01";
  const canSave = draft.name.trim() !== "" && !busy;

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Editar registro">
      <div className="dialog cfg-dialog" ref={panelRef} tabIndex={-1}>
        <header className="tariff-head">
          <h2>{draft.id === 0 ? "Nuevo registro" : "Editar registro"}</h2>
          <button className="dialog-close" onClick={onClose} disabled={busy} aria-label="Cerrar">×</button>
        </header>

        <div className="field">
          <label htmlFor="cfg-name">Nombre</label>
          <input id="cfg-name" autoFocus value={draft.name}
                 onChange={(e) => setDraft({ ...draft, name: e.target.value })} />
        </div>

        {fields.includes("icon") && (
          <div className="field">
            <span className="field-label">Icono · {iconLabel(draft.iconKey)}</span>
            <div className="icon-picker" role="group" aria-label="Elegir icono">
              {icons.map((k) => (
                <button key={k} className={`icon-pick ${draft.iconKey === k ? "is-on" : ""}`}
                        onClick={() => setDraft({ ...draft, iconKey: k })}
                        title={iconLabel(k)} aria-label={iconLabel(k)} aria-pressed={draft.iconKey === k}>
                  <Icon name={k} size={30} />
                </button>
              ))}
            </div>
          </div>
        )}

        {fields.includes("plate") && (
          <label className="switch">
            <input type="checkbox" checked={draft.requiresPlate}
                   onChange={(e) => setDraft({ ...draft, requiresPlate: e.target.checked })} />
            <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
            <span className="switch-text">Requiere placa para ingresar</span>
          </label>
        )}

        {fields.includes("money") && (
          <div className="field">
            <label htmlFor="cfg-amount">Importe ({currency})</label>
            <input id="cfg-amount" type="number" min={0} step={step} value={amount}
                   onChange={(e) => setAmount(e.target.value)} />
          </div>
        )}

        {fields.includes("description") && (
          <div className="field">
            <label htmlFor="cfg-desc">Descripción</label>
            <textarea id="cfg-desc" rows={3} value={draft.description}
                      onChange={(e) => setDraft({ ...draft, description: e.target.value })} />
          </div>
        )}

        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-primary" disabled={!canSave}
                  onClick={() => onSave({
                    ...draft,
                    name: draft.name.trim(),
                    amountMinor: fields.includes("money") ? toMinor(amount, digits) : draft.amountMinor,
                  })}>
            {busy ? "Guardando…" : "Guardar"}
          </button>
        </div>
      </div>
    </div>
  );
}