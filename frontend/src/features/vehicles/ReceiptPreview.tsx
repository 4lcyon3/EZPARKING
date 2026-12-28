import { formatDateTime, formatMoney, formatDuration } from "@/lib/format";
import { formatLabel, type PaperFormat, type TicketDetail } from "./ticketApi";

type Props = { detail: TicketDetail; format: PaperFormat; number: number; reason: string };

export function ReceiptPreview({ detail: d, format, number, reason }: Props) {
  const mm = format === "T58" ? 58 : format === "T80" ? 80 : 210;
  const money = (n: number) => formatMoney(n, d.currency, d.minorDigits);
  const thermal = format !== "A4";

  return (
    <div className={`rc-paper ${thermal ? "is-thermal" : "is-a4"}`} style={{ width: `${mm}mm` }}>
      <div className="rc-perf" aria-hidden />
      <div className="rc-body">
        <p className="rc-biz">{(d.business.name || "ezparking").toUpperCase()}</p>
        {d.business.document && <p className="rc-sub">{d.business.document}</p>}
        {d.business.address && <p className="rc-sub">{d.business.address}</p>}
        {d.business.phone && <p className="rc-sub">{d.business.phone}</p>}

        <hr className="rc-rule" />
        <p className="rc-title">{d.paid ? "COMPROBANTE DE PAGO" : "COMPROBANTE DE INGRESO"}</p>
        {number > 1 && <p className="rc-reprint">REIMPRESIÓN Nº {number}</p>}
        <hr className="rc-rule" />

        <div className="rc-row"><span>Ticket</span><b>{d.ticket}</b></div>
        <div className="rc-row rc-plate"><span>Placa</span><b>{d.plate || "SIN PLACA"}</b></div>
        <div className="rc-row"><span>Vehículo</span><b>{d.vehicleType || "—"}</b></div>
        {d.description && <p className="rc-desc">{d.description}</p>}

        <hr className="rc-rule" />
        <div className="rc-row"><span>Ingreso</span><b>{formatDateTime(d.entryAt)}</b></div>
        {d.exitAt && <div className="rc-row"><span>Salida</span><b>{formatDateTime(d.exitAt)}</b></div>}
        <div className="rc-row"><span>Permanencia</span><b>{formatDuration(d.durationSeconds)}</b></div>
        <div className="rc-row"><span>Tarifa</span><b>{d.schemeName || "—"}</b></div>
        {d.hasCoverage && (
          <div className="rc-row"><span>Cobertura</span><b>{formatDateTime(d.coverageUntil)}</b></div>
        )}
        {d.quantity > 1 && <div className="rc-row"><span>Cantidad</span><b>{d.quantity}</b></div>}

        <hr className="rc-rule" />
        {d.payment ? (
          <>
            <div className="rc-row"><span>Tarifa</span><b>{money(d.payment.tariffMinor)}</b></div>
            {d.payment.lines.map((l, i) => (
              <div className="rc-row rc-small" key={`${l.name}-${i}`}>
                <span>{l.name}</span><b>{money(l.amountMinor)}</b>
              </div>
            ))}
            <hr className="rc-rule" />
            <div className="rc-row rc-total"><span>TOTAL</span><b>{money(d.payment.totalMinor)}</b></div>
            <hr className="rc-rule" />
            <div className="rc-row"><span>Método</span><b>{d.payment.method || "—"}</b></div>
            {d.payment.reference && (
              <div className="rc-row"><span>Operación</span><b>{d.payment.reference}</b></div>
            )}
            <div className="rc-row"><span>Cobrado</span><b>{formatDateTime(d.payment.paidAt)}</b></div>
            <div className="rc-row rc-small"><span>Recibo</span><b>#{d.payment.id}</b></div>
          </>
        ) : (
          <>
            <p className="rc-pending">PENDIENTE DE PAGO</p>
            <p className="rc-sub">El importe se calcula al momento del cobro.</p>
          </>
        )}

        {d.incident === "FUERA_HORARIO" && <p className="rc-flag">* INGRESO FUERA DE HORARIO *</p>}
        {d.incident === "FUGA" && <p className="rc-flag">* RETIRO POR FUGA *</p>}

        <hr className="rc-rule" />
        {reason.trim() && <p className="rc-reason">Motivo de reimpresión: {reason.trim()}</p>}
        <div className="rc-row rc-small"><span>Impresión</span><b>Nº {number} · {formatLabel(format)}</b></div>
        <div className="rc-row rc-small"><span>Emitido</span><b>{formatDateTime(d.generatedAt)}</b></div>
        {d.operator && <div className="rc-row rc-small"><span>Operador</span><b>{d.operator}</b></div>}

        <p className="rc-foot">Documento de gestión interna.</p>
        <p className="rc-foot">No es comprobante fiscal.</p>
      </div>
      <div className="rc-perf is-bottom" aria-hidden />
    </div>
  );
}