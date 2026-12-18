import { useCallback, useEffect, useRef, useState } from "react";
import { billingApi, type VoidPreview } from "./api";
import { toAppError, type AppError, type Stay } from "../vehicles/api";
import { SecretInput } from "../../components/SecretInput";
import { formatDateTime, formatMoney } from "../../lib/format";
import "./void.css";

type Props = {
  stay: Stay;
  onClose: () => void;
  onChanged: (notice?: string) => void;
};

export function VoidDialog({ stay, onClose, onChanged }: Props) {
  const [preview, setPreview] = useState<VoidPreview | null>(null);
  // Sin motivo preseleccionado: elegirlo debe ser una decisión del operador.
  const [reason, setReason] = useState("");
  const [description, setDescription] = useState("");
  const [pin, setPin] = useState("");
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);

  const panel = useRef<HTMLDivElement>(null);

  const load = useCallback(async () => {
    try {
      setPreview(await billingApi.voidPreview(stay.id, "operador1"));
      setError(null);
    } catch (e) {
      setError(toAppError(e));
    }
  }, [stay.id]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { panel.current?.focus(); }, []);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape" && !busy) onClose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [busy, onClose]);

  const digits = preview?.minorDigits ?? 2;
  const currency = preview?.currency ?? "PEN";
  const needsDescription = reason === "Otro";
  const canSubmit =
    reason !== "" && (!needsDescription || description.trim() !== "") &&
    (!preview?.pinRequired || pin.trim() !== "") && !busy;

  async function confirm() {
    if (!canSubmit) return;
    setBusy(true);
    setError(null);
    try {
      const res = await billingApi.voidCharge({
        stayId: stay.id, reason, description: description.trim(),
        operator: "operador1", pin: pin.trim(),
      });
      onChanged(`Cobro anulado · ${stay.plate || stay.ticket} · ${formatMoney(res.amountMinor, res.currency, digits)}`);
      onClose();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Anular cobro">
      <div className="dialog void-dialog" ref={panel} tabIndex={-1}>
        <header className="charge-head">
          <h2>Anular cobro</h2>
          <button className="input-clear" onClick={onClose} disabled={busy} aria-label="Cerrar">×</button>
        </header>

        {!preview ? (
          error ? (
            <div className="alert alert-error">
              <p>{error.message}</p>
              <button className="btn-ghost" onClick={load}>Reintentar</button>
            </div>
          ) : (
            <div className="skeleton-rows" aria-busy="true">
              <span className="skeleton-line w55" />
              <span className="skeleton-line w70" />
              <p className="muted">Cargando el cobro…</p>
            </div>
          )
        ) : (
          <>
            <div className="void-summary">
              <div>
                <span className="muted">Cobro a revertir</span>
                <strong className="void-amount tabular">
                  {formatMoney(preview.totalMinor, currency, digits)}
                </strong>
              </div>
              <dl>
                <div><dt>Registro</dt><dd className="mono">{preview.plate || "—"} · {preview.ticket}</dd></div>
                <div><dt>Método</dt><dd>{preview.methodName || "—"}</dd></div>
                <div className="wide"><dt>Cobrado</dt><dd>{formatDateTime(preview.paidAt)}</dd></div>
              </dl>
              {preview.immediate && (
                <p className="void-recent">
                  Cobro reciente: se registrará como anulación inmediata en la auditoría.
                </p>
              )}
            </div>

            <div className="void-warn">
              <strong>Qué ocurrirá al confirmar</strong>
              <ul>
                <li>El cobro original queda marcado como <b>anulado</b>; no se borra del historial.</li>
                <li>Se registra un asiento negativo por el mismo importe, con su motivo.</li>
                <li>El vehículo vuelve a <b>Pendiente · Dentro</b> y el tiempo sigue contando desde el ingreso original.</li>
                {preview.occupancy === "SALIDO" && (
                  <li>Ya se había registrado la salida: si el vehículo se retiró, vuelve a registrarse la salida o el retiro.</li>
                )}
              </ul>
            </div>

            <div className="field">
              <label htmlFor="void-reason">Motivo de la anulación</label>
              <select id="void-reason" value={reason} onChange={(e) => setReason(e.target.value)}
                      className={reason === "" ? "needs-choice" : ""}>
                <option value="" disabled>Selecciona el motivo…</option>
                {preview.reasons.map((r) => <option key={r} value={r}>{r}</option>)}
              </select>
            </div>

            <div className="field">
              <label htmlFor="void-desc">
                Descripción {needsDescription ? "(obligatoria)" : "(opcional)"}
              </label>
              <textarea id="void-desc" rows={3} value={description}
                        onChange={(e) => setDescription(e.target.value)}
                        placeholder={needsDescription ? "Explica brevemente lo sucedido" : "Detalle adicional para la auditoría"} />
            </div>

            {preview.pinRequired && (
              <div className="field">
                <label htmlFor="void-pin">PIN de administrador</label>
                <SecretInput id="void-pin" value={pin} onChange={setPin}
                             placeholder="Requerido para anular" maxLength={12} />
              </div>
            )}

            {error && (
              <div className="alert alert-error">
                <p>{error.code === "INVALID_PIN" ? "El PIN no es correcto. Vuelve a intentarlo." : error.message}</p>
              </div>
            )}

            <div className="actions">
              <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
              <button className="btn-danger" onClick={confirm} disabled={!canSubmit}>
                {busy ? "Procesando…" : "Anular cobro"}
              </button>
            </div>
          </>
        )}
      </div>
    </div>
  );
}