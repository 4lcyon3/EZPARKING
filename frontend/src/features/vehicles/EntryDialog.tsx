import { useEffect, useMemo, useState } from "react";
import { api, toAppError, type AppError, type Catalog, type Preview, type Stay } from "./api";
import { formatDateTime, formatMoney } from "../../lib/format";
import "./vehicles.css";

const ICONS: Record<string, string> = {
  car: "🚗", suv: "🚙", motorcycle: "🏍️", bike: "🚲", truck: "🚚",
};

type Props = { catalog: Catalog; editing?: Stay; onClose: () => void; onSaved: () => void };

export function EntryDialog({ catalog, editing, onClose, onSaved }: Props) {
  const [typeId, setTypeId] = useState(editing?.vehicleTypeId ?? catalog.types[0]?.id ?? 0);
  const [plate, setPlate] = useState(editing?.plate ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [schemeId, setSchemeId] = useState(editing?.schemeId ?? 0);
  const [quantity, setQuantity] = useState(editing?.quantity ?? 1);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);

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

  async function submit(allowBlacklisted = false) {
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
  }

  return (
    <div className="overlay" role="dialog" aria-modal="true">
      <div className="dialog">
        <h2>{editing ? `Editar ${editing.ticket}` : "Nuevo ingreso"}</h2>

        <label>Tipo de vehículo</label>
        <div className="chips">
          {catalog.types.map((t) => (
            <button key={t.id} className={`chip ${t.id === typeId ? "chip-on" : ""}`} onClick={() => setTypeId(t.id)}>
              <span aria-hidden>{ICONS[t.iconKey] ?? "🚘"}</span> {t.name}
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

        {error && (
          <div className={`alert ${error.code === "BLACKLIST" ? "alert-warn" : "alert-error"}`}>
            <p>{error.message}</p>
            {error.code === "BLACKLIST" && (
              <button className="btn-warn" onClick={() => submit(true)} disabled={busy}>
                Registrar de todos modos
              </button>
            )}
          </div>
        )}

        <div className="actions">
          <button className="btn-ghost" onClick={onClose}>Cancelar</button>
          <button className="btn-primary" onClick={() => submit()} disabled={busy || !schemeId}>
            {editing ? "Guardar cambios" : "Registrar ingreso"}
          </button>
        </div>
      </div>
    </div>
  );
}