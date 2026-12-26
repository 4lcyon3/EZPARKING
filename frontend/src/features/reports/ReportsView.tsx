import { useCallback, useEffect, useMemo, useState } from "react";
import {
  reportApi, toAppError, toISO, kindLabel, kindTone,
  RANGES, KINDS, FORMATS,
  type Balance, type ExportFormat, type ExportResult, type Filter,
  type Movement, type MovementKind, type RangeMode,
} from "./api";
import { billingApi, type Method } from "../billing/api";
import { expenseApi, type Category } from "../expenses/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import "../vehicles/vehicles.css";
import "./reports.css";

const PAGE = 25;

export function ReportsView() {
  const [mode, setMode] = useState<RangeMode>("today");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [kind, setKind] = useState<MovementKind>("");
  const [methodId, setMethodId] = useState(0);
  const [categoryId, setCategoryId] = useState(0);
  const [query, setQuery] = useState("");
  const [includeVoided, setIncludeVoided] = useState(false);
  const [offset, setOffset] = useState(0);

  const [methods, setMethods] = useState<Method[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [balance, setBalance] = useState<Balance | null>(null);
  const [items, setItems] = useState<Movement[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [exporting, setExporting] = useState<ExportFormat | null>(null);
  const [exported, setExported] = useState<ExportResult | null>(null);
  const [folder, setFolder] = useState("");
  const [openingFolder, setOpeningFolder] = useState(false);
  const [openingFile, setOpeningFile] = useState(false);
  const [copied, setCopied] = useState(false);
  const [notice, setNotice] = useState("");

  const customReady = mode !== "custom" || (fromDate !== "" && toDate !== "");

  const rangePart = useMemo(() => ({
    rangeCode: mode === "custom" ? "" : mode,
    from: mode === "custom" ? toISO(fromDate) : "",
    to: mode === "custom" ? toISO(toDate, true) : "",
  }), [mode, fromDate, toDate]);

  const detailFilter: Filter = useMemo(() => ({
    ...rangePart, kind, methodId, categoryId,
    query: query.trim(), includeVoided, limit: PAGE, offset,
  }), [rangePart, kind, methodId, categoryId, query, includeVoided, offset]);

  // El archivo oficial siempre cubre el periodo completo y excluye anulados:
  // así la columna de importes suma exactamente la utilidad del balance.
  const exportFilter: Filter = useMemo(() => ({
    ...rangePart, kind: "", methodId: 0, categoryId: 0,
    query: "", includeVoided: false, limit: 0, offset: 0,
  }), [rangePart]);

  const load = useCallback(async () => {
    if (!customReady) return;
    setLoading(true);
    try {
      const [b, page] = await Promise.all([
        reportApi.balance(detailFilter),
        reportApi.movements(detailFilter),
      ]);
      setBalance(b);
      setItems(page.items);
      setTotal(page.total);
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, [detailFilter, customReady]);

  useEffect(() => {
    (async () => {
      try {
        const [cat, cats] = await Promise.all([billingApi.catalog(), expenseApi.categories()]);
        setMethods(cat.methods);
        setCategories(cats);
      } catch (e) {
        setError(toAppError(e).message);
      }
    })();
    // La carpeta de destino se lee aparte: si falla, los reportes siguen
    // funcionando y el bloque de destino simplemente no muestra la ruta.
    reportApi.folder().then(setFolder).catch(() => setFolder(""));
  }, []);

  useEffect(() => { const id = setTimeout(load, 220); return () => clearTimeout(id); }, [load]);

  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(""), 4000);
    return () => clearTimeout(id);
  }, [notice]);

  useEffect(() => {
    if (!copied) return;
    const id = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(id);
  }, [copied]);

  // El filtro de método solo aplica a cobros; el de categoría solo a egresos.
  const methodEnabled = kind !== "EGRESO";
  const categoryEnabled = kind === "" || kind === "EGRESO";
  useEffect(() => { if (!methodEnabled) setMethodId(0); }, [methodEnabled]);
  useEffect(() => { if (!categoryEnabled) setCategoryId(0); }, [categoryEnabled]);

  const digits = balance?.minorDigits ?? 2;
  const currency = balance?.currency ?? "PEN";
  const money = (v: number) => formatMoney(v, currency, digits);

  const range = useMemo(() => {
    if (total === 0) return "Sin movimientos";
    return `${offset + 1}–${Math.min(offset + items.length, total)} de ${total}`;
  }, [offset, items.length, total]);

  async function doExport(format: ExportFormat) {
    setExporting(format);
    setExported(null);
    try {
      const res = await reportApi.export(exportFilter, format);
      setExported(res);
      setNotice(`${res.filename} · ${res.rows} movimientos`);
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setExporting(null);
    }
  }

  async function openFile() {
    if (!exported || openingFile) return;
    setOpeningFile(true);
    try {
      await reportApi.open(exported.path);
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setOpeningFile(false);
    }
  }

  async function openFolder() {
    if (openingFolder) return;
    setOpeningFolder(true);
    try {
      await reportApi.openFolder();
      setNotice("Carpeta de reportes abierta");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setOpeningFolder(false);
    }
  }

  async function copyPath(path: string) {
    try {
      await navigator.clipboard.writeText(path);
      setCopied(true);
    } catch {
      setNotice("No se pudo copiar. Selecciona la ruta y cópiala a mano.");
    }
  }

  function resetDetail() {
    setKind(""); setMethodId(0); setCategoryId(0);
    setQuery(""); setIncludeVoided(false); setOffset(0);
  }

  const detailFiltered = kind !== "" || methodId !== 0 || categoryId !== 0 || query !== "" || includeVoided;

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Reportes</h1>
          <span className="veh-count" aria-live="polite">{range}</span>
        </div>
        <button className="btn-ghost btn-sm" onClick={load} disabled={loading || !customReady}>
          {loading ? "Actualizando…" : "Actualizar"}
        </button>
      </div>

      <div className="range-bar" role="group" aria-label="Rango del reporte">
        {RANGES.map((r) => (
          <button key={r.code} className={`range-chip ${mode === r.code ? "is-on" : ""}`}
                  onClick={() => { setMode(r.code); setOffset(0); setExported(null); }}
                  aria-pressed={mode === r.code}>
            {r.label}
          </button>
        ))}
        {mode === "custom" && (
          <div className="custom-range">
            <input type="date" value={fromDate} aria-label="Desde"
                   onChange={(e) => { setFromDate(e.target.value); setOffset(0); }} />
            <span className="muted">→</span>
            <input type="date" value={toDate} aria-label="Hasta"
                   onChange={(e) => { setToDate(e.target.value); setOffset(0); }} />
          </div>
        )}
      </div>

      {!customReady && (
        <div className="alert alert-warn">
          <p>Elige la fecha inicial y la final para generar el reporte.</p>
        </div>
      )}

      {error && (
        <div className="alert alert-error">
          <p>{error}</p>
          <button className="btn-ghost" onClick={load}>Reintentar</button>
        </div>
      )}

      {balance && (
        <article className="balance-card">
          <header className="balance-head">
            <h2>Balance del periodo</h2>
            <span className="muted">
              {formatDateTime(balance.from)} → {formatDateTime(balance.to)}
            </span>
          </header>

          <div className="balance-flow">
            <Line label="Ingresos brutos" value={money(balance.grossMinor)}
                  hint={`${balance.chargesCount} cobros`} />
            <Line label="Anulaciones" value={`− ${money(balance.reversalsMinor)}`}
                  hint={`${balance.reversalsCount} anulaciones`} tone="negative" />
            <Line label="Ingresos netos" value={money(balance.netMinor)} strong />
            <Line label="Egresos" value={`− ${money(balance.expensesMinor)}`}
                  hint={`${balance.expensesCount} gastos`} tone="negative" />
            <div className={`balance-profit ${balance.profitMinor < 0 ? "is-loss" : ""}`}>
              <span className="balance-profit-label">Utilidad del periodo</span>
              <strong className="balance-profit-value tabular">{money(balance.profitMinor)}</strong>
              <span className="muted">ingresos netos − egresos</span>
            </div>
          </div>

          <p className="balance-note muted">
            Penalidades cobradas: <b>{money(balance.penaltiesMinor)}</b> — ya están incluidas en los
            ingresos brutos, no se suman aparte. El balance cubre el periodo completo y no cambia
            con los filtros del detalle.
          </p>
        </article>
      )}

      <div className="export-bar">
        <div className="export-info">
          <strong>Exportar el periodo completo</strong>
          <span className="muted">
            Incluye todos los movimientos activos del rango, sin los filtros de pantalla,
            para que el archivo cuadre con el balance.
          </span>
        </div>
        <div className="export-actions">
          {FORMATS.map((f) => (
            <button key={f.value} className="btn-ghost export-btn"
                    onClick={() => doExport(f.value)}
                    disabled={exporting !== null || !customReady}>
              <span aria-hidden>{f.icon}</span>
              {exporting === f.value ? "Generando…" : f.label}
            </button>
          ))}
        </div>
      </div>

      {exported ? (
        <div className="export-result">
          <span className="export-mark" aria-hidden>✓</span>
          <div className="export-meta">
            <strong>{exported.filename}</strong>
            <span className="muted">{exported.rows} movimientos</span>
            <span className="export-path mono" title={exported.path}>{exported.path}</span>
          </div>
          <div className="export-result-actions">
            <button className="btn-primary btn-sm" onClick={openFile} disabled={openingFile}>
              {openingFile ? "Abriendo…" : "Abrir archivo"}
            </button>
            <button className="btn-ghost btn-sm" onClick={openFolder} disabled={openingFolder}>
              {openingFolder ? "Abriendo…" : "Abrir carpeta"}
            </button>
            <button className="btn-ghost btn-sm" onClick={() => copyPath(exported.path)}>
              {copied ? "Ruta copiada ✓" : "Copiar ruta"}
            </button>
          </div>
        </div>
      ) : (
        <div className="export-destination">
          <span className="export-destination-mark" aria-hidden>📁</span>
          <div className="export-meta">
            <strong>Los reportes se guardan en esta carpeta</strong>
            <span className="export-path mono" title={folder}>
              {folder || "Carpeta de exportaciones de la aplicación"}
            </span>
          </div>
          <div className="export-result-actions">
            <button className="btn-ghost btn-sm" onClick={openFolder} disabled={openingFolder}>
              {openingFolder ? "Abriendo…" : "Abrir carpeta"}
            </button>
            {folder && (
              <button className="btn-ghost btn-sm" onClick={() => copyPath(folder)}>
                {copied ? "Ruta copiada ✓" : "Copiar ruta"}
              </button>
            )}
          </div>
        </div>
      )}

      <div className="filters filters-reports" role="search" aria-label="Filtros del detalle">
        <div className="field">
          <label htmlFor="rp-kind">Tipo de movimiento</label>
          <select id="rp-kind" value={kind}
                  onChange={(e) => { setKind(e.target.value as MovementKind); setOffset(0); }}>
            {KINDS.map((k) => <option key={k.value} value={k.value}>{k.label}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="rp-method">Método de pago</label>
          <select id="rp-method" value={methodId} disabled={!methodEnabled}
                  onChange={(e) => { setMethodId(Number(e.target.value)); setOffset(0); }}>
            <option value={0}>Todos</option>
            {methods.map((m) => <option key={m.id} value={m.id}>{m.name}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="rp-cat">Categoría de egreso</label>
          <select id="rp-cat" value={categoryId} disabled={!categoryEnabled}
                  onChange={(e) => { setCategoryId(Number(e.target.value)); setOffset(0); }}>
            <option value={0}>Todas</option>
            {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>

        <div className="field field-search">
          <label htmlFor="rp-q">Buscar referencia o detalle</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id="rp-q" value={query} placeholder="T-000001, placa, luz…"
                   onChange={(e) => { setQuery(e.target.value); setOffset(0); }} />
            {query && (
              <button className="input-clear" onClick={() => { setQuery(""); setOffset(0); }}
                      aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field field-toggle">
          <span className="field-label">Anulados</span>
          <label className="switch">
            <input type="checkbox" checked={includeVoided}
                   onChange={(e) => { setIncludeVoided(e.target.checked); setOffset(0); }} />
            <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
            <span className="switch-text">Incluir</span>
          </label>
        </div>

        <button className="btn-ghost btn-reset" onClick={resetDetail} disabled={!detailFiltered}>
          Limpiar filtros
        </button>
      </div>

      {includeVoided && (
        <div className="alert alert-warn">
          <p>
            Los registros anulados se muestran solo para consulta. No forman parte del balance,
            por eso la suma de esta tabla ya no coincide con la utilidad.
          </p>
        </div>
      )}

      <div className={`grid-wrap ${loading ? "is-loading" : ""}`} aria-busy={loading}>
        <table className="grid">
          <thead>
            <tr>
              <th className="th-plain">Fecha</th>
              <th className="th-plain">Tipo</th>
              <th className="th-plain">Referencia</th>
              <th className="th-plain">Detalle</th>
              <th className="th-plain th-right">Importe</th>
            </tr>
          </thead>
          <tbody>
            {items.map((m, i) => (
              <tr key={`${m.at}-${m.reference}-${i}`} className={m.voided ? "row-voided" : ""}>
                <td>{formatDateTime(m.at)}</td>
                <td><span className={`badge badge-${kindTone(m.kind)}`}>{kindLabel(m.kind)}</span></td>
                <td className="mono">{m.reference}</td>
                <td>
                  <div>{m.detail}</div>
                  <div className="muted">{m.voided ? "Anulado" : m.operator || "—"}</div>
                </td>
                <td className="th-right">
                  <strong className={`tabular ${m.amountMinor < 0 ? "amount-neg" : "amount-pos"}`}>
                    {formatMoney(m.amountMinor, m.currency || currency, digits)}
                  </strong>
                </td>
              </tr>
            ))}
            {items.length === 0 && !loading && customReady && (
              <tr>
                <td colSpan={5}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>📈</span>
                    <p className="empty-title">
                      {detailFiltered ? "Ningún movimiento coincide con el filtro" : "Sin movimientos en este periodo"}
                    </p>
                    <p className="muted">
                      {detailFiltered
                        ? "Prueba con otro criterio o limpia los filtros del detalle."
                        : "Registra ingresos, cobros o egresos para verlos aquí."}
                    </p>
                    {detailFiltered && (
                      <button className="btn-ghost" onClick={resetDetail}>Limpiar filtros</button>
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

type LineProps = { label: string; value: string; hint?: string; tone?: "negative"; strong?: boolean };

function Line({ label, value, hint, tone, strong }: LineProps) {
  return (
    <div className={`balance-line ${tone === "negative" ? "is-negative" : ""} ${strong ? "is-strong" : ""}`}>
      <span className="balance-line-label">
        {label}
        {hint && <small>{hint}</small>}
      </span>
      <span className="balance-line-value tabular">{value}</span>
    </div>
  );
}