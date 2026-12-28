import { useCallback, useEffect, useMemo, useState } from "react";
import { ExternalIcon, FolderIcon, PrinterIcon } from "@/components/ActionIcons";
import { useDialog } from "@/lib/useDialog";
import { formatDateTime } from "@/lib/format";
import { ReceiptPreview } from "./ReceiptPreview";
import {
  ticketApi, ticketErrorText, toAppError, formatLabel,
  FORMATS, REASON_PRESETS, MIN_REASON, MAX_REASON,
  type PaperFormat, type PrintResult, type TicketDetail,
} from "./ticketApi";

type Props = { stayId: number; onClose: () => void; onPrinted: () => void };

export function PrintDialog({ stayId, onClose, onPrinted }: Props) {
  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [format, setFormat] = useState<PaperFormat>("T80");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [result, setResult] = useState<PrintResult | null>(null);

  const panelRef = useDialog<HTMLDivElement>({
    active: true,
    onEscape: busy ? undefined : onClose,
    initialFocus: "panel",
    blockShortcuts: true,
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setDetail(await ticketApi.detail(stayId));
      setError("");
    } catch (e) {
      setError(ticketErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, [stayId]);

  useEffect(() => { load(); }, [load]);

  const number = result ? result.printCount + 1 : detail?.nextNumber ?? 1;
  const count = result ? result.printCount : detail?.printCount ?? 0;
  const needsReason = count >= 1;
  const trimmed = reason.trim();
  const reasonValid = !needsReason || (trimmed.length >= MIN_REASON && trimmed.length <= MAX_REASON);
  const canPrint = !!detail && !busy && reasonValid;

  const hint = useMemo(() => {
    if (!needsReason) return "Primera impresión: no requiere motivo.";
    if (trimmed.length === 0) return "Toda reimpresión queda auditada con su motivo.";
    if (trimmed.length < MIN_REASON) return `Faltan ${MIN_REASON - trimmed.length} caracteres.`;
    return `${trimmed.length} / ${MAX_REASON}`;
  }, [needsReason, trimmed]);

  async function print() {
    if (!canPrint) return;
    setBusy(true);
    setError("");
    try {
      const res = await ticketApi.print(stayId, format, trimmed);
      setResult(res);
      setReason("");
      onPrinted();
      await load();
    } catch (e) {
      setError(ticketErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="overlay tk-overlay" role="dialog" aria-modal="true" aria-label="Imprimir ticket">
      <div className="dialog tk-dialog" ref={panelRef} tabIndex={-1}>
        <header className="tk-head">
          <div>
            <h2>Imprimir ticket</h2>
            {detail && (
              <p className="muted">
                <span className="mono">{detail.plate || detail.ticket}</span> · {detail.vehicleType}
              </p>
            )}
          </div>
          <span className={`tk-count ${count > 0 ? "is-reprint" : ""}`}>
            {count === 0 ? "Sin imprimir" : `${count} ${count === 1 ? "impresión" : "impresiones"}`}
          </span>
          <button className="tk-x" onClick={onClose} disabled={busy} aria-label="Cerrar">×</button>
        </header>

        {error && <div className="alert alert-error"><p>{error}</p></div>}

        {loading && !detail && (
          <div className="skeleton-rows" aria-busy="true">
            <span className="skeleton-line w70" /><span className="skeleton-line w55" />
            <span className="skeleton-line w40" />
          </div>
        )}

        {detail && (
          <div className="tk-body">
            <div className="tk-preview-col">
              <div className="tk-preview-scroll">
                <ReceiptPreview detail={detail} format={format} number={number} reason={trimmed} />
              </div>
              <p className="tk-preview-note">
                Vista previa del contenido. El PDF se genera con el ancho exacto del papel.
              </p>
            </div>

            <div className="tk-controls">
              <section className="tk-block">
                <h3>Papel</h3>
                <div className="tk-formats">
                  {FORMATS.map((f) => (
                    <button
                      key={f.value}
                      className={`tk-format ${format === f.value ? "is-on" : ""}`}
                      onClick={() => setFormat(f.value)}
                      aria-pressed={format === f.value}
                      disabled={busy}
                    >
                      <span className={`tk-roll is-${f.value.toLowerCase()}`} aria-hidden />
                      <strong>{f.label}</strong>
                      <small>{f.hint}</small>
                    </button>
                  ))}
                </div>
              </section>

              <section className={`tk-block ${needsReason ? "is-required" : ""}`}>
                <h3>
                  Motivo
                  {needsReason ? <em className="tk-req">obligatorio</em> : <em className="tk-opt">no requerido</em>}
                </h3>
                {needsReason && (
                  <div className="tk-presets">
                    {REASON_PRESETS.map((p) => (
                      <button key={p} className="tk-chip" onClick={() => setReason(p)} disabled={busy}>
                        {p}
                      </button>
                    ))}
                  </div>
                )}
                <textarea
                  className={`tk-reason ${needsReason && !reasonValid && trimmed.length > 0 ? "is-invalid" : ""}`}
                  rows={3}
                  maxLength={MAX_REASON}
                  value={reason}
                  disabled={busy || !needsReason}
                  placeholder={needsReason
                    ? "Por qué se vuelve a imprimir este ticket"
                    : "La primera impresión no necesita motivo"}
                  onChange={(e) => setReason(e.target.value)}
                />
                <span className={`tk-hint ${needsReason && !reasonValid ? "is-warn" : ""}`}>{hint}</span>
              </section>

              {detail.prints.length > 0 && (
                <section className="tk-block">
                  <h3>Historial</h3>
                  <ul className="tk-history">
                    {detail.prints.slice(0, 5).map((p) => (
                      <li key={p.number}>
                        <span className="tk-history-n">{p.number}</span>
                        <div>
                          <strong>{formatDateTime(p.printedAt)}</strong>
                          <span className="muted">{formatLabel(p.format)}{p.operator && ` · ${p.operator}`}</span>
                          {p.reason && <em>{p.reason}</em>}
                        </div>
                      </li>
                    ))}
                  </ul>
                </section>
              )}

              {result && (
                <div className="tk-done" role="status">
                  <span aria-hidden>✓</span>
                  <div>
                    <strong>Impresión Nº {result.number} registrada</strong>
                    <span className="muted mono">{result.filename}</span>
                    <div className="tk-done-actions">
                      <button className="btn-ghost btn-sm" onClick={() => ticketApi.openFile(result.path)}>
                        <ExternalIcon size={14} /> Abrir de nuevo
                      </button>
                      <button className="btn-ghost btn-sm" onClick={() => ticketApi.openFolder()}>
                        <FolderIcon size={14} /> Carpeta
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>
          </div>
        )}

        <footer className="actions tk-actions">
          <span className="tk-actions-note">
            {detail?.paid
              ? "Se imprime el comprobante de pago con el importe ya cobrado."
              : "Se imprime el comprobante de ingreso. El importe se calcula al cobrar."}
          </span>
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cerrar</button>
          <button className="btn-primary tk-print" onClick={print} disabled={!canPrint}>
            <PrinterIcon size={17} />
            {busy ? "Generando…" : needsReason ? `Reimprimir Nº ${number}` : "Imprimir"}
          </button>
        </footer>
      </div>
    </div>
  );
}