import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Icon } from "@/components/Icon";
import { PrinterIcon } from "@/components/ActionIcons";
import { formatDateTime, formatDuration, formatMoney } from "@/lib/format";
import { resolveState } from "./state";
import {
  ticketApi, ticketErrorText, toAppError, formatLabel, type TicketDetail,
} from "./ticketApi";

type Props = {
  stayId: number;
  anchor: HTMLElement;
  onClose: () => void;
  onPrint: () => void;
};

const W = 380;

export function InfoPopover({ stayId, anchor, onClose, onPrint }: Props) {
  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [error, setError] = useState("");
  const [pos, setPos] = useState({ top: 0, left: 0, ready: false });
  const cardRef = useRef<HTMLDivElement>(null);

  const place = useCallback(() => {
    const r = anchor.getBoundingClientRect();
    const h = cardRef.current?.offsetHeight ?? 360;
    const below = window.innerHeight - r.bottom;
    const top = below > h + 16 ? r.bottom + 8 : Math.max(12, r.top - h - 8);
    const left = Math.min(Math.max(12, r.right - W), window.innerWidth - W - 12);
    setPos({ top, left, ready: true });
  }, [anchor]);

  useLayoutEffect(() => { place(); }, [place, detail]);

  useEffect(() => {
    let alive = true;
    ticketApi.detail(stayId)
      .then((d) => { if (alive) setDetail(d); })
      .catch((e) => { if (alive) setError(ticketErrorText(toAppError(e))); });
    return () => { alive = false; };
  }, [stayId]);

  useEffect(() => {
    const prev = document.activeElement as HTMLElement | null;
    cardRef.current?.focus();
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); onClose(); }
    }
    function onDown(e: MouseEvent) {
      const t = e.target as Node;
      if (cardRef.current?.contains(t) || anchor.contains(t)) return;
      onClose();
    }
    window.addEventListener("keydown", onKey, true);
    window.addEventListener("mousedown", onDown);
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("mousedown", onDown);
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
      if (prev?.isConnected) prev.focus();
    };
  }, [anchor, onClose, place]);

  const st = detail ? resolveState(detail.occupancy, detail.financial, detail.incident) : null;

  const card = (
    <div
      className="ip-card"
      ref={cardRef}
      tabIndex={-1}
      role="region"
      aria-label="Información completa del vehículo"
      style={{ top: pos.top, left: pos.left, width: W, visibility: pos.ready ? "visible" : "hidden" }}
    >
      {!detail && !error && (
        <div className="ip-loading" aria-busy="true">
          <span /><span /><span />
        </div>
      )}

      {error && (
        <div className="ip-error">
          <p>{error}</p>
          <button className="btn-ghost btn-sm" onClick={onClose}>Cerrar</button>
        </div>
      )}

      {detail && (
        <>
          <header className="ip-head">
            <span className="ip-icon" aria-hidden><Icon name={detail.iconKey} size={26} /></span>
            <div className="ip-head-text">
              <strong className="mono">{detail.plate || detail.ticket}</strong>
              <span className="muted">{detail.vehicleType} · {detail.ticket}</span>
            </div>
            {st && <span className={`badge badge-${st.tone}`}>{st.label}</span>}
            <button className="ip-close" onClick={onClose} aria-label="Cerrar información">×</button>
          </header>

          <div className="ip-scroll">
            <dl className="ip-grid">
              <div><dt>Ingreso</dt><dd>{formatDateTime(detail.entryAt)}</dd></div>
              <div><dt>Permanencia</dt><dd>{formatDuration(detail.durationSeconds)}</dd></div>
              {detail.exitAt && <div><dt>Salida</dt><dd>{formatDateTime(detail.exitAt)}</dd></div>}
              {detail.exitMode && (
                <div><dt>Modo de salida</dt><dd>{detail.exitMode === "AUTOMATICA" ? "Automático" : "Manual"}</dd></div>
              )}
              <div><dt>Tarifa</dt><dd>{detail.schemeName || "—"}{detail.schemeVersion > 0 && ` · v${detail.schemeVersion}`}</dd></div>
              {detail.hasCoverage && (
                <div><dt>Cobertura hasta</dt><dd>{formatDateTime(detail.coverageUntil)}</dd></div>
              )}
              {detail.quantity > 1 && <div><dt>Cantidad</dt><dd>{detail.quantity}</dd></div>}
              <div><dt>Ocupación</dt><dd>{detail.occupancy === "DENTRO" ? "Dentro" : "Salido"}</dd></div>
              <div><dt>Estado de pago</dt><dd>{detail.financial}</dd></div>
              {detail.incident !== "NINGUNA" && (
                <div className="ip-wide"><dt>Incidencia</dt><dd>{detail.incident.replace(/_/g, " ")}</dd></div>
              )}
              {detail.description && (
                <div className="ip-wide"><dt>Descripción</dt><dd>{detail.description}</dd></div>
              )}
              {detail.operator && <div className="ip-wide"><dt>Registró</dt><dd>{detail.operator}</dd></div>}
            </dl>

            {detail.payment && (
              <section className="ip-block">
                <h4>Cobro #{detail.payment.id}</h4>
                <div className="ip-total">
                  {formatMoney(detail.payment.totalMinor, detail.currency, detail.minorDigits)}
                </div>
                <dl className="ip-grid">
                  <div><dt>Tarifa</dt><dd>{formatMoney(detail.payment.tariffMinor, detail.currency, detail.minorDigits)}</dd></div>
                  <div><dt>Penalidades</dt><dd>{formatMoney(detail.payment.penaltiesMinor, detail.currency, detail.minorDigits)}</dd></div>
                  <div><dt>Método</dt><dd>{detail.payment.method || "—"}</dd></div>
                  <div><dt>Cobrado</dt><dd>{formatDateTime(detail.payment.paidAt)}</dd></div>
                  {detail.payment.reference && (
                    <div className="ip-wide"><dt>Operación</dt><dd className="mono">{detail.payment.reference}</dd></div>
                  )}
                </dl>
                {detail.payment.lines.length > 0 && (
                  <ul className="ip-lines">
                    {detail.payment.lines.map((l, i) => (
                      <li key={`${l.name}-${i}`}>
                        <span>{l.name}</span>
                        <b>{formatMoney(l.amountMinor, detail.currency, detail.minorDigits)}</b>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            )}

            <section className="ip-block">
              <h4>Impresiones · {detail.printCount}</h4>
              {detail.prints.length === 0 ? (
                <p className="muted">Este ticket todavía no se ha impreso.</p>
              ) : (
                <ul className="ip-prints">
                  {detail.prints.map((p) => (
                    <li key={p.number}>
                      <span className="ip-print-n">Nº {p.number}</span>
                      <div>
                        <strong>{formatDateTime(p.printedAt)}</strong>
                        <span className="muted">
                          {formatLabel(p.format)}{p.operator && ` · ${p.operator}`}
                        </span>
                        {p.reason && <em className="ip-print-reason">{p.reason}</em>}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>

          <footer className="ip-foot">
            <button className="btn-ghost btn-sm" onClick={onClose}>Cerrar</button>
            <button className="btn-primary btn-sm ip-print" onClick={onPrint}>
              <PrinterIcon size={16} />
              {detail.printCount === 0 ? "Imprimir ticket" : "Reimprimir ticket"}
            </button>
          </footer>
        </>
      )}
    </div>
  );

  return createPortal(card, document.body);
}