import { useCallback, useEffect, useMemo, useState } from "react";
import { createPortal } from "react-dom";
import { api, toAppError, type AppError, type Catalog, type Preview, type Stay } from "./api";
import { formatDateTime, formatMoney } from "../../lib/format";
import { useDialog } from "../../lib/useDialog";
import "./vehicles.css";
import "./out-of-hours.css";
import { Icon } from "@/components/Icon";

type Props = { catalog: Catalog; editing?: Stay; onClose: () => void; onSaved: () => void };

const OOH_MESSAGE =
  "Se está registrando un vehículo fuera del horario laboral de la empresa. Se guardará como fuera del horario laboral.";

export function EntryDialog({ catalog, editing, onClose, onSaved }: Props) {
  const [typeId, setTypeId] = useState(editing?.vehicleTypeId ?? catalog.types[0]?.id ?? 0);
  const [plate, setPlate] = useState(editing?.plate ?? "");
  const [plateTouched, setPlateTouched] = useState(false);
  const [description, setDescription] = useState(editing?.description ?? "");
  const [schemeId, setSchemeId] = useState(editing?.schemeId ?? 0);
  const [quantity, setQuantity] = useState(editing?.quantity ?? 1);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);
  const [checking, setChecking] = useState(false);

  const [outPrompt, setOutPrompt] = useState<Preview | null>(null);
  const [ackOutOfHours, setAckOutOfHours] = useState(false);

  // Dos capas, un solo foco: el formulario cede el atrapado mientras el aviso
  // de horario está encima, y lo recupera al cerrarse.
  const formRef = useDialog<HTMLDivElement>({
    active: !outPrompt,
    onEscape: busy ? undefined : onClose,
  });
  const promptRef = useDialog<HTMLDivElement>({
    active: !!outPrompt,
    onEscape: busy ? undefined : () => setOutPrompt(null),
    initialFocus: "panel",
    blockShortcuts: true,
  });

  const type = catalog.types.find((t) => t.id === typeId);
  const schemes = useMemo(
    () => catalog.schemes.filter((s) => s.vehicleTypeId === 0 || s.vehicleTypeId === typeId),
    [catalog.schemes, typeId],
  );
  const scheme = schemes.find((s) => s.id === schemeId);

  useEffect(() => {
    if (!schemes.some((s) => s.id === schemeId)) setSchemeId(schemes[0]?.id ?? 0);
  }, [schemes, schemeId]);

  const request = useMemo(() => ({
    vehicleTypeId: typeId, plate, description, schemeId, quantity,
  }), [typeId, plate, description, schemeId, quantity]);

  useEffect(() => {
    if (!schemeId) return;
    const id = setTimeout(() => {
      api.preview(request).then(setPreview).catch(() => setPreview(null));
    }, 250);
    return () => clearTimeout(id);
  }, [request, schemeId]);

  const outOfHours = !editing && !!preview?.outOfHours;

  // Validación antes del viaje al backend. Son las mismas reglas que exige el
  // dominio; comprobarlas aquí evita un ida y vuelta para saber que falta la
  // placa. El motivo se explica junto al campo que lo causa y en el tooltip del
  // botón: repetirlo bajo las acciones solo alargaba el diálogo sin aportar.
  const plateMissing = !!type?.requiresPlate && plate.trim() === "";
  const quantityInvalid = !!scheme?.allowsQuantity && (!Number.isFinite(quantity) || quantity < 1);
  const noScheme = !schemeId;
  const canSubmit = !noScheme && !plateMissing && !quantityInvalid;

  const blockReason = noScheme
    ? "Elige una tarifa para continuar."
    : plateMissing
      ? "Este tipo de vehículo requiere placa."
      : quantityInvalid
        ? "La cantidad contratada debe ser al menos 1."
        : "";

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
  // no llegó o falló, el vehículo se registraría sin advertencia.
  async function handleSubmit() {
    if (busy || checking) return;
    setPlateTouched(true);
    if (!canSubmit) return;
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

  const prompt = outPrompt && (
    <div className="ooh-scrim" role="alertdialog" aria-modal="true" aria-labelledby="ooh-title"
         onMouseDown={(e) => { if (e.target === e.currentTarget && !busy) setOutPrompt(null); }}>
      <div className="ooh-dialog" ref={promptRef} tabIndex={-1}>
        <div className="ooh-head">
          <span className="ooh-head-mark" aria-hidden>🕒</span>
          <h2 id="ooh-title">Ingreso fuera de horario</h2>
        </div>

        <p className="ooh-lead">{OOH_MESSAGE}</p>

        <dl className="ooh-facts">
          <div><dt>Día</dt><dd>{outPrompt.hoursDay || "—"}</dd></div>
          <div><dt>Horario</dt><dd>{outPrompt.hoursWindow || "—"}</dd></div>
          <div><dt>Hora del ingreso</dt><dd>{outPrompt.hoursAt || "—"}</dd></div>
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
    <div className="overlay" role="dialog" aria-modal="true" aria-labelledby="entry-title">
      <div className="dialog" ref={formRef}>
        <h2 id="entry-title">{editing ? `Editar ${editing.ticket}` : "Nuevo ingreso"}</h2>

        <label>Tipo de vehículo</label>
        <div className="chips">
          {catalog.types.map((t) => (
            <button key={t.id} className={`chip ${t.id === typeId ? "chip-on" : ""}`}
                    onClick={() => setTypeId(t.id)} aria-pressed={t.id === typeId}>
              <Icon name={t.iconKey} size={22} />
              <span>{t.name}</span>
            </button>
          ))}
        </div>

        <label htmlFor="entry-plate">Placa {type?.requiresPlate ? "" : "(opcional)"}</label>
        <input id="entry-plate" value={plate} autoFocus
               className={plateMissing && plateTouched ? "is-invalid" : ""}
               aria-invalid={plateMissing && plateTouched}
               aria-describedby={plateMissing ? "entry-plate-note" : undefined}
               onBlur={() => setPlateTouched(true)}
               onChange={(e) => setPlate(e.target.value.toUpperCase())}
               placeholder={type?.requiresPlate ? "ABC-123" : "Sin placa"} />
        {plateMissing && (
          <span id="entry-plate-note"
                className={`field-note ${plateTouched ? "is-error" : ""}`} role="status">
            Este tipo de vehículo requiere placa.
          </span>
        )}

        <label htmlFor="entry-scheme">Tarifa</label>
        <select id="entry-scheme" value={schemeId} onChange={(e) => setSchemeId(Number(e.target.value))}>
          {schemes.length === 0 && <option value={0}>Sin tarifas para este tipo</option>}
          {schemes.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
        </select>
        {noScheme && (
          <span className="field-note is-error" role="status">
            Este tipo no tiene tarifa activa. Créale una en el módulo Tarifas.
          </span>
        )}

        {scheme?.allowsQuantity && (
          <>
            <label htmlFor="entry-qty">Cantidad contratada</label>
            <input id="entry-qty" type="number" min={1} value={quantity}
                   className={quantityInvalid ? "is-invalid" : ""}
                   aria-invalid={quantityInvalid}
                   onChange={(e) => setQuantity(Number(e.target.value))} />
            {quantityInvalid && (
              <span className="field-note is-error" role="status">Debe ser al menos 1.</span>
            )}
          </>
        )}

        <label htmlFor="entry-desc">Descripción (opcional)</label>
        <input id="entry-desc" value={description}
               onChange={(e) => setDescription(e.target.value)} placeholder="Color, marca, señas" />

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
                  disabled={busy || checking || !canSubmit}
                  title={canSubmit ? undefined : blockReason}>
            {checking ? "Comprobando…" : busy ? "Registrando…" : editing ? "Guardar cambios" : "Registrar ingreso"}
          </button>
        </div>
      </div>

      {prompt && createPortal(prompt, document.body)}
    </div>
  );
}