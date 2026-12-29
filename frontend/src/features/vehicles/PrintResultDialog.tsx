import { useEffect, useMemo, useState } from "react";
import { ExternalIcon, PrinterIcon } from "@/components/ActionIcons";
import { useDialog } from "@/lib/useDialog";
import { PrinterSelect } from "./PrinterSelect";
import {
  ticketApi, ticketErrorText, toAppError, formatLabel, defaultPrinter,
  type PrintResult, type Printer,
} from "./ticketApi";

type Props = { result: PrintResult; onClose: () => void; onRetry: () => void };

const AUTO_CLOSE_MS = 3500;

// PrintResultDialog informa, no interroga. El sistema no puede saber si el
// papel salió, y preguntarlo produce un dato poco fiable. Sí permite cambiar
// de destino desde un desplegable compacto.
export function PrintResultDialog({ result, onClose, onRetry }: Props) {
  const [printers, setPrinters] = useState<Printer[]>(result.printers ?? []);
  const [target, setTarget] = useState(
    result.printer || defaultPrinter(result.printers ?? [])?.name || "",
  );
  const [sending, setSending] = useState(false);
  const [sentTo, setSentTo] = useState(result.sent ? result.printer : "");
  const [sendError, setSendError] = useState(result.sendError);
  const [touched, setTouched] = useState(false);

  const panelRef = useDialog<HTMLDivElement>({
    active: true,
    onEscape: sending ? undefined : onClose,
    initialFocus: "panel",
    blockShortcuts: true,
  });

  useEffect(() => {
    if (result.printers && result.printers.length > 0) return;
    ticketApi.printers()
      .then((list) => {
        setPrinters(list);
        setTarget((cur) => cur || defaultPrinter(list)?.name || "");
      })
      .catch(() => setPrinters([]));
  }, [result]);

  const none = printers.length === 0;
  const attention = none || !result.sent || !!sendError;
  const changed = target !== "" && target !== sentTo;

  useEffect(() => {
    if (attention || touched) return;
    const id = window.setTimeout(onClose, AUTO_CLOSE_MS);
    return () => window.clearTimeout(id);
  }, [attention, touched, onClose]);

  const headline = useMemo(() => {
    if (sentTo) return `Enviado a ${sentTo}`;
    if (result.handoff) return "Documento abierto en el visor";
    return "Documento generado";
  }, [sentTo, result.handoff]);

  async function send() {
    if (!target || sending) return;
    setSending(true);
    setSendError("");
    setTouched(true);
    try {
      const res = await ticketApi.sendTo(result.printId, target);
      setSentTo(res.printer);
    } catch (e) {
      setSendError(ticketErrorText(toAppError(e)));
    } finally {
      setSending(false);
    }
  }

  async function open() {
    try {
      await ticketApi.openDocument(result.printId);
    } catch (e) {
      setSendError(ticketErrorText(toAppError(e)));
      setTouched(true);
    }
  }

  return (
    <div className="overlay tk-overlay" role="dialog" aria-modal="true"
         aria-label="Resultado de la impresión">
      <div className="dialog pr-dialog" ref={panelRef} tabIndex={-1}>
        <header className="pr-head">
          <span className={`pr-mark ${attention ? "is-warn" : "is-ok"}`} aria-hidden>
            <PrinterIcon size={22} />
          </span>
          <div>
            <h2>Ticket Nº {result.number}</h2>
            <p className="muted">
              <span className="mono">{result.plate || result.ticket}</span> · {formatLabel(result.format)}
            </p>
          </div>
        </header>

        <div className={`pr-step ${attention ? "is-warn" : "is-ok"}`}>
          <span aria-hidden>{attention ? "!" : "✓"}</span>
          <div>
            <strong>{headline}</strong>
            <p className="muted">
              El comprobante no se guarda en el equipo: se puede volver a abrir
              desde el historial de impresiones.
            </p>
          </div>
        </div>

        <div className="pr-printerbar">
          <PrinterSelect
            printers={printers}
            value={target}
            onChange={(name) => { setTarget(name); setTouched(true); }}
            disabled={sending}
          />
          {!none && changed && (
            <button className="btn-primary pr-send" onClick={send} disabled={sending}>
              <PrinterIcon size={15} />
              {sending ? "Enviando…" : "Enviar"}
            </button>
          )}
        </div>

        <div className="pr-scroll">
          {sendError && (
            <div className="pr-note is-warn">
              <strong>No se pudo entregar a la impresora</strong>
              <p>{sendError}</p>
              <p>Elige otra impresora, o abre el documento e imprímelo desde el visor.</p>
            </div>
          )}

          {!none && !changed && sentTo && (
            <p className="pr-hint">
              Cambia de impresora en el desplegable para reenviar el mismo comprobante.
              No consume un número de impresión nuevo.
            </p>
          )}

          <div className="pr-actions">
            <button className="btn-ghost btn-sm" onClick={open}>
              <ExternalIcon size={14} /> Abrir el documento
            </button>
            <button className="btn-ghost btn-sm" onClick={onRetry} disabled={sending}>
              Imprimir en otro formato
            </button>
          </div>
        </div>

        <footer className="actions pr-foot">
          <span className="pr-hint">
            {attention || touched
              ? "El ticket ya está registrado con este número."
              : "Se cerrará solo en unos segundos."}
          </span>
          <button className="btn-primary" onClick={onClose} disabled={sending}>Listo</button>
        </footer>
      </div>
    </div>
  );
}