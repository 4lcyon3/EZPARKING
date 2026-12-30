import { useCallback, useEffect, useMemo, useState } from "react";
import { billingApi, type VoidPreview, type VoidResult } from "./api";
import { toAppError, type AppError, type Stay } from "../vehicles/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import { useDialog } from "../../lib/useDialog";
import "./void.css";

type Props = {
  stay: Stay;
  onClose: () => void;
  onChanged: (notice?: string) => void;
};

const OTHER = "Otro";
const MIN_DESCRIPTION = 4;
const MAX_DESCRIPTION = 240;
const MIN_PIN = 4;
const MAX_PIN = 12;

function voidErrorText(e: AppError): string {
  switch (e.code) {
    case "REVERSAL_REASON_REQUIRED":
      return "Elige el motivo de la anulación: es el dato que da sentido al registro.";
    case "INVALID_PIN":
      return "El PIN no es correcto. Vuelve a intentarlo.";
    case "REVERSAL_EXISTS":
      return "Ese cobro ya tiene una anulación registrada.";
    case "REVERSAL_WITHOUT_CHARGE":
      return "No hay un cobro activo que anular en este registro.";
    case "STAY_NOT_FOUND":
      return "Ese vehículo ya no existe. Actualiza la lista.";
    default:
      return e.message;
  }
}

export function VoidDialog({ stay, onClose, onChanged }: Props) {
  const [preview, setPreview] = useState<VoidPreview | null>(null);
  const [reason, setReason] = useState("");
  const [description, setDescription] = useState("");
  const [pin, setPin] = useState("");
  const [showPin, setShowPin] = useState(false);
  const [result, setResult] = useState<VoidResult | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);

  const panelRef = useDialog<HTMLDivElement>({
    active: true,
    onEscape: busy ? undefined : onClose,
    initialFocus: "panel",
    blockShortcuts: true,
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await billingApi.voidPreview(stay.id);
      setPreview(p);
      setError(null);
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setLoading(false);
    }
  }, [stay.id]);

  useEffect(() => { load(); }, [load]);

  // Al aparecer el resultado, el botón que tenía el foco desaparece. Sin esto
  // el foco caería al body y el teclado quedaría fuera del diálogo.
  useEffect(() => {
    if (result) panelRef.current?.focus();
  }, [result, panelRef]);

  const digits = preview?.minorDigits ?? 2;
  const currency = preview?.currency ?? "PEN";
  const needsDescription = reason === OTHER;
  const trimmedDescription = description.trim();
  const descriptionValid = !needsDescription || trimmedDescription.length >= MIN_DESCRIPTION;
  const pinValid = !preview?.pinRequired || (pin.length >= MIN_PIN && pin.length <= MAX_PIN);
  const canVoid = !!preview && !!reason && descriptionValid && pinValid && !busy;

  const hint = useMemo(() => {
    if (!reason) return "El motivo es obligatorio: sin él la auditoría no explica nada.";
    if (needsDescription && trimmedDescription.length < MIN_DESCRIPTION) {
      return `Describe el motivo: al menos ${MIN_DESCRIPTION} caracteres.`;
    }
    if (preview?.pinRequired && !pinValid) return "Introduce el PIN de administrador.";
    return `${trimmedDescription.length} / ${MAX_DESCRIPTION}`;
  }, [reason, needsDescription, trimmedDescription, preview?.pinRequired, pinValid]);

  async function confirm() {
    if (!canVoid || !preview) return;
    setBusy(true);
    setError(null);
    try {
      const res = await billingApi.voidCharge({
        stayId: stay.id,
        reason,
        description: trimmedDescription,
        pin,
      });
      setResult(res);
      onChanged();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  const plate = preview?.plate || stay.plate || stay.ticket;

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Anular cobro">
      <div className="dialog vd-dialog" ref={panelRef} tabIndex={-1}>
        {result ? (
          <div className="vd-done">
            <span className="vd-done-mark" aria-hidden>✓</span>
            <h2>Anulación registrada</h2>
            <strong className="vd-done-amount">
              −{formatMoney(Math.abs(result.amountMinor), result.currency, digits)}
            </strong>
            <p className="vd-done-ticket mono">{result.ticket} · {plate}</p>

            <div className="vd-done-note">
              <p>
                El cobro original y su anulación quedan <b>ambos</b> en el historial.
                El balance resta la anulación, así que el importe no se cuenta dos veces.
              </p>
              <p>
                {result.immediate
                  ? "El vehículo volvió a «Pendiente · Dentro» y el tiempo sigue contando desde el ingreso original."
                  : "El estado del vehículo se actualiza con la anulación."}
              </p>
            </div>

            <p className="vd-done-warn">
              Una anulación no se puede deshacer: es un asiento contable, no un borrado.
              Para volver a cobrar, registra un cobro nuevo sobre el mismo vehículo.
            </p>

            <div className="actions">
              <button className="btn-primary" onClick={onClose}>Listo</button>
            </div>
          </div>
        ) : (
          <>
            {/* Sin «X»: Cancelar es la única salida y está en todas las ramas,
                incluidas las de carga y error. Esc cierra y se anuncia. */}
            <header className="vd-head">
              <span className="vd-head-mark" aria-hidden>↺</span>
              <div>
                <h2>Anular cobro</h2>
                <p className="muted">Esc cierra sin anular</p>
              </div>
            </header>

            {loading && !preview && !error && (
              <>
                <div className="skeleton-rows" aria-busy="true">
                  <span className="skeleton-line w55" />
                  <span className="skeleton-line w70" />
                  <span className="skeleton-line w40" />
                  <p className="muted">Leyendo el cobro registrado…</p>
                </div>
                <div className="actions">
                  <button className="btn-ghost" onClick={onClose}>Cancelar</button>
                </div>
              </>
            )}

            {!preview && error && (
              <>
                <div className="alert alert-error">
                  <p>{voidErrorText(error)}</p>
                  <div className="row-actions">
                    <button className="btn-ghost" onClick={load}>Reintentar</button>
                    <button className="btn-ghost" onClick={onClose}>Cancelar</button>
                  </div>
                </div>
              </>
            )}

            {preview && (
              <>
                <div className="vd-amount">
                  <span className="vd-amount-label">Importe que se revierte</span>
                  <strong className="vd-amount-value">
                    −{formatMoney(preview.totalMinor, currency, digits)}
                  </strong>
                  <div className="vd-amount-meta">
                    <span className="mono">{preview.ticket}</span>
                    <span className="vd-sep" aria-hidden>·</span>
                    <span className="mono">{plate}</span>
                    {preview.immediate && <em className="vd-tag">Reapertura inmediata</em>}
                  </div>
                </div>

                <dl className="vd-facts">
                  <div><dt>Método</dt><dd>{preview.methodName || "—"}</dd></div>
                  <div><dt>Cobrado</dt><dd>{formatDateTime(preview.paidAt)}</dd></div>
                  <div>
                    <dt>Ocupación</dt>
                    <dd>{preview.occupancy === "DENTRO" ? "Dentro" : "Salido"}</dd>
                  </div>
                  <div><dt>Recibo</dt><dd className="mono">#{preview.chargeId}</dd></div>
                </dl>

                <div className="vd-warn">
                  <span aria-hidden>⚠️</span>
                  <div>
                    <strong>Esta acción no se puede deshacer.</strong>
                    <p>
                      Se registra un asiento negativo por el mismo importe. El vehículo
                      vuelve a «Pendiente · Dentro» y el tiempo sigue contando desde el
                      ingreso original, así que un cobro nuevo incluirá la permanencia
                      acumulada.
                    </p>
                  </div>
                </div>

                <section className="vd-block">
                  <h3>Motivo de la anulación <em className="vd-req">obligatorio</em></h3>
                  <div className="vd-reasons" role="radiogroup" aria-label="Motivo de la anulación">
                    {preview.reasons.map((r) => (
                      <button
                        key={r}
                        type="button"
                        role="radio"
                        aria-checked={reason === r}
                        className={`vd-reason ${reason === r ? "is-on" : ""}`}
                        onClick={() => setReason(r)}
                        disabled={busy}
                      >
                        <span className="vd-radio" aria-hidden>{reason === r ? "●" : ""}</span>
                        {r}
                      </button>
                    ))}
                  </div>
                </section>

                <section className="vd-block">
                  <label className="vd-label" htmlFor="vd-desc">
                    Detalle
                    {needsDescription
                      ? <em className="vd-req">obligatorio</em>
                      : <em className="vd-opt">opcional</em>}
                  </label>
                  <textarea
                    id="vd-desc"
                    className={`vd-textarea ${needsDescription && !descriptionValid && trimmedDescription.length > 0 ? "is-invalid" : ""}`}
                    rows={3}
                    maxLength={MAX_DESCRIPTION}
                    value={description}
                    disabled={busy}
                    placeholder={needsDescription
                      ? "Explica qué pasó: es lo que quedará en la auditoría"
                      : "Añade contexto si ayuda a entender la corrección"}
                    onChange={(e) => setDescription(e.target.value)}
                  />
                </section>

                {preview.pinRequired && (
                  <section className="vd-block">
                    <label className="vd-label" htmlFor="vd-pin">
                      PIN de administrador <em className="vd-req">obligatorio</em>
                    </label>
                    <div className="vd-pin">
                      <input
                        id="vd-pin"
                        type={showPin ? "text" : "password"}
                        value={pin}
                        maxLength={MAX_PIN}
                        autoComplete="off"
                        disabled={busy}
                        placeholder="4 a 12 caracteres"
                        onChange={(e) => setPin(e.target.value)}
                      />
                      <button
                        type="button"
                        className="vd-eye"
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => setShowPin((v) => !v)}
                        aria-pressed={showPin}
                        aria-label={showPin ? "Ocultar PIN" : "Mostrar PIN"}
                        title={showPin ? "Ocultar" : "Mostrar"}
                      >
                        <svg viewBox="0 0 20 20" aria-hidden focusable="false">
                          <path d="M1.6 10S4.6 4.8 10 4.8 18.4 10 18.4 10 15.4 15.2 10 15.2 1.6 10 1.6 10Z"
                                fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" />
                          <circle cx="10" cy="10" r="2.6" fill="none" stroke="currentColor" strokeWidth="1.5" />
                          {!showPin && <path d="M3.5 16.5 L16.5 3.5" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />}
                        </svg>
                      </button>
                    </div>
                  </section>
                )}

                {error && (
                  <div className="alert alert-error" role="alert">
                    <p>{voidErrorText(error)}</p>
                  </div>
                )}

                <p className={`vd-hint ${!canVoid && reason !== "" ? "is-warn" : ""}`}>{hint}</p>

                <div className="actions vd-actions">
                  <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
                  <button className="vd-confirm" onClick={confirm} disabled={!canVoid}>
                    {busy ? "Anulando…" : `Anular ${formatMoney(preview.totalMinor, currency, digits)}`}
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