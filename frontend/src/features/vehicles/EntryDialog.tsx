import { useEffect, useMemo, useState } from "react";
import { api, toAppError, type AppError, type Catalog, type Preview, type Stay } from "./api";
import { formatDateTime, formatMoney } from "../../lib/format";
import "./vehicles.css";
import "./out-of-hours.css";
import { Icon } from "@/components/Icon";

type Props = { catalog: Catalog; editing?: Stay; onClose: () => void; onSaved: () => void };

const OOH_MESSAGE =
  "Se está registrando un vehículo fuera del horario laboral de la empresa. Se guardará como fuera del horario laboral.";
const SKIP_KEY = "ezparking.ooh.skipConfirm";

function readSkip(): boolean {
  try { return localStorage.getItem(SKIP_KEY) === "1"; } catch { return false; }
}

export function EntryDialog({ catalog, editing, onClose, onSaved }: Props) {
  const [typeId, setTypeId] = useState(editing?.vehicleTypeId ?? catalog.types[0]?.id ?? 0);
  const [plate, setPlate] = useState(editing?.plate ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [schemeId, setSchemeId] = useState(editing?.schemeId ?? 0);
  const [quantity, setQuantity] = useState(editing?.quantity ?? 1);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);

  // Confirmación de horario: por diálogo y persistente ("no volver a mostrar").
  const [ack, setAck] = useState(false);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [dontShow, setDontShow] = useState(false);
  const [skipConfirm, setSkipConfirm] = useState(readSkip);

  const type = catalog.types.find((t) => t.id === typeId);
  const schemes = useMemo(
    () => catalog.schemes.filter((s) => s.vehicleTypeId === 0 || s.vehicleTypeId === typeId),
    [catalog.schemes, typeId],
  );

  useEffect(() => {
    if (!schemes.some((s) => s.id === schemeId)) setSchemeId(schemes[0]?.id ?? 0);
  }, [schemes, schemeId]);

  const request = {
    vehicleTypeId: typeId, plate, description, schemeId, quantity,
    operator: "operador1", allowBlacklisted: false,
  };

  // Vista previa con rebote: evita una llamada por cada tecla.
  useEffect(() => {
    if (!schemeId) return;
    const id = setTimeout(() => {
      api.preview(request).then(setPreview).catch(() => setPreview(null));
    }, 250);
    return () => clearTimeout(id);
  }, [typeId, schemeId, quantity, plate]);

  const outOfHours = !editing && !!preview?.outOfHours;

  async function doRegister() {
    setBusy(true);
    setError(null);
    try {
      if (editing) await api.edit({ ...request, stayId: editing.id });
      else await api.register(request);
      onSaved();
      onClose();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  function handleSubmit() {
    if (busy) return;
    // Aviso previo con Aceptar / Cancelar, salvo que el usuario ya lo haya
    // aceptado en este diálogo o haya pedido no volver a mostrarlo.
    if (outOfHours && !ack && !skipConfirm) {
      setConfirmOpen(true);
      return;
    }
    doRegister();
  }

  function acceptConfirm() {
    if (dontShow) {
      try { localStorage.setItem(SKIP_KEY, "1"); } catch { /* almacenamiento no disponible */ }
      setSkipConfirm(true);
    }
    setAck(true);
    setConfirmOpen(false);
    doRegister();
  }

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
                {preview?.hoursDay} · horario {preview?.hoursWindow}
              </span>
            </div>
          </div>
        )}

        {error && (
          <div className={`alert ${error.code === "BLACKLIST" ? "alert-warn" : "alert-error"}`}>
            <p>{error.message}</p>
            {error.code === "BLACKLIST" && (
              <button className="btn-warn" onClick={() => api.register({ ...request, allowBlacklisted: true }).then(() => { onSaved(); onClose(); }).catch((e) => setError(toAppError(e)))} disabled={busy}>
                Registrar de todos modos
              </button>
            )}
          </div>
        )}

        <div className="actions">
          <button className="btn-ghost" onClick={onClose}>Cancelar</button>
          <button className="btn-primary" onClick={handleSubmit} disabled={busy || !schemeId}>
            {editing ? "Guardar cambios" : "Registrar ingreso"}
          </button>
        </div>
      </div>

      {confirmOpen && (
        <div className="overlay" role="alertdialog" aria-modal="true" aria-label="Confirmar registro fuera de horario">
          <div className="dialog ooh-confirm">
            <h2>Fuera del horario laboral</h2>
            <p>{OOH_MESSAGE}</p>
            <div className="ooh-summary">
              <strong>{preview?.hoursDay}</strong>
              <span className="muted">Horario {preview?.hoursWindow} · ingreso {new Date().toLocaleTimeString()}</span>
            </div>
            <label className="ooh-check">
              <input type="checkbox" checked={dontShow} onChange={(e) => setDontShow(e.target.checked)} />
              No volver a mostrar esta advertencia
            </label>
            <div className="actions">
              <button className="btn-ghost" onClick={() => setConfirmOpen(false)} disabled={busy}>Cancelar</button>
              <button className="btn-primary" onClick={acceptConfirm} disabled={busy}>
                {busy ? "Registrando…" : "Aceptar y registrar"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}