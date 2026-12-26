import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { api, toAppError, type AppError, type Catalog, type Preview, type Stay } from "./api";
import { formatDateTime, formatMoney } from "../../lib/format";
import "./vehicles.css";
import "./out-of-hours.css";
import { Icon } from "@/components/Icon";

type Props = { catalog: Catalog; editing?: Stay; onClose: () => void; onSaved: () => void };

const OOH_MESSAGE =
  "Se está registrando un vehículo fuera del horario laboral de la empresa. Esto se guardará como fuera del horario laboral.";

export function EntryDialog({ catalog, editing, onClose, onSaved }: Props) {
  const [typeId, setTypeId] = useState(editing?.vehicleTypeId ?? catalog.types[0]?.id ?? 0);
  const [plate, setPlate] = useState(editing?.plate ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [schemeId, setSchemeId] = useState(editing?.schemeId ?? 0);
  const [quantity, setQuantity] = useState(editing?.quantity ?? 1);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);
  const [checking, setChecking] = useState(false);

  // Confirmación de horario: capa propia con Cancelar y Confirmar.
  const [outPrompt, setOutPrompt] = useState<Preview | null>(null);
  const [ackOutOfHours, setAckOutOfHours] = useState(false);
  const promptRef = useRef<HTMLDivElement>(null);

  const type = catalog.types.find((t) => t.id === typeId);
  const schemes = useMemo(
    () => catalog.schemes.filter((s) => s.vehicleTypeId === 0 || s.vehicleTypeId === typeId),
    [catalog.schemes, typeId],
  );

  useEffect(() => {
    if (!schemes.some((s) => s.id === schemeId)) setSchemeId(schemes[0]?.id ?? 0);
  }, [schemes, schemeId]);

  const request = useMemo(() => ({
    vehicleTypeId: typeId, plate, description, schemeId, quantity,
  }), [typeId, plate, description, schemeId, quantity]);

  // Vista previa con rebote: evita una llamada por cada tecla.
  useEffect(() => {
    if (!schemeId) return;
    const id = setTimeout(() => {
      api.preview(request).then(setPreview).catch(() => setPreview(null));
    }, 250);
    return () => clearTimeout(id);
  }, [request, schemeId]);

  const outOfHours = !editing && !!preview?.outOfHours;

  const doRegister = useCallback(async (allowBlacklisted: boolean) => {
    setBusy(true);
    setError(null);
    try {
      if (editing) await api.edit({ ...request, allowBlacklisted, stayId: editing.id });
      else await api.register({ ...request, allowBlacklisted });
      onSaved();
      onClose();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }, [request, editing, onSaved, onClose]);

  // El aviso no puede depender solo del preview rebotado: si esa llamada aún
  // no llegó o falló, el vehículo se registraría sin advertencia. Se consulta
  // el estado real en el momento de pulsar.
  async function handleSubmit() {
    if (busy || checking) return;
    if (editing || ackOutOfHours) { await doRegister(false); return; }

    setChecking(true);
    setError(null);
    let hold = false;
    try {
      const fresh = await api.preview(request);
      setPreview(fresh);
      if (fresh.outOfHours) {
        setOutPrompt(fresh);
        hold = true;
      }
    } catch {
      // Si la consulta falla no se bloquea el registro: el backend marca la
      // incidencia igualmente y el error real aparecerá al registrar.
    } finally {
      setChecking(false);
    }
    if (!hold) await doRegister(false);
  }

  function confirmOutOfHours() {
    setAckOutOfHours(true);
    setOutPrompt(null);
    void doRegister(false);
  }

  useEffect(() => {
    if (!outPrompt) return;
    promptRef.current?.focus();
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape" && !busy) { e.preventDefault(); setOutPrompt(null); }
      if (e.key !== "Tab" || !promptRef.current) return;
      const nodes = Array.from(
        promptRef.current.querySelectorAll<HTMLElement>("button:not([disabled])"),
      );
      if (nodes.length === 0) return;
      const first = nodes[0];
      const last = nodes[nodes.length - 1];
      if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [outPrompt, busy]);

  const prompt = outPrompt && (
    <div className="ooh-scrim" role="alertdialog" aria-modal="true"
         aria-labelledby="ooh-title"
         onMouseDown={(e) => { if (e.target === e.currentTarget && !busy) setOutPrompt(null); }}>
      <div className="ooh-dialog" ref={promptRef} tabIndex={-1}>
        <div className="ooh-head">
          <span className="ooh-head-mark" aria-hidden>🕒</span>
          <h2 id="ooh-title">Ingreso fuera de horario</h2>
        </div>

        <p className="ooh-lead">{OOH_MESSAGE}</p>

        <dl className="ooh-facts">
          <div>
            <dt>Día</dt>
            <dd>{outPrompt.hoursDay || "—"}</dd>
          </div>
          <div>
            <dt>Horario</dt>
            <dd>{outPrompt.hoursWindow || "—"}</dd>
          </div>
          <div>
            <dt>Hora del ingreso</dt>
            <dd>{outPrompt.hoursAt || "—"}</dd>
          </div>
        </dl>

        <div className="ooh-consequence">
          <span aria-hidden>⚠️</span>
          <p>
            El vehículo quedará señalado en rojo como <b>Fuera de horario</b> en el
            listado y en los avisos, para su revisión. Puedes continuar o cancelar
            y ajustar el horario en Configuración.
          </p>
        </div>

        <div className="ooh-actions">
          <button className="ooh-btn" onClick={() => setOutPrompt(null)} disabled={busy}>
            Cancelar
          </button>
          <button className="ooh-btn is-warn" onClick={confirmOutOfHours} disabled={busy}>
            {busy ? "Registrando…" : "Confirmar registro"}
          </button>
        </div>
      </div>
    </div>
  );

  return (
    <div className="overlay" role="dialog" aria-modal="true">
      <div className="dialog">
        <h2>{editing ? `Editar ${editing.ticket}` : "Nuevo ingreso"}</h2>

        <label>Tipo de vehículo</label>
        <div className="chips">
          {catalog.types.map((t) => (
            <button key={t.id} className={`chip ${t.id === typeId ? "chip-on" : ""}`} onClick={() => setTypeId(t.id)}>
              <Icon name={t.iconKey} size={22} />
              <span>{t.name}</span>
            </button>
          ))}
        </div>

        <label>Placa {type?.requiresPlate ? "" : "(opcional)"}</label>
        <input value={plate} onChange={(e) => setPlate(e.target.value.toUpperCase())}
               placeholder={type?.requiresPlate ? "ABC-123" : "Sin placa"} autoFocus />

        <label>Tarifa</label>
        <select value={schemeId} onChange={(e) => setSchemeId(Number(e.target.value))}>
          {schemes.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
        </select>

        {schemes.find((s) => s.id === schemeId)?.allowsQuantity && (
          <>
            <label>Cantidad contratada</label>
            <input type="number" min={1} value={quantity} onChange={(e) => setQuantity(Number(e.target.value))} />
          </>
        )}

        <label>Descripción (opcional)</label>
        <input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Color, marca, señas" />

        {preview?.hasCoverage && (
          <div className="preview">
            <strong>Cobertura hasta {formatDateTime(preview.coverageUntil)}</strong>
            <span>{formatMoney(preview.contractedMinor, preview.currency, catalog.minorDigits)} contratado</span>
          </div>
        )}

        {outOfHours && (
          <div className="ooh-notice" role="status">
            <span className="ooh-notice-icon" aria-hidden>🕒</span>
            <div className="ooh-notice-body">
              <strong>{OOH_MESSAGE}</strong>
              <span className="ooh-notice-meta">
                {preview?.hoursDay} · horario {preview?.hoursWindow} · ahora {preview?.hoursAt}
              </span>
            </div>
          </div>
        )}

        {error && (
          <div className={`alert ${error.code === "BLACKLIST" ? "alert-warn" : "alert-error"}`}>
            <p>{error.message}</p>
            {error.code === "BLACKLIST" && (
              <button className="btn-warn" onClick={() => doRegister(true)} disabled={busy}>
                Registrar de todos modos
              </button>
            )}
          </div>
        )}

        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-primary" onClick={handleSubmit}
                  disabled={busy || checking || !schemeId}>
            {checking ? "Comprobando…" : busy ? "Registrando…" : editing ? "Guardar cambios" : "Registrar ingreso"}
          </button>
        </div>
      </div>

      {prompt && createPortal(prompt, document.body)}
    </div>
  );
}