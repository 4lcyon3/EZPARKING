import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  supportApi, supportErrorText, toAppError, formatBytes, formatWhen,
  telHref, type Contact, type SupportPackage, type SupportReport,
} from "./api";
import "./diagnostics.css";
import { manualApi } from "../manual/api";
import { useDialog } from "../../lib/useDialog";

const OP = "admin";
const TOAST_MS = 6500;
const NOTE_MAX = 1000;

type Toast = { id: number; level: "ok" | "warn" | "bad"; text: string; sticky: boolean };

export function DiagnosticsPanel() {
  const [contact, setContact] = useState<Contact | null>(null);
  const [packages, setPackages] = useState<SupportPackage[]>([]);
  const [note, setNote] = useState("");
  const [creating, setCreating] = useState(false);
  const [report, setReport] = useState<SupportReport | null>(null);
  const [removing, setRemoving] = useState<SupportPackage | null>(null);
  const [busyRemove, setBusyRemove] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState("");
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [manualBusy, setManualBusy] = useState<"pdf" | "txt" | null>(null);

  const toastId = useRef(0);
  const removeRef = useDialog<HTMLDivElement>({
    active: !!removing,
    onEscape: busyRemove ? undefined : () => setRemoving(null),
  });

  const push = useCallback((lvl: "ok" | "warn" | "bad", text: string) => {
    toastId.current += 1;
    const t: Toast = { id: toastId.current, level: lvl, text, sticky: lvl === "bad" };
    setToasts((cur) => [...cur.slice(-3), t]);
  }, []);

  const dropToast = useCallback((id: number) => {
    setToasts((cur) => cur.filter((t) => t.id !== id));
  }, []);

  useEffect(() => {
    const timers = toasts.filter((t) => !t.sticky)
      .map((t) => window.setTimeout(() => dropToast(t.id), TOAST_MS));
    return () => timers.forEach((id) => window.clearTimeout(id));
  }, [toasts, dropToast]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [c, list] = await Promise.all([supportApi.contact(), supportApi.packages()]);
      setContact(c);
      setPackages(list);
      setError("");
    } catch (e) {
      setError(supportErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  useEffect(() => {
    if (!copied) return;
    const id = window.setTimeout(() => setCopied(""), 2000);
    return () => window.clearTimeout(id);
  }, [copied]);

  async function copy(key: string, value: string) {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(key);
    } catch {
      push("warn", "No se pudo copiar. Selecciona el texto y cópialo a mano.");
    }
  }

  async function openSupportPage() {
    try {
      await supportApi.openSupportPage();
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    }
  }

  async function createReport() {
    setCreating(true);
    try {
      const res = await supportApi.createReport(note.trim(), OP);
      setReport(res);
      push("ok", `Reporte descargado: ${res.filename}`);
      await load();
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    } finally {
      setCreating(false);
    }
  }

  async function openReport(path: string) {
    try {
      await supportApi.openReport(path);
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    }
  }

  async function openFolder() {
    try {
      await supportApi.openFolder();
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    }
  }

  async function downloadManual(format: "pdf" | "txt") {
    if (manualBusy) return;
    setManualBusy(format);
    try {
      const res = await manualApi.create(format);
      push("ok", `Manual descargado: ${res.filename}`);
      await manualApi.open(res.path);
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    } finally {
      setManualBusy(null);
    }
  }

  async function openLogsFolder() {
    try {
      await supportApi.openLogsFolder();
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    }
  }

  async function confirmRemove() {
    if (!removing) return;
    setBusyRemove(true);
    try {
      await supportApi.removeReport(removing.name, OP);
      push("ok", "Reporte eliminado de la carpeta.");
      setRemoving(null);
      if (report?.filename === removing.name) setReport(null);
      await load();
    } catch (e) {
      push("bad", supportErrorText(toAppError(e)));
    } finally {
      setBusyRemove(false);
    }
  }

  const summaryText = useMemo(() => {
    if (!contact) return "";
    return [
      `Aplicación: ezparking ${contact.version}`,
      `Proveedor: ${contact.vendor || "—"}`,
      `Fecha: ${new Date().toLocaleString()}`,
      "",
      "Qué estaba haciendo:",
      note.trim() || "(describe aquí lo que pasó)",
      "",
      "Adjunto el reporte de soporte descargado desde la aplicación.",
    ].join("\n");
  }, [contact, note]);

  if (loading && !contact) {
    return (
      <div className="dg-skeleton" aria-busy="true">
        <span /><span /><span /><span />
      </div>
    );
  }

  if (!contact) {
    return (
      <div className="dg-alert is-bad">
        <p>{error || "No se pudo abrir Ayuda y soporte."}</p>
        <button className="dg-btn" onClick={load}>Reintentar</button>
      </div>
    );
  }

  const toastLayer = toasts.length > 0 && (
    <div className="dg-toasts" role="region" aria-label="Notificaciones de soporte">
      {toasts.map((t) => (
        <div key={t.id} className={`dg-toast is-${t.level}`} role={t.level === "bad" ? "alert" : "status"}>
          <span className="dg-toast-mark" aria-hidden>
            {t.level === "ok" ? "✓" : t.level === "warn" ? "!" : "✕"}
          </span>
          <p>{t.text}</p>
          <button className="dg-toast-close" onClick={() => dropToast(t.id)} aria-label="Cerrar notificación">×</button>
        </div>
      ))}
    </div>
  );

  return (
    <section className="sp">
      <header className="sp-head">
        <div>
          <h2>Ayuda y soporte</h2>
          <p>
            Si algo no funciona como esperas, cuéntanos qué pasó y descarga un reporte.
            Con ese archivo podemos entender el problema y corregirlo.
          </p>
        </div>
        {contact.hasPage && (
          <div className="sp-head-actions">
            <button className="dg-btn" onClick={openSupportPage}>Abrir página de soporte</button>
          </div>
        )}
      </header>

      {error && (
        <div className="dg-alert is-bad">
          <p>{error}</p>
          <button className="dg-btn" onClick={load}>Reintentar</button>
        </div>
      )}

      <article className="sp-card sp-steps">
        <div className="sp-step">
          <span className="sp-step-n" aria-hidden>1</span>
          <div className="sp-step-body">
            <h3>Cuéntanos qué pasó</h3>
            <p className="sp-hint">
              Con tus palabras: qué intentabas hacer, qué esperabas y qué ocurrió.
              Si puedes, indica la hora aproximada.
            </p>
            <textarea
              className="sp-note"
              rows={4}
              maxLength={NOTE_MAX}
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Ejemplo: sobre las 3 de la tarde intenté cobrar un vehículo y apareció un mensaje que no me dejó continuar."
            />
            <span className="sp-counter">{note.length} / {NOTE_MAX}</span>
          </div>
        </div>

        <div className="sp-step">
          <span className="sp-step-n" aria-hidden>2</span>
          <div className="sp-step-body">
            <h3>Descarga el reporte</h3>
            <p className="sp-hint">
              Se guarda en la carpeta <b>soporte</b>, aparte de tus reportes de caja.
              Incluye tu descripción y los mensajes técnicos de la aplicación.
              <b> No contiene tus cobros, importes ni reportes financieros.</b>
            </p>
            <div className="sp-actions">
              <button className="dg-btn is-primary" onClick={createReport} disabled={creating}>
                {creating ? "Generando…" : "Descargar reporte"}
              </button>
              <button className="dg-btn" onClick={openFolder}>Abrir la carpeta</button>
              <button className="dg-btn" onClick={openLogsFolder}
                      title="Abre la carpeta con el registro técnico de la aplicación">
                Carpeta del registro
              </button>
            </div>
            {report && (
              <div className="sp-ready">
                <span aria-hidden>✓</span>
                <div>
                  <strong>{report.filename}</strong>
                  <span className="sp-hint">Listo para adjuntar al correo.</span>
                </div>
                <button className="dg-btn" onClick={() => openReport(report.path)}>Abrir</button>
              </div>
            )}
          </div>
        </div>

        <div className="sp-step">
          <span className="sp-step-n" aria-hidden>3</span>
          <div className="sp-step-body">
            <h3>Envíaselo a soporte</h3>

            {contact.hasContacts ? (
              <>
                <p className="sp-hint">Adjunta el archivo que acabas de descargar.</p>
                <div className="sp-contact">
                  {contact.email && (
                    <>
                      <a className="sp-email" href={`mailto:${contact.email}`}>{contact.email}</a>
                      <button className="dg-btn" onClick={() => copy("email", contact.email)}>
                        {copied === "email" ? "Copiado ✓" : "Copiar correo"}
                      </button>
                    </>
                  )}
                  {contact.phone && (
                    <>
                      <a className="sp-phone" href={telHref(contact.phone)}>{contact.phone}</a>
                      <button className="dg-btn" onClick={() => copy("phone", contact.phone)}>
                        {copied === "phone" ? "Copiado ✓" : "Copiar teléfono"}
                      </button>
                    </>
                  )}
                  <button className="dg-btn" onClick={() => copy("summary", summaryText)}>
                    {copied === "summary" ? "Copiado ✓" : "Copiar mensaje"}
                  </button>
                </div>
                {contact.hours && <p className="sp-hint">Atención: {contact.hours}</p>}
                {contact.stale && (
                  <p className="sp-hint">
                    Estos datos son la última copia conocida: no se pudo consultar la página
                    de soporte. Si no obtienes respuesta, ábrela para ver los datos vigentes.
                  </p>
                )}
                {contact.hasPage && (
                  <div className="sp-actions">
                    <button className="dg-btn" onClick={openSupportPage}>Ver la página de soporte</button>
                  </div>
                )}
              </>
            ) : contact.hasPage ? (
              <>
                <p className="sp-hint">
                  Los datos de contacto están en la página de soporte, siempre actualizados.
                  Ábrela y adjunta el reporte que descargaste.
                </p>
                <div className="sp-actions">
                  <button className="dg-btn is-primary" onClick={openSupportPage}>
                    Abrir ayuda y soporte
                  </button>
                  <button className="dg-btn" onClick={() => copy("summary", summaryText)}>
                    {copied === "summary" ? "Copiado ✓" : "Copiar mensaje"}
                  </button>
                </div>
              </>
            ) : (
              <div className="dg-alert is-warn">
                <p>
                  Esta instalación todavía no tiene una página de soporte configurada.
                  Contacta a la persona que instaló la aplicación y envíale el reporte
                  que descargaste.
                </p>
              </div>
            )}
          </div>
        </div>
      </article>

      <article className="sp-card">
        <header className="sp-card-head">
          <h3>Reportes descargados · {packages.length}</h3>
          <p className="sp-hint">
            Puedes abrirlos para revisar qué contienen antes de enviarlos, o borrarlos
            cuando ya no los necesites. Borrar un reporte no afecta la aplicación.
          </p>
        </header>

        {packages.length === 0 ? (
          <div className="sp-empty">
            <span aria-hidden>📄</span>
            <p className="sp-empty-title">Aún no has descargado ningún reporte</p>
            <p className="sp-hint">Cuando generes uno, aparecerá aquí con su fecha.</p>
          </div>
        ) : (
          <div className="sp-table-wrap">
            <table className="sp-table">
              <thead>
                <tr>
                  <th>Descargado</th>
                  <th>Archivo</th>
                  <th className="sp-right">Tamaño</th>
                  <th className="sp-center">Acciones</th>
                </tr>
              </thead>
              <tbody>
                {packages.map((p) => (
                  <tr key={p.name}>
                    <td>{formatWhen(p.createdAt)}</td>
                    <td className="sp-name">{p.name}</td>
                    <td className="sp-right">{formatBytes(p.sizeBytes)}</td>
                    <td className="sp-center">
                      <div className="sp-row-actions">
                        <button className="dg-btn is-sm" onClick={() => openReport(p.path)}>Abrir</button>
                        <button className="dg-btn is-sm is-danger-ghost" onClick={() => setRemoving(p)}>
                          Borrar
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </article>

      <article className="sp-card sp-tips">
        <h3>Mientras esperas respuesta</h3>
        <ul>
          <li>La aplicación sigue funcionando: un aviso no impide cobrar ni registrar.</li>
          <li>Tus datos están protegidos por las copias de seguridad automáticas.</li>
          <li>Si algo se cerró de golpe, vuelve a abrir la aplicación y descarga el reporte enseguida.</li>
          <li>
            <button className="dg-link"
                    onClick={() => window.dispatchEvent(new CustomEvent("ezparking:open-guide"))}>
              Abrir la guía de uso
            </button>
          </li>
        </ul>
        <div className="sp-actions" style={{ marginTop: "var(--s3)" }}>
          <button className="dg-btn is-primary" onClick={() => downloadManual("pdf")}
                  disabled={manualBusy !== null}>
            {manualBusy === "pdf" ? "Generando…" : "Descargar el manual (PDF)"}
          </button>
          <button className="dg-btn" onClick={() => downloadManual("txt")}
                  disabled={manualBusy !== null}>
            {manualBusy === "txt" ? "Generando…" : "Versión en texto"}
          </button>
        </div>
      </article>

      {removing && (
        <div className="dg-overlay" role="dialog" aria-modal="true" aria-label="Borrar reporte">
          <div className="dg-dialog" ref={removeRef} tabIndex={-1}>
            <h2>Borrar este reporte</h2>
            <p className="sp-hint">
              Se elimina el archivo <b>{removing.name}</b> de la carpeta soporte.
              La aplicación y tus datos no se modifican.
            </p>
            <div className="dg-dialog-actions">
              <button className="dg-btn" onClick={() => setRemoving(null)} disabled={busyRemove}>Cancelar</button>
              <button className="dg-btn is-danger" onClick={confirmRemove} disabled={busyRemove}>
                {busyRemove ? "Borrando…" : "Borrar reporte"}
              </button>
            </div>
          </div>
        </div>
      )}

      {toastLayer && createPortal(toastLayer, document.body)}
    </section>
  );
}