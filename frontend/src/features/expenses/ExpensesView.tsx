import { useCallback, useEffect, useMemo, useState } from "react";
import { expenseApi, toAppError, toISO, type Category, type Expense } from "./api";
import { CreateExpenseDialog, VoidExpenseDialog } from "./ExpenseDialogs";
import { formatDateTime, formatMoney } from "../../lib/format";
import "../vehicles/vehicles.css";
import "../billing/void.css";
import "./expenses.css";

const PAGE = 25;

export function ExpensesView() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [pinRequired, setPinRequired] = useState(false);
  const [items, setItems] = useState<Expense[]>([]);
  const [total, setTotal] = useState(0);
  const [sumMinor, setSumMinor] = useState(0);
  const [currency, setCurrency] = useState("PEN");
  const [digits, setDigits] = useState(2);

  const [query, setQuery] = useState("");
  const [categoryId, setCategoryId] = useState(0);
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [includeVoided, setIncludeVoided] = useState(false);
  const [offset, setOffset] = useState(0);

  const [creating, setCreating] = useState(false);
  const [voiding, setVoiding] = useState<Expense | null>(null);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const page = await expenseApi.list({
        query: query.trim(), categoryId,
        from: toISO(fromDate), to: toISO(toDate, true),
        includeVoided, limit: PAGE, offset,
      });
      setItems(page.items);
      setTotal(page.total);
      setSumMinor(page.sumMinor);
      if (page.currency) setCurrency(page.currency);
      setDigits(page.minorDigits);
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, [query, categoryId, fromDate, toDate, includeVoided, offset]);

  useEffect(() => {
    (async () => {
      try {
        const [cats, pin] = await Promise.all([expenseApi.categories(), expenseApi.pinRequired()]);
        setCategories(cats);
        setPinRequired(pin);
      } catch (e) {
        setError(toAppError(e).message);
      }
    })();
  }, []);

  useEffect(() => { const id = setTimeout(load, 220); return () => clearTimeout(id); }, [load]);
  useEffect(() => {
    if (!notice) return;
    const id = setTimeout(() => setNotice(""), 3600);
    return () => clearTimeout(id);
  }, [notice]);

    useEffect(() => {
    const openExpense = () => setCreating(true);
    window.addEventListener("ezparking:new-expense", openExpense);
    return () => window.removeEventListener("ezparking:new-expense", openExpense);
  }, []);

  const range = useMemo(() => {
    if (total === 0) return "Sin egresos";
    return `${offset + 1}–${Math.min(offset + items.length, total)} de ${total}`;
  }, [offset, items.length, total]);

  const hasFilters = query !== "" || categoryId !== 0 || fromDate !== "" || toDate !== "" || includeVoided;

  function resetFilters() {
    setQuery(""); setCategoryId(0); setFromDate(""); setToDate("");
    setIncludeVoided(false); setOffset(0);
  }

  async function create(concept: string, cat: number, amountMinor: number, notes: string) {
    setBusy(true);
    try {
      await expenseApi.register({ concept, categoryId: cat, amountMinor, notes, operator: "admin" });
      setNotice(`Egreso registrado · ${concept}`);
      setCreating(false);
      load();
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setBusy(false);
    }
  }

  async function confirmVoid(reason: string, pin: string) {
    if (!voiding) return;
    setBusy(true);
    try {
      await expenseApi.void({ id: voiding.id, reason, operator: "admin", pin });
      setNotice(`Egreso anulado · ${voiding.concept}`);
      setVoiding(null);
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
          <h1>Egresos</h1>
          <span className="veh-count" aria-live="polite">{range}</span>
        </div>
        <button className="btn-primary btn-new" onClick={() => setCreating(true)}>
          <span aria-hidden className="plus">+</span> Nuevo egreso
        </button>
      </div>

      <div className="expense-total">
        <span className="expense-total-label">Total del filtro (egresos activos)</span>
        <strong className="expense-total-value tabular">{formatMoney(sumMinor, currency, digits)}</strong>
        <span className="muted">Se resta de los ingresos del periodo en el balance financiero</span>
      </div>

      <div className="filters filters-expenses" role="search" aria-label="Filtros de egresos">
        <div className="field field-search">
          <label htmlFor="ex-q">Buscar concepto u observación</label>
          <div className="input-wrap">
            <svg className="input-icon" viewBox="0 0 20 20" aria-hidden focusable="false">
              <circle cx="9" cy="9" r="6" fill="none" stroke="currentColor" strokeWidth="1.8" />
              <path d="M13.5 13.5 L17 17" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <input id="ex-q" value={query} placeholder="Luz, reparación…"
                   onChange={(e) => { setQuery(e.target.value); setOffset(0); }} />
            {query && (
              <button className="input-clear" onClick={() => { setQuery(""); setOffset(0); }}
                      aria-label="Limpiar búsqueda">×</button>
            )}
          </div>
        </div>

        <div className="field">
          <label htmlFor="ex-fcat">Categoría</label>
          <select id="ex-fcat" value={categoryId}
                  onChange={(e) => { setCategoryId(Number(e.target.value)); setOffset(0); }}>
            <option value={0}>Todas</option>
            {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="ex-from">Desde</label>
          <input id="ex-from" type="date" value={fromDate}
                 onChange={(e) => { setFromDate(e.target.value); setOffset(0); }} />
        </div>

        <div className="field">
          <label htmlFor="ex-to">Hasta</label>
          <input id="ex-to" type="date" value={toDate}
                 onChange={(e) => { setToDate(e.target.value); setOffset(0); }} />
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
              <th className="th-plain">Concepto</th>
              <th className="th-plain th-right">Importe</th>
              <th className="th-plain">Fecha</th>
              <th className="th-plain th-center">Acciones</th>
            </tr>
          </thead>
          <tbody>
            {items.map((e) => (
              <tr key={e.id} className={e.voided ? "row-voided" : ""}>
                <td>
                  <div className="expense-concept">{e.concept}</div>
                  <div className="muted">{e.categoryName}{e.notes ? ` · ${e.notes}` : ""}</div>
                </td>
                <td className="th-right">
                  <strong className="tabular">{formatMoney(e.amountMinor, e.currency, digits)}</strong>
                </td>
                <td>
                  <div>{formatDateTime(e.at)}</div>
                  <div className="muted">
                    {e.voided ? `Anulado · ${e.voidReason}` : e.operator || "—"}
                  </div>
                </td>
                <td className="cell-center">
                  <div className="row-actions row-actions-center">
                    {e.voided ? (
                      <span className="badge badge-neutral">Anulado</span>
                    ) : (
                      <button className="btn-ghost btn-sm btn-danger-ghost"
                              onClick={() => setVoiding(e)}>Anular</button>
                    )}
                  </div>
                </td>
              </tr>
            ))}
            {items.length === 0 && !loading && (
              <tr>
                <td colSpan={4}>
                  <div className="empty">
                    <span className="empty-mark" aria-hidden>🧾</span>
                    <p className="empty-title">
                      {hasFilters ? "Ningún egreso coincide con el filtro" : "Todavía no hay egresos registrados"}
                    </p>
                    <p className="muted">
                      {hasFilters
                        ? "Prueba con otro criterio o limpia los filtros."
                        : "Registra los gastos del establecimiento para que el balance refleje la utilidad real."}
                    </p>
                    {!hasFilters && (
                      <button className="btn-primary" onClick={() => setCreating(true)}>+ Nuevo egreso</button>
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

      {creating && (
        <CreateExpenseDialog categories={categories} currency={currency} digits={digits}
                             busy={busy} onClose={() => setCreating(false)} onSave={create} />
      )}

      {voiding && (
        <VoidExpenseDialog expense={voiding} pinRequired={pinRequired}
                           currency={currency} digits={digits} busy={busy}
                           onClose={() => setVoiding(null)} onConfirm={confirmVoid} />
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