import { useCallback, useEffect, useMemo, useState } from "react";
import {
  tariffApi, tariffErrorText, toAppError, blankTier, reindex, template,
  fromMinor, toMinor, UNITS, type AppError, type PreviewResult, type SchemeView, type Tier,
} from "./api";
import { api, type VehicleType } from "../vehicles/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import "./tariffs.css";

type Props = {
  scheme: SchemeView | null;
  onClose: () => void;
  onSaved: (message: string) => void;
};

export function TariffEditor({ scheme, onClose, onSaved }: Props) {
  const [types, setTypes] = useState<VehicleType[]>([]);
  const [currency, setCurrency] = useState("PEN");
  const [digits, setDigits] = useState(2);

  const [name, setName] = useState(scheme?.name ?? "");
  const [typeId, setTypeId] = useState(scheme?.vehicleTypeId ?? 0);
  const [unit, setUnit] = useState(scheme?.unit ?? "HORA");
  const [allowsQty, setAllowsQty] = useState(scheme?.allowsQuantity ?? false);
  const [tiers, setTiers] = useState<Tier[]>(scheme?.tiers?.length ? reindex(scheme.tiers) : template("hora"));

  const [stayHours, setStayHours] = useState(2);
  const [stayMins, setStayMins] = useState(0);
  const [quantity, setQuantity] = useState(1);
  const [preview, setPreview] = useState<PreviewResult | null>(null);
  const [previewError, setPreviewError] = useState("");

  const [error, setError] = useState<AppError | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.catalog().then((c) => {
      setTypes(c.types);
      setCurrency(c.currency);
      setDigits(c.minorDigits);
    }).catch((e) => setError(toAppError(e)));
  }, []);

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape" && !busy) onClose(); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [busy, onClose]);

  const hasBlock = useMemo(() => tiers.some((t) => t.kind === "BLOQUE"), [tiers]);
  const stayMinutes = stayHours * 60 + stayMins;

  // La vista previa usa el motor real del backend: cero lógica de precios aquí.
  const runPreview = useCallback(async () => {
    try {
      const res = await tariffApi.preview(reindex(tiers), stayMinutes, hasBlock ? quantity : 1);
      setPreview(res);
      setPreviewError("");
      if (res.currency) setCurrency(res.currency);
      setDigits(res.digits);
    } catch (e) {
      setPreview(null);
      setPreviewError(tariffErrorText(toAppError(e)));
    }
  }, [tiers, stayMinutes, quantity, hasBlock]);

  useEffect(() => {
    const id = setTimeout(runPreview, 260);
    return () => clearTimeout(id);
  }, [runPreview]);

  function patch(i: number, changes: Partial<Tier>) {
    setTiers((prev) => prev.map((t, k) => (k === i ? { ...t, ...changes } : t)));
  }

  function move(i: number, delta: number) {
    setTiers((prev) => {
      const next = [...prev];
      const j = i + delta;
      if (j < 0 || j >= next.length) return prev;
      [next[i], next[j]] = [next[j], next[i]];
      return reindex(next);
    });
  }

  function remove(i: number) {
    setTiers((prev) => reindex(prev.filter((_, k) => k !== i)));
  }

  function add(kind: "BLOQUE" | "RECURRENTE") {
    setTiers((prev) => reindex([...prev, blankTier(kind)]));
  }

  async function save() {
    setBusy(true);
    setError(null);
    try {
      const res = await tariffApi.save({
        schemeId: scheme?.id ?? 0,
        name: name.trim(),
        vehicleTypeId: typeId,
        unit,
        allowsQuantity: hasBlock && allowsQty,
        tiers: reindex(tiers),
        operator: "admin",
      });
      onSaved(res.newVersion
        ? `${name.trim()} · versión ${res.versionNum} publicada`
        : `${name.trim()} · sin cambios en los tramos`);
      onClose();
    } catch (e) {
      setError(toAppError(e));
    } finally {
      setBusy(false);
    }
  }

  const step = digits === 0 ? "1" : digits === 3 ? "0.001" : "0.01";

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Editor de tarifa">
      <div className="dialog tariff-dialog">
        <header className="tariff-head">
          <h2>{scheme ? `Editar tarifa · v${scheme.versionNum}` : "Nueva tarifa"}</h2>
          <button className="dialog-close" onClick={onClose} disabled={busy}
                  aria-label="Cerrar editor" title="Cerrar">×</button>
        </header>

        <div className="tariff-basics">
          <div className="field">
            <label htmlFor="tf-name">Nombre</label>
            <input id="tf-name" value={name} onChange={(e) => setName(e.target.value)}
                   placeholder="Nocturna, Por día, Fin de semana…" autoFocus />
          </div>
          <div className="field">
            <label htmlFor="tf-type">Tipo de vehículo</label>
            <select id="tf-type" value={typeId} onChange={(e) => setTypeId(Number(e.target.value))}>
              <option value={0}>Todos los tipos</option>
              {types.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
            </select>
          </div>
          <div className="field">
            <label htmlFor="tf-unit">Unidad de contratación</label>
            <select id="tf-unit" value={unit} onChange={(e) => setUnit(e.target.value)}>
              {UNITS.map((u) => <option key={u.value} value={u.value}>{u.label}</option>)}
            </select>
          </div>
        </div>

        <div className="tariff-templates">
          <span className="field-label">Empezar desde una plantilla</span>
          <div className="chips">
            <button className="chip" onClick={() => { setTiers(template("hora")); setUnit("HORA"); }}>Por hora</button>
            <button className="chip" onClick={() => { setTiers(template("dia")); setUnit("DIA"); setAllowsQty(true); }}>Por día</button>
            <button className="chip" onClick={() => { setTiers(template("noche")); setUnit("NOCHE"); setAllowsQty(true); }}>Nocturna</button>
            <button className="chip" onClick={() => { setTiers(template("fraccion")); setUnit("HORA"); }}>Fracción proporcional</button>
          </div>
        </div>

        {hasBlock && (
          <label className="switch tariff-qty">
            <input type="checkbox" checked={allowsQty} onChange={(e) => setAllowsQty(e.target.checked)} />
            <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
            <span className="switch-text">Permitir elegir cantidad al ingresar (2 noches, 3 días…)</span>
          </label>
        )}

        <section className="tariff-tiers">
          <div className="tariff-section-head">
            <h3>Tramos, en orden de aplicación</h3>
            <div className="row-actions">
              <button className="btn-ghost btn-sm" onClick={() => add("BLOQUE")}>+ Bloque</button>
              <button className="btn-ghost btn-sm" onClick={() => add("RECURRENTE")}>+ Recurrente</button>
            </div>
          </div>

          {tiers.map((t, i) => (
            <article key={i} className="tier-card">
              <div className="tier-head">
                <span className="tier-index">{i + 1}</span>
                <select value={t.kind} aria-label={`Tipo del tramo ${i + 1}`}
                        onChange={(e) => patch(i, { ...blankTier(e.target.value as Tier["kind"]), order: t.order })}>
                  <option value="BLOQUE">Bloque</option>
                  <option value="RECURRENTE">Recurrente</option>
                </select>
                <div className="tier-order">
                  <button className="btn-ghost btn-sm" onClick={() => move(i, -1)} disabled={i === 0}
                          aria-label="Subir tramo">↑</button>
                  <button className="btn-ghost btn-sm" onClick={() => move(i, 1)} disabled={i === tiers.length - 1}
                          aria-label="Bajar tramo">↓</button>
                  <button className="btn-ghost btn-sm btn-danger-ghost" onClick={() => remove(i)}
                          aria-label="Quitar tramo">×</button>
                </div>
              </div>

              {t.kind === "BLOQUE" ? (
                <div className="tier-grid">
                  <div className="field">
                    <label>Límite</label>
                    <select value={t.limitMode} onChange={(e) => patch(i, { limitMode: e.target.value })}>
                      <option value="MINUTOS">Duración en minutos</option>
                      <option value="HORA_FIJA">Hora del reloj</option>
                    </select>
                  </div>
                  {t.limitMode === "HORA_FIJA" ? (
                    <>
                      <div className="field">
                        <label>Hora local</label>
                        <input type="time" value={t.limitClockLocal}
                               onChange={(e) => patch(i, { limitClockLocal: e.target.value })} />
                      </div>
                      <label className="switch tier-flag">
                        <input type="checkbox" checked={t.forceNextDay}
                               onChange={(e) => patch(i, { forceNextDay: e.target.checked })} />
                        <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
                        <span className="switch-text">Forzar día siguiente</span>
                      </label>
                    </>
                  ) : (
                    <div className="field">
                      <label>Minutos</label>
                      <input type="number" min={1} value={t.limitMinutes}
                             onChange={(e) => patch(i, { limitMinutes: Number(e.target.value) })} />
                    </div>
                  )}
                  <div className="field">
                    <label>Precio ({currency})</label>
                    <input type="number" min={0} step={step} value={fromMinor(t.priceMinor, digits)}
                           onChange={(e) => patch(i, { priceMinor: toMinor(e.target.value, digits) })} />
                  </div>
                  <label className="switch tier-flag">
                    <input type="checkbox" checked={t.repeat}
                           onChange={(e) => patch(i, { repeat: e.target.checked })} />
                    <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
                    <span className="switch-text">Repetir hasta agotar el tiempo</span>
                  </label>
                </div>
              ) : (
                <div className="tier-grid">
                  <div className="field">
                    <label>Cada (minutos)</label>
                    <input type="number" min={1} value={t.unitMinutes}
                           onChange={(e) => patch(i, { unitMinutes: Number(e.target.value) })} />
                  </div>
                  <div className="field">
                    <label>Precio por unidad ({currency})</label>
                    <input type="number" min={0} step={step} value={fromMinor(t.priceMinor, digits)}
                           onChange={(e) => patch(i, { priceMinor: toMinor(e.target.value, digits) })} />
                  </div>
                  <div className="field">
                    <label>Fracción</label>
                    <select value={t.fraction} onChange={(e) => patch(i, { fraction: e.target.value })}>
                      <option value="INICIADA_COMPLETA">Unidad iniciada se cobra completa</option>
                      <option value="PROPORCIONAL">Proporcional al tiempo usado</option>
                    </select>
                  </div>
                </div>
              )}
            </article>
          ))}

          {tiers.length === 0 && (
            <p className="muted">Agrega al menos un tramo. El último debe cubrir todo el tiempo restante.</p>
          )}
        </section>

        <section className="tariff-preview">
          <div className="tariff-section-head">
            <h3>Vista previa con el motor real</h3>
            <span className="muted">nada se guarda al previsualizar</span>
          </div>
          <div className="preview-controls">
            <div className="field">
              <label>Horas</label>
              <input type="number" min={0} value={stayHours} onChange={(e) => setStayHours(Number(e.target.value))} />
            </div>
            <div className="field">
              <label>Minutos</label>
              <input type="number" min={0} max={59} value={stayMins} onChange={(e) => setStayMins(Number(e.target.value))} />
            </div>
            {hasBlock && (
              <div className="field">
                <label>Cantidad</label>
                <input type="number" min={1} value={quantity} onChange={(e) => setQuantity(Number(e.target.value))} />
              </div>
            )}
          </div>

          {previewError ? (
            <p className="preview-pending">{previewError}</p>
          ) : preview ? (
            <>
              <strong className="preview-total tabular">
                {formatMoney(preview.totalMinor, currency, digits)}
              </strong>
              <ul className="preview-list">
                {preview.segments.map((s) => (
                  <li key={`${s.order}-${s.note}`}>
                    <span>{s.note}{s.units > 1 ? ` × ${s.units}` : ""}</span>
                    <span className="tabular">{formatMoney(s.amountMinor, currency, digits)}</span>
                  </li>
                ))}
                {preview.segments.length === 0 && <li><span>Sin tiempo facturable</span></li>}
              </ul>
              {preview.hasCover && (
                <p className="muted">Cobertura contratada hasta {formatDateTime(preview.coverUntil)}</p>
              )}
            </>
          ) : (
            <p className="muted">Calculando…</p>
          )}
        </section>

        {error && (
          <div className="alert alert-error"><p>{tariffErrorText(error)}</p></div>
        )}

        <p className="tariff-note">
          Al guardar se publica una <b>versión nueva</b>. Los vehículos ya ingresados siguen
          cobrándose con la versión que se les vendió; este cambio aplica a los ingresos futuros.
        </p>

        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-primary" onClick={save} disabled={busy || name.trim() === "" || tiers.length === 0}>
            {busy ? "Publicando…" : scheme ? "Publicar cambios" : "Crear tarifa"}
          </button>
        </div>
      </div>
    </div>
  );
}