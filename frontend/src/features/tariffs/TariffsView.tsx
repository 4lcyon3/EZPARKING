import { useCallback, useEffect, useMemo, useState } from "react";
import {
  tariffApi, toAppError, tariffErrorText, tierSummary, UNITS, STATE_FILTERS,
  type DeleteInfo, type SchemeView,
} from "./api";
import { TariffEditor } from "./TariffEditor";
import { TariffGuide } from "./TariffGuide";
import { api, type VehicleType } from "../vehicles/api";
import "../vehicles/vehicles.css";
import "./tariffs.css";
import { useDialog } from "../../lib/useDialog";

type Editing = { scheme: SchemeView | null } | null;
type Deleting = { scheme: SchemeView; info: DeleteInfo | null } | null;

export function TariffsView() {
  const [items, setItems] = useState<SchemeView[]>([]);
  const [types, setTypes] = useState<VehicleType[]>([]);
  const [currency, setCurrency] = useState("PEN");
  const [digits, setDigits] = useState(2);

  const [infos, setInfos] = useState<Record<number, DeleteInfo>>({});

  const [query, setQuery] = useState("");
  const [typeFilter, setTypeFilter] = useState(0);
  const [unitFilter, setUnitFilter] = useState("");
  const [stateFilter, setStateFilter] = useState("active");

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [editing, setEditing] = useState<Editing>(null);
  const [deleting, setDeleting] = useState<Deleting>(null);
  const [guide, setGuide] = useState(false);
  const [busy, setBusy] = useState(false);

  const removeRef = useDialog<HTMLDivElement>({
    active: !!deleting,
    onEscape: busy ? undefined : () => setDeleting(null),
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [list, cat] = await Promise.all([tariffApi.list(), api.catalog()]);
      setItems(list);
      setTypes(cat.types);
      setCurrency(cat.currency);
      setDigits(cat.minorDigits);
      setError("");

      const pending = list.filter((s) => !s.active && !s.archived);
      const results = await Promise.all(pending.map(async (s) => {
        try {
          return [s.id, await tariffApi.deleteInfo(s.id)] as [number, DeleteInfo];
        } catch {
          return null;
        }
      }));
      const next: Record<number, DeleteInfo> = {};
      for (const r of results) if (r) next[r[0]] = r[1];
      setInfos(next);
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);
  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(""), 4200);
    return () => clearTimeout(id);
  }, [notice]);

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    return items.filter((s) => {
      if (q && !s.name.toLowerCase().includes(q)) return false;
      if (typeFilter === -1 ? s.vehicleTypeId !== 0 : typeFilter !== 0 && s.vehicleTypeId !== typeFilter) return false;
      if (unitFilter && s.unit !== unitFilter) return false;
      if (stateFilter === "active" && (!s.active || s.archived)) return false;
      if (stateFilter === "inactive" && (s.active || s.archived)) return false;
      if (stateFilter === "archived" && !s.archived) return false;
      return true;
    });
  }, [items, query, typeFilter, unitFilter, stateFilter]);

  const typeName = (id: number) => id === 0 ? "Todos los tipos" : types.find((t) => t.id === id)?.name ?? "—";
  const unitLabel = (u: string) => UNITS.find((x) => x.value === u)?.label ?? u;
  const hasFilters = query !== "" || typeFilter !== 0 || unitFilter !== "" || stateFilter !== "active";

  const counts = useMemo(() => ({
    active: items.filter((s) => s.active && !s.archived).length,
    inactive: items.filter((s) => !s.active && !s.archived).length,
    archived: items.filter((s) => s.archived).length,
  }), [items]);

  function resetFilters() {
    setQuery(""); setTypeFilter(0); setUnitFilter(""); setStateFilter("active");
  }

  async function toggle(s: SchemeView) {
    setBusy(true);
    try {
      await tariffApi.setActive(s.id, !s.active, "admin");
      setNotice(`${s.name} · ${s.active ? "desactivada" : "activada"}`);
      load();
    } catch (e) {
      setError(tariffErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  async function restore(s: SchemeView) {
    setBusy(true);
    try {
      await tariffApi.restore(s.id, "admin");
      setNotice(`${s.name} · restaurada como inactiva`);
      load();
    } catch (e) {
      setError(tariffErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  async function askDelete(s: SchemeView) {
    setDeleting({ scheme: s, info: infos[s.id] ?? null });
    try {
      const info = await tariffApi.deleteInfo(s.id);
      setInfos((prev) => ({ ...prev, [s.id]: info }));
      setDeleting((cur) => (cur && cur.scheme.id === s.id ? { scheme: s, info } : cur));
    } catch (e) {
      setError(tariffErrorText(toAppError(e)));
      setDeleting(null);
    }
  }

  async function confirmDelete(s: SchemeView) {
    setBusy(true);
    try {
      const info = await tariffApi.delete(s.id, "admin");
      setNotice(info.willDelete ? `${s.name} · eliminada` : `${s.name} · archivada`);
      setDeleting(null);
      load();
    } catch (e) {
      setError(tariffErrorText(toAppError(e)));
      setDeleting(null);
    } finally {
      setBusy(false);
    }
  }

  function duplicate(s: SchemeView) {
    setEditing({
      scheme: { ...s, id: 0, name: `${s.name} (copia)`, versionNum: 0, versionId: 0, archived: false },
    });
  }

  const dialogTitle = !deleting?.info
    ? "Comprobando"
    : deleting.info.mustDeactivate ? "Desactiva primero"
    : deleting.info.blocked ? "No se puede archivar"
    : deleting.info.willDelete ? "Eliminar tarifa"
    : "Archivar tarifa";

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Tarifas</h1>
          <span className="veh-count">{visible.length} de {items.length}</span>
        </div>
        <div className="row-actions">
          <button className="btn-help" onClick={() => setGuide(true)}
                  title="Cómo configurar una tarifa" aria-label="Ayuda sobre tarifas">?</button>
          <button className="btn-primary btn-new" onClick={() => setEditing({ scheme: null })}>
            <span aria-hidden className="plus">+</span> Nueva tarifa
          </button>
        </div>
      </div>

      <div className="tariff-stat-strip">
        <button className={`stat-pill is-active ${stateFilter === "active" ? "is-on" : ""}`}
                onClick={() => setStateFilter("active")}>
          <span className="stat-dot" aria-hidden /> Activas <b>{counts.active}</b>
        </button>
        <button className={`stat-pill is-inactive ${stateFilter === "inactive" ? "is-on" : ""}`}
                onClick={() => setStateFilter("inactive")}>
          <span className="stat-dot" aria-hidden /> Inactivas <b>{counts.inactive}</b>
        </button>
        <button className={`stat-pill is-archived ${stateFilter === "archived" ? "is-on" : ""}`}
                onClick={() => setStateFilter("archived")}>
          <span className="stat-dot" aria-hidden /> Archivadas <b>{counts.archived}</b>
        </button>
      </div>

      <div className="filters" role="search" aria-label="Filtros de tarifas">
        <div className="field field-search">
          <label htmlFor="tf-q">Buscar tarifa</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id="tf-q" value={query} placeholder="Nocturna, fin de semana…"
                   onChange={(e) => setQuery(e.target.value)} />
            {query && (
              <button className="input-clear" onClick={() => setQuery("")} aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field">
          <label htmlFor="tf-f-type">Tipo de vehículo</label>
          <select id="tf-f-type" value={typeFilter} onChange={(e) => setTypeFilter(Number(e.target.value))}>
            <option value={0}>Todos</option>
            <option value={-1}>Solo globales</option>
            {types.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="tf-f-unit">Unidad</label>
          <select id="tf-f-unit" value={unitFilter} onChange={(e) => setUnitFilter(e.target.value)}>
            <option value="">Todas</option>
            {UNITS.map((u) => <option key={u.value} value={u.value}>{u.label}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="tf-f-state">Estado</label>
          <select id="tf-f-state" value={stateFilter} onChange={(e) => setStateFilter(e.target.value)}>
            {STATE_FILTERS.map((s) => <option key={s.value} value={s.value}>{s.label}</option>)}
          </select>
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
              <th className="th-plain">Tarifa</th>
              <th className="th-plain">Tramos</th>
              <th className="th-plain">Versión</th>
              <th className="th-plain th-center">Estado</th>
              <th className="th-plain th-center">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {visible.map((s) => {
              const info = infos[s.id];
              const used = (info?.usageCount ?? 0) > 0;
              const showRemoval = !s.active && !s.archived;
              return (
                <tr key={s.id} className={s.active && !s.archived ? "" : "row-inactive"}>
                  <td>
                    <div className="tariff-name">{s.name}</div>
                    <div className="muted tariff-meta">
                      {typeName(s.vehicleTypeId)} · {unitLabel(s.unit)}
                      {s.allowsQuantity ? " · cantidad elegible" : ""}
                      {showRemoval && info ? (used ? ` · ${info.usageCount} registro(s)` : " · sin uso") : ""}
                    </div>
                  </td>
                  <td>
                    {s.tiers.length === 0 ? (
                      <span className="muted">Sin versión publicada</span>
                    ) : (
                      <ul className="tier-summary">
                        {s.tiers.map((t) => <li key={t.order}>{tierSummary(t, currency, digits)}</li>)}
                      </ul>
                    )}
                  </td>
                  <td><span className="tariff-version-num">v{s.versionNum || "—"}</span></td>
                  <td className="cell-center">
                    {s.archived ? (
                      <span className="badge badge-neutral">Archivada</span>
                    ) : (
                      <button className={`state-box ${s.active ? "is-on" : "is-off"}`}
                              onClick={() => toggle(s)} disabled={busy}
                              aria-pressed={s.active}
                              title={s.active ? "Activa · clic para desactivar" : "Inactiva · clic para activar"}>
                        <span aria-hidden>{s.active ? "✓" : "✕"}</span>
                      </button>
                    )}
                  </td>
                  <td className="cell-center">
                    <div className="row-actions row-actions-center tariff-actions">
                      {s.archived ? (
                        <button className="btn-act btn-restore" onClick={() => restore(s)} disabled={busy}>
                          Restaurar
                        </button>
                      ) : (
                        <>
                          <button className="btn-act btn-edit" onClick={() => setEditing({ scheme: s })}
                                  disabled={!s.active}
                                  title={s.active ? "Editar tramos" : "Activa la tarifa para editarla"}>Editar</button>
                          <button className="btn-act btn-duplicate" onClick={() => duplicate(s)}
                                  disabled={!s.active}
                                  title={s.active ? "Crear una copia" : "Activa la tarifa para duplicarla"}>Duplicar</button>
                          {showRemoval && (
                            <button className={`btn-act ${used ? "btn-archive" : "btn-delete"}`}
                                    onClick={() => askDelete(s)} disabled={!info || busy}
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
                <td colSpan={5}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>💲</span>
                    <p className="empty-title">
                      {hasFilters ? "Ninguna tarifa coincide con el filtro" : "Todavía no hay tarifas activas"}
                    </p>
                    <p className="muted">
                      {hasFilters
                        ? "Prueba con otro criterio o limpia los filtros."
                        : "Crea la primera desde una plantilla y ajústala a tu operación."}
                    </p>
                    {hasFilters ? (
                      <button className="btn-ghost" onClick={resetFilters}>Limpiar filtros</button>
                    ) : (
                      <button className="btn-primary" onClick={() => setEditing({ scheme: null })}>+ Nueva tarifa</button>
                    )}
                  </div>
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {editing && (
        <TariffEditor scheme={editing.scheme} onClose={() => setEditing(null)}
                      onSaved={(msg) => { setNotice(msg); load(); }} />
      )}

      {guide && <TariffGuide onClose={() => setGuide(false)} />}

      {deleting && (
        <div className="overlay" role="dialog" aria-modal="true" aria-label="Retirar tarifa">
          <div className="dialog tariff-confirm" ref={removeRef} tabIndex={-1}>
            <header className="tariff-head">
              <h2>{dialogTitle}</h2>
              <button className="dialog-close" onClick={() => setDeleting(null)} aria-label="Cerrar">×</button>
            </header>

            <div className="exit-summary">
              <strong>{deleting.scheme.name}</strong>
              <span className="muted">
                {typeName(deleting.scheme.vehicleTypeId)} · v{deleting.scheme.versionNum || "—"}
              </span>
            </div>

            {!deleting.info ? (
              <p className="muted">Comprobando el estado de la tarifa…</p>
            ) : deleting.info.mustDeactivate ? (
              <>
                <p className="muted">
                  La tarifa está <b>activa</b>. Desactívala primero con la casilla de Estado:
                  así dejas de ofrecerla en el ingreso antes de retirarla.
                </p>
                <div className="actions">
                  <button className="btn-primary" onClick={() => setDeleting(null)}>Entendido</button>
                </div>
              </>
            ) : deleting.info.blocked ? (
              <>
                <p className="muted">
                  Hay <b>{deleting.info.insideCount}</b> vehículo(s) dentro que entraron con esta
                  tarifa. Registra su salida o cobro antes de archivarla.
                </p>
                <div className="actions">
                  <button className="btn-primary" onClick={() => setDeleting(null)}>Entendido</button>
                </div>
              </>
            ) : deleting.info.willDelete ? (
              <>
                <p className="muted">
                  Esta tarifa <b>nunca se usó</b> en un vehículo. Se eliminarán el esquema y todas
                  sus versiones. La acción no se puede deshacer.
                </p>
                <div className="actions">
                  <button className="btn-ghost" onClick={() => setDeleting(null)} disabled={busy}>Cancelar</button>
                  <button className="btn-act btn-delete" disabled={busy}
                          onClick={() => confirmDelete(deleting.scheme)}>
                    {busy ? "Eliminando…" : "Eliminar definitivamente"}
                  </button>
                </div>
              </>
            ) : (
              <>
                <p className="muted">
                  Ya se usó en <b>{deleting.info.usageCount}</b> registro(s). No se borra:
                  se <b>archiva</b> y sale de esta lista. Tus reportes y cobros históricos
                  conservan la tarifa con la que se calculó cada importe. Podrás restaurarla
                  con el filtro «Archivadas».
                </p>
                <div className="actions">
                  <button className="btn-ghost" onClick={() => setDeleting(null)} disabled={busy}>Cancelar</button>
                  <button className="btn-act btn-archive" disabled={busy}
                          onClick={() => confirmDelete(deleting.scheme)}>
                    {busy ? "Archivando…" : "Archivar tarifa"}
                  </button>
                </div>
              </>
            )}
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