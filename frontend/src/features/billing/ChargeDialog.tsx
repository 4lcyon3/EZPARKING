import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { billingApi, newIdempotencyKey, type BillingCatalog, type Quote, type Receipt } from "./api";
import { toAppError, type AppError, type Stay } from "../vehicles/api";
import { formatDateTime, formatDuration, formatMoney } from "../../lib/format";
import { useDialog } from "../../lib/useDialog";
import "./billing.css";
import { Icon } from "@/components/Icon";

type Props = {
  stay: Stay;
  onClose: () => void;
  onChanged: (notice?: string) => void;
};

export function ChargeDialog({ stay, onClose, onChanged }: Props) {
  const [catalog, setCatalog] = useState<BillingCatalog | null>(null);
  const [quote, setQuote] = useState<Quote | null>(null);
  const [selected, setSelected] = useState<number[]>([]);
  const [methodId, setMethodId] = useState(0);
  const [reference, setReference] = useState("");
  const [showPenalties, setShowPenalties] = useState(false);
  const [receipt, setReceipt] = useState<Receipt | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);

  const idempotencyKey = useRef(newIdempotencyKey());
  const panelRef = useDialog<HTMLDivElement>({ onEscape: busy ? undefined : onClose });

  const load = useCallback(async () => {
    try {
      const [cat, q] = await Promise.all([billingApi.catalog(), billingApi.quote(stay.id)]);
      setCatalog(cat);
      setQuote(q);
      setMethodId((prev) => prev || cat.methods[0]?.id || 0);
      setError(null);
    } catch (e) {
      setError(toAppError(e));
    }
  }, [stay.id]);

  useEffect(() => { load(); }, [load]);

  // Al aparecer el comprobante, el botón que tenía el foco desaparece. Sin
  // esto el foco caería al body y el teclado quedaría fuera del diálogo.
  useEffect(() => {
    if (receipt) panelRef.current?.focus();
  }, [receipt, panelRef]);

  const digits = catalog?.minorDigits ?? 2;
  const currency = catalog?.currency ?? quote?.currency ?? "PEN";

  const chosen = useMemo(
    () => (catalog?.penalties ?? []).filter((p) => selected.includes(p.id)),
    [catalog, selected],
  );
  const penaltiesMinor = chosen.reduce((sum, p) => sum + p.amountMinor, 0);
  const total = (quote?.tariffMinor ?? 0) + penaltiesMinor;

  const method = catalog?.methods.find((m) => m.id === methodId);
  const needsReference = method != null && method.iconKey !== "cash";

  function togglePenalty(id: number) {
    setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  }

  async function confirm() {
    if (!methodId || busy) return;
    setBusy(true);
    setError(null);
    try {
      const rec = await billingApi.charge({
        stayId: stay.id,
        penaltyIds: selected,
        methodId,
        reference: needsReference ? reference.trim() : "",
        idempotencyKey: idempotencyKey.current,
      });
      setReceipt(rec);
      onChanged();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  async function registerExit() {
    setBusy(true);
    setError(null);
    try {
      await billingApi.registerExit(stay.id);
      onChanged(`Salida registrada · ${stay.plate || stay.ticket}`);
      onClose();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Cobro de vehículo">
      <div className="dialog charge-dialog" ref={panelRef} tabIndex={-1}>
        {receipt ? (
          <div className="receipt">
            <span className="receipt-mark" aria-hidden>✓</span>
            <h2>Cobro registrado</h2>
            <strong className="receipt-total">{formatMoney(receipt.totalMinor, receipt.currency, digits)}</strong>

            <dl className="receipt-grid">
              <div><dt>Registro</dt><dd className="mono">{receipt.ticket}</dd></div>
              <div><dt>Método</dt><dd>{receipt.methodName}</dd></div>
              <div><dt>Tarifa</dt><dd className="tabular">{formatMoney(receipt.tariffMinor, receipt.currency, digits)}</dd></div>
              <div><dt>Penalidades</dt><dd className="tabular">{formatMoney(receipt.penaltiesMinor, receipt.currency, digits)}</dd></div>
              <div className="wide"><dt>Hora del cobro</dt><dd>{formatDateTime(receipt.paidAt)}</dd></div>
            </dl>

            {receipt.lines.length > 0 && (
              <ul className="receipt-lines">
                {receipt.lines.map((l, i) => (
                  <li key={i}>
                    <span>{l.name}</span>
                    <span className="tabular">{formatMoney(l.amountMinor, receipt.currency, digits)}</span>
                  </li>
                ))}
              </ul>
            )}

            <p className={`receipt-note ${receipt.exitRegistered ? "is-ok" : ""}`}>
              {receipt.exitRegistered
                ? "La salida física se registró automáticamente con el cobro."
                : "El vehículo sigue dentro. Registra la salida cuando se retire del establecimiento."}
            </p>

            {error && <div className="alert alert-error"><p>{error.message}</p></div>}

            <div className="actions">
              {!receipt.exitRegistered && (
                <button className="btn-ghost" onClick={registerExit} disabled={busy}>
                  Registrar salida ahora
                </button>
              )}
              <button className="btn-primary" onClick={onClose} disabled={busy}>Listo</button>
            </div>
          </div>
        ) : (
          <>
            {/* Sin «X»: Cancelar es la única salida y está en todas las ramas.
                El aviso de Esc la hace descubrible sin duplicar el control. */}
            <header className="charge-head">
              <h2>Cobrar vehículo</h2>
              <span className="muted">Esc cierra</span>
            </header>

            {!quote || !catalog ? (
              error ? (
                <div className="alert alert-error">
                  <p>{error.message}</p>
                  <div className="row-actions">
                    <button className="btn-ghost" onClick={load}>Reintentar</button>
                    <button className="btn-ghost" onClick={onClose}>Cancelar</button>
                  </div>
                </div>
              ) : (
                <>
                  <div className="skeleton-rows" aria-busy="true">
                    <span className="skeleton-line w55" />
                    <span className="skeleton-line w70" />
                    <span className="skeleton-line w40" />
                    <p className="muted">Calculando importe…</p>
                  </div>
                  <div className="actions">
                    <button className="btn-ghost" onClick={onClose}>Cancelar</button>
                  </div>
                </>
              )
            ) : (
              <>
                <div className="charge-amount">
                  <span className="charge-amount-label">Total a cobrar</span>
                  <strong className="charge-amount-value">{formatMoney(total, currency, digits)}</strong>
                  <div className="charge-amount-parts">
                    <span>Tarifa <b className="tabular">{formatMoney(quote.tariffMinor, currency, digits)}</b></span>
                    <span className="sep" aria-hidden>·</span>
                    <span>Penalidades <b className="tabular">{formatMoney(penaltiesMinor, currency, digits)}</b></span>
                  </div>
                </div>

                <div className="charge-vehicle">
                  <span className="veh-icon lg" aria-hidden><Icon name={stay.iconKey} size={21} /></span>
                  <div className="charge-vehicle-id">
                    <div className="charge-plate mono">{quote.plate || "—"}</div>
                    <div className="muted">{stay.vehicleTypeName} · {quote.ticket}</div>
                  </div>
                  <div className="charge-stay">
                    <span className="muted">Permanencia</span>
                    <strong className="tabular">{formatDuration(quote.staySeconds)}</strong>
                  </div>
                </div>

                <dl className="charge-times">
                  <div><dt>Ingreso</dt><dd>{formatDateTime(quote.entryAt)}</dd></div>
                  <div><dt>Corte de cálculo</dt><dd>{formatDateTime(quote.cutoffAt)}</dd></div>
                </dl>

                <details className="charge-breakdown" open>
                  <summary>Desglose · {quote.schemeName}</summary>
                  <ul>
                    {quote.segments.map((s) => (
                      <li key={`${s.order}-${s.note}`}>
                        <span>{s.note}{s.units > 1 ? ` × ${s.units}` : ""}</span>
                        <span className="tabular">{formatMoney(s.amountMinor, currency, digits)}</span>
                      </li>
                    ))}
                    {quote.segments.length === 0 && (
                      <li><span>Sin tiempo facturable</span><span className="tabular">{formatMoney(0, currency, digits)}</span></li>
                    )}
                  </ul>
                  {quote.exceeded && (
                    <p className="charge-warn">
                      Se superó la cobertura contratada, que llegaba hasta {formatDateTime(quote.coverageUntil)}.
                    </p>
                  )}
                </details>

                <section className="charge-block">
                  <div className="charge-block-head">
                    <h3>Penalidades</h3>
                    <button className="btn-ghost btn-sm" onClick={() => setShowPenalties((v) => !v)}>
                      {showPenalties ? "Ocultar lista" : "+ Agregar penalidad"}
                    </button>
                  </div>

                  {showPenalties && (
                    catalog.penalties.length > 0 ? (
                      <div className="pen-list">
                        {catalog.penalties.map((p) => {
                          const on = selected.includes(p.id);
                          return (
                            <button key={p.id} className={`pen-item ${on ? "is-on" : ""}`}
                                    onClick={() => togglePenalty(p.id)} aria-pressed={on}>
                              <span className="pen-check" aria-hidden>{on ? "✓" : ""}</span>
                              <span className="pen-text">
                                {p.name}
                                {p.description && <small>{p.description}</small>}
                              </span>
                              <span className="tabular">{formatMoney(p.amountMinor, currency, digits)}</span>
                            </button>
                          );
                        })}
                      </div>
                    ) : (
                      <p className="muted">No hay penalidades configuradas todavía.</p>
                    )
                  )}

                  {chosen.length > 0 && (
                    <ul className="pen-selected">
                      {chosen.map((p) => (
                        <li key={p.id}>
                          <span>{p.name}</span>
                          <span className="tabular">{formatMoney(p.amountMinor, currency, digits)}</span>
                          <button className="input-clear" onClick={() => togglePenalty(p.id)}
                                  aria-label={`Quitar ${p.name}`}>×</button>
                        </li>
                      ))}
                    </ul>
                  )}
                </section>

                <section className="charge-block">
                  <h3>Método de pago</h3>
                  <div className="pay-methods">
                    {catalog.methods.map((m) => (
                      <button key={m.id} className={`pay-card ${methodId === m.id ? "is-on" : ""}`}
                              onClick={() => setMethodId(m.id)} aria-pressed={methodId === m.id}>
                        <span className="pay-icon" aria-hidden><Icon name={m.iconKey} size={21} /></span>
                        <span className="pay-name">{m.name}</span>
                      </button>
                    ))}
                  </div>

                  {needsReference && (
                    <div className="field charge-ref">
                      <label htmlFor="pay-ref">Referencia u operación (opcional)</label>
                      <input id="pay-ref" value={reference} onChange={(e) => setReference(e.target.value)}
                             placeholder="N.º de operación, destino, etc." />
                    </div>
                  )}
                </section>

                {error && <div className="alert alert-error"><p>{error.message}</p></div>}

                <p className="charge-note">
                  El importe se recalcula al confirmar, con la hora exacta del cobro.
                  {catalog.exitMode === "AUTOMATICA"
                    ? " El cobro cerrará también la permanencia."
                    : " La salida física se registra aparte."}
                </p>

                <div className="actions">
                  <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
                  <button className="btn-primary btn-confirm" onClick={confirm} disabled={busy || !methodId}>
                    {busy ? "Registrando…" : `Confirmar ${formatMoney(total, currency, digits)}`}
                  </button>
                </div>
              </>
            )}
          </>
        )}
      </div>
    </div>
  );
}