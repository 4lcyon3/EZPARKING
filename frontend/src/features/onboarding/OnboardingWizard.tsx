import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  onboardingApi, onboardingErrorText, toAppError, toMinor,
  HOURS_PRESETS, STEPS,
  type CompleteResult, type Suggestions, type VehicleType,
} from "./api";
import { formatMoney } from "../../lib/format";
import { Icon } from "@/components/Icon";
import "./onboarding.css";

const OP = "admin";

type Form = {
  name: string;
  document: string;
  address: string;
  phone: string;
  country: string;
  timezone: string;
  currency: string;
  minorDigits: number;
  hoursPreset: string;
  vehicleTypeId: number;
  tariffName: string;
  price: string;
  pin: string;
  pinConfirm: string;
};

const EMPTY: Form = {
  name: "", document: "", address: "", phone: "",
  country: "", timezone: "", currency: "", minorDigits: 2,
  hoursPreset: "always", vehicleTypeId: 0, tariffName: "", price: "",
  pin: "", pinConfirm: "",
};

export function OnboardingWizard() {
  const [sug, setSug] = useState<Suggestions | null>(null);
  const [types, setTypes] = useState<VehicleType[]>([]);
  const [form, setForm] = useState<Form>(EMPTY);
  const [step, setStep] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<CompleteResult | null>(null);

  const panelRef = useRef<HTMLDivElement>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [s, t] = await Promise.all([onboardingApi.suggestions(), onboardingApi.vehicleTypes()]);
      setSug(s);
      setTypes(t);
      setForm((f) => ({
        ...f,
        country: s.country,
        timezone: s.timezone,
        currency: s.currency,
        minorDigits: s.minorDigits,
        vehicleTypeId: f.vehicleTypeId || t[0]?.id || 0,
      }));
      setLoadError("");
    } catch (e) {
      setLoadError(onboardingErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  // El asistente es bloqueante: los atajos globales no deben abrir la paleta ni
  // cambiar de módulo por detrás. Se cortan las combinaciones con modificador,
  // salvo las de edición, que el operador sí necesita en los campos.
  useEffect(() => {
    const editing = new Set(["a", "c", "v", "x", "z", "y"]);
    function onKey(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && !editing.has(e.key.toLowerCase())) {
        e.stopPropagation();
      }
    }
    window.addEventListener("keydown", onKey, true);
    return () => window.removeEventListener("keydown", onKey, true);
  }, []);

  // Foco dentro del panel: al entrar y en cada paso.
  useEffect(() => {
    if (loading || done) return;
    const el = panelRef.current?.querySelector<HTMLElement>(
      "input:not([disabled]), select:not([disabled]), button:not([disabled])",
    );
    el?.focus();
  }, [step, loading, done]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key !== "Tab" || !panelRef.current) return;
      const nodes = Array.from(
        panelRef.current.querySelectorAll<HTMLElement>(
          'input:not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled]), a[href]',
        ),
      ).filter((n) => n.offsetParent !== null);
      if (nodes.length === 0) return;
      const first = nodes[0];
      const last = nodes[nodes.length - 1];
      if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const region = useMemo(
    () => sug?.regions.find((r) => r.country === form.country) ?? null,
    [sug, form.country],
  );
  const typeName = types.find((t) => t.id === form.vehicleTypeId)?.name ?? "";
  const priceMinor = toMinor(form.price, form.minorDigits);

  const suggested = useMemo(() => {
    if (!sug) return [];
    const set = new Set(sug.candidates);
    return sug.regions.filter((r) => set.has(r.country));
  }, [sug]);
  const others = useMemo(() => {
    if (!sug) return [];
    const set = new Set(sug.candidates);
    return sug.regions.filter((r) => !set.has(r.country));
  }, [sug]);

  function set<K extends keyof Form>(key: K, value: Form[K]) {
    setForm((f) => ({ ...f, [key]: value }));
    setError("");
  }

  async function chooseCountry(code: string) {
    setError("");
    if (!code) {
      setForm((f) => ({ ...f, country: "", timezone: "", currency: "", price: "" }));
      return;
    }
    try {
      const r = await onboardingApi.resolveCountry(code);
      setForm((f) => ({
        ...f,
        country: r.country, timezone: r.timezone,
        currency: r.currency, minorDigits: r.minorDigits,
        // Cambiar de país cambia la escala del importe. Se limpia para no
        // reinterpretar "5.00" como 5 unidades en una divisa sin decimales.
        price: f.country === r.country ? f.price : "",
      }));
    } catch (e) {
      setError(onboardingErrorText(toAppError(e)));
    }
  }

  function stepValid(index: number): boolean {
    switch (index) {
      case 0: return form.name.trim() !== "";
      case 1: return form.country !== "" && form.timezone !== "" && form.currency !== "";
      case 2: return form.hoursPreset !== "";
      case 3: return form.vehicleTypeId > 0 && priceMinor > 0;
      case 4:
        if (form.pin !== form.pinConfirm) return false;
        return form.pin === "" || (form.pin.length >= 4 && form.pin.length <= 12);
      default: return false;
    }
  }

  function next() {
    if (!stepValid(step)) {
      setError(stepHint(step));
      return;
    }
    setError("");
    setStep((s) => Math.min(STEPS.length - 1, s + 1));
  }

  function back() {
    setError("");
    setStep((s) => Math.max(0, s - 1));
  }

  async function finish() {
    if (!stepValid(4) || busy) return;
    setBusy(true);
    setError("");
    try {
      const res = await onboardingApi.complete({
        name: form.name.trim(), document: form.document.trim(),
        address: form.address.trim(), phone: form.phone.trim(),
        country: form.country, timezone: form.timezone,
        currency: form.currency, minorDigits: form.minorDigits,
        hoursPreset: form.hoursPreset,
        vehicleTypeId: form.vehicleTypeId, tariffName: form.tariffName.trim(),
        priceMinor, unitMinutes: 60,
        pin: form.pin, operator: OP,
      });
      setDone(res);
    } catch (e) {
      setError(onboardingErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  function stepHint(index: number): string {
    switch (index) {
      case 0: return "Escribe el nombre del establecimiento para continuar.";
      case 1: return "Elige el país y la zona horaria.";
      case 2: return "Elige una opción de horario.";
      case 3: return "Elige el tipo de vehículo y un precio por hora mayor que cero.";
      default: return "Los dos PIN deben coincidir y tener entre 4 y 12 caracteres.";
    }
  }

  const panel = (
    <div className="ob-scrim" role="dialog" aria-modal="true" aria-label="Configuración inicial">
      <div className="ob" ref={panelRef}>
        <aside className="ob-side">
          <div className="ob-brand">
            <span className="ob-logo" aria-hidden>e</span>
            <strong>ezparking</strong>
          </div>
          <h1>Ponemos tu estacionamiento a punto</h1>
          <p className="ob-side-note">
            Cinco pasos y queda listo para registrar y cobrar. Nada de esto se puede
            deshacer después sin revisar el historial, así que tómate un momento.
          </p>

          <ol className="ob-steps">
            {STEPS.map((s, i) => (
              <li key={s.key}
                  className={`ob-step ${i === step ? "is-current" : ""} ${i < step ? "is-done" : ""}`}>
                <span className="ob-step-n" aria-hidden>{i < step ? "✓" : i + 1}</span>
                <span className="ob-step-label">{s.label}</span>
              </li>
            ))}
          </ol>

          <p className="ob-side-foot">
            Tus datos quedan en este equipo. Las copias de seguridad se hacen solas.
          </p>
        </aside>

        <section className="ob-body">
          {loading && (
            <div className="ob-skeleton" aria-busy="true"><span /><span /><span /><span /></div>
          )}

          {!loading && loadError && (
            <div className="ob-alert is-bad">
              <p>{loadError}</p>
              <button className="ob-btn" onClick={load}>Reintentar</button>
            </div>
          )}

          {!loading && !loadError && done && (
            <div className="ob-done">
              <span className="ob-done-mark" aria-hidden>✓</span>
              <h2>Todo listo</h2>
              <p>
                <b>{form.name.trim()}</b> queda configurado en {region?.name ?? form.country},
                con {form.currency} y la zona {form.timezone}.
              </p>
              <ul className="ob-done-list">
                <li>
                  Tarifa creada para {typeName}:{" "}
                  <b>{formatMoney(priceMinor, form.currency, form.minorDigits)}</b> por hora.
                </li>
                <li>
                  {done.deletedSchemes.length + done.archivedSchemes.length > 0
                    ? `Se retiraron ${done.deletedSchemes.length + done.archivedSchemes.length} tarifas de ejemplo.`
                    : "No había tarifas de ejemplo que retirar."}
                </li>
                <li>
                  {done.archivedTypes.length > 0
                    ? `Se archivaron ${done.archivedTypes.length} tipos de vehículo que no elegiste. Puedes restaurarlos en Configuración → Tipos de vehículo.`
                    : "No había otros tipos de vehículo que archivar."}
                </li>
                <li>{done.pinConfigured ? "PIN de administrador activado." : "Sin PIN de administrador."}</li>
              </ul>
              {done.fallbackArchived.length > 0 && (
                <p className="ob-hint">
                  {done.fallbackArchived.length} tarifas de ejemplo no se pudieron borrar y
                  quedaron archivadas. No afectan la operación.
                </p>
              )}
              <button className="ob-btn is-primary is-lg" onClick={() => window.location.reload()}>
                Empezar a trabajar
              </button>
              <p className="ob-hint">La pantalla se recargará para tomar la nueva configuración.</p>
            </div>
          )}

          {!loading && !loadError && !done && sug && (
            <>
              <header className="ob-head">
                <span className="ob-count">Paso {step + 1} de {STEPS.length}</span>
                <h2>{titleFor(step)}</h2>
                <p>{subtitleFor(step)}</p>
              </header>

              <div className="ob-fields">
                {step === 0 && (
                  <>
                    <div className="ob-field">
                      <label htmlFor="ob-name">Nombre del establecimiento</label>
                      <input id="ob-name" value={form.name} autoFocus
                             onChange={(e) => set("name", e.target.value)}
                             placeholder="Estacionamiento Central" />
                    </div>
                    <div className="ob-row">
                      <div className="ob-field">
                        <label htmlFor="ob-doc">Documento fiscal <em>opcional</em></label>
                        <input id="ob-doc" value={form.document}
                               onChange={(e) => set("document", e.target.value)} />
                      </div>
                      <div className="ob-field">
                        <label htmlFor="ob-phone">Teléfono <em>opcional</em></label>
                        <input id="ob-phone" value={form.phone}
                               onChange={(e) => set("phone", e.target.value)} />
                      </div>
                    </div>
                    <div className="ob-field">
                      <label htmlFor="ob-address">Dirección <em>opcional</em></label>
                      <input id="ob-address" value={form.address}
                             onChange={(e) => set("address", e.target.value)} />
                    </div>
                    <p className="ob-hint">
                      Estos datos aparecen en los reportes y comprobantes. Puedes cambiarlos
                      después en Configuración.
                    </p>
                  </>
                )}

                {step === 1 && (
                  <>
                    {sug.detected ? (
                      <div className="ob-alert is-ok">
                        <p>Detectamos la zona de tu equipo: <b>{sug.systemTimezone}</b>. Revisa que sea correcta.</p>
                      </div>
                    ) : (
                      <div className="ob-alert is-warn">
                        <p>
                          No pudimos identificar la zona horaria de tu equipo
                          {sug.systemTimezone ? ` (aparece como “${sug.systemTimezone}”)` : ""}.
                          Elige tu país: la divisa y la zona se ajustan solas.
                        </p>
                      </div>
                    )}

                    <div className="ob-field">
                      <label htmlFor="ob-country">País</label>
                      <select id="ob-country" value={form.country}
                              onChange={(e) => chooseCountry(e.target.value)}>
                        <option value="">Elige un país…</option>
                        {suggested.length > 0 && (
                          <optgroup label="Coinciden con la zona de tu equipo">
                            {suggested.map((r) => (
                              <option key={r.country} value={r.country}>{r.name}</option>
                            ))}
                          </optgroup>
                        )}
                        <optgroup label={suggested.length > 0 ? "Todos los demás" : "Países disponibles"}>
                          {others.map((r) => (
                            <option key={r.country} value={r.country}>{r.name}</option>
                          ))}
                        </optgroup>
                      </select>
                    </div>

                    <div className="ob-field">
                      <label htmlFor="ob-tz">Zona horaria</label>
                      <select id="ob-tz" value={form.timezone} disabled={!region}
                              onChange={(e) => set("timezone", e.target.value)}>
                        {!region && <option value="">Elige primero el país</option>}
                        {region?.timezones.map((tz) => (
                          <option key={tz} value={tz}>{tz.replace(/_/g, " ")}</option>
                        ))}
                      </select>
                      <span className="ob-hint">
                        Define la hora de los ingresos y los cortes de tarifa.
                      </span>
                    </div>

                    <div className="ob-locked">
                      <div>
                        <span className="ob-locked-label">Divisa</span>
                        <strong>{form.currency || "—"}</strong>
                      </div>
                      <div>
                        <span className="ob-locked-label">Decimales</span>
                        <strong>{form.currency ? form.minorDigits : "—"}</strong>
                      </div>
                      <p className="ob-hint">
                        Se derivan del país. <b>La divisa queda fija en cuanto registres el
                        primer cobro</b>, para que el historial no mezcle monedas.
                      </p>
                    </div>

                    <div className="ob-field">
                      <label htmlFor="ob-lang">Idioma</label>
                      <select id="ob-lang" value="es" disabled>
                        {sug.languages.map((l) => (
                          <option key={l.code} value={l.code}>{l.label}</option>
                        ))}
                      </select>
                      <span className="ob-hint">{sug.languageNote}</span>
                    </div>
                  </>
                )}

                {step === 2 && (
                  <fieldset className="ob-cards">
                    <legend className="ob-sr">Horario del establecimiento</legend>
                    {HOURS_PRESETS.map((p) => (
                      <label key={p.value}
                             className={`ob-card ${form.hoursPreset === p.value ? "is-on" : ""}`}>
                        <input type="radio" name="ob-hours" value={p.value}
                               checked={form.hoursPreset === p.value}
                               onChange={() => set("hoursPreset", p.value)} />
                        <span className="ob-card-body">
                          <strong>{p.title}</strong>
                          <span>{p.detail}</span>
                        </span>
                      </label>
                    ))}
                  </fieldset>
                )}

                {step === 3 && (
                  <>
                    <div className="ob-field">
                      <label>Tipo de vehículo</label>
                      <div className="ob-chips">
                        {types.map((t) => (
                          <button key={t.id} type="button"
                                  className={`ob-chip ${t.id === form.vehicleTypeId ? "is-on" : ""}`}
                                  onClick={() => set("vehicleTypeId", t.id)}
                                  aria-pressed={t.id === form.vehicleTypeId}>
                            <Icon name={t.iconKey} size={22} />
                            <span>{t.name}</span>
                          </button>
                        ))}
                      </div>
                      <span className="ob-hint">
                        Empiezas con una tarifa. Las demás se crean en Tarifas cuando las necesites.
                      </span>
                    </div>

                    <div className="ob-row">
                      <div className="ob-field">
                        <label htmlFor="ob-price">Precio por hora ({form.currency})</label>
                        <input id="ob-price" type="number" min="0"
                               step={form.minorDigits === 0 ? "1" : "0.01"}
                               value={form.price}
                               onChange={(e) => set("price", e.target.value)}
                               placeholder={form.minorDigits === 0 ? "2000" : "5.00"} />
                      </div>
                      <div className="ob-field">
                        <label htmlFor="ob-tariff-name">Nombre de la tarifa <em>opcional</em></label>
                        <input id="ob-tariff-name" value={form.tariffName}
                               onChange={(e) => set("tariffName", e.target.value)}
                               placeholder={`Por hora · ${typeName}`} />
                      </div>
                    </div>

                    <div className="ob-preview">
                      <span className="ob-preview-label">Se cobrará</span>
                      <strong className="ob-preview-value">
                        {priceMinor > 0
                          ? formatMoney(priceMinor, form.currency, form.minorDigits)
                          : "—"}
                      </strong>
                      <span className="ob-hint">
                        por cada hora iniciada de {typeName || "este tipo"}
                      </span>
                    </div>
                  </>
                )}

                {step === 4 && (
                  <>
                    <div className="ob-row">
                      <div className="ob-field">
                        <label htmlFor="ob-pin">PIN de administrador <em>opcional</em></label>
                        <input id="ob-pin" type="password" value={form.pin} maxLength={12}
                               autoComplete="new-password"
                               onChange={(e) => set("pin", e.target.value)}
                               placeholder="4 a 12 caracteres" />
                      </div>
                      <div className="ob-field">
                        <label htmlFor="ob-pin2">Confirmar PIN</label>
                        <input id="ob-pin2" type="password" value={form.pinConfirm} maxLength={12}
                               autoComplete="new-password"
                               onChange={(e) => set("pinConfirm", e.target.value)} />
                      </div>
                    </div>
                    <p className="ob-hint">
                      Protege las anulaciones y la entrada a Configuración. Puedes dejarlo
                      vacío y activarlo después en Seguridad.
                    </p>

                    <dl className="ob-summary">
                      <div><dt>Establecimiento</dt><dd>{form.name.trim()}</dd></div>
                      <div><dt>País y zona</dt><dd>{region?.name ?? form.country} · {form.timezone}</dd></div>
                      <div><dt>Divisa</dt><dd>{form.currency} · {form.minorDigits} decimales</dd></div>
                      <div>
                        <dt>Horario</dt>
                        <dd>{HOURS_PRESETS.find((p) => p.value === form.hoursPreset)?.title}</dd>
                      </div>
                      <div>
                        <dt>Tarifa</dt>
                        <dd>
                          {form.tariffName.trim() || `Por hora · ${typeName}`} ·{" "}
                          {formatMoney(priceMinor, form.currency, form.minorDigits)} / hora
                        </dd>
                      </div>
                      <div><dt>PIN</dt><dd>{form.pin ? "Activado" : "Sin PIN"}</dd></div>
                    </dl>

                    <p className="ob-hint">
                      Al confirmar se guardan estos datos y se retiran las tarifas de ejemplo.
                      Si algo falla, no se guarda nada a medias.
                    </p>
                  </>
                )}
              </div>

              {error && (
                <div className="ob-alert is-bad" role="alert"><p>{error}</p></div>
              )}

              <footer className="ob-foot">
                <button className="ob-btn" onClick={back} disabled={step === 0 || busy}>
                  Atrás
                </button>
                <span className="ob-foot-hint">{stepHint(step)}</span>
                {step < STEPS.length - 1 ? (
                  <button className="ob-btn is-primary" onClick={next} disabled={!stepValid(step)}>
                    Siguiente
                  </button>
                ) : (
                  <button className="ob-btn is-primary" onClick={finish}
                          disabled={!stepValid(4) || busy}>
                    {busy ? "Guardando…" : "Confirmar y empezar"}
                  </button>
                )}
              </footer>
            </>
          )}
        </section>
      </div>
    </div>
  );

  return createPortal(panel, document.body);
}

function titleFor(step: number): string {
  switch (step) {
    case 0: return "¿Cómo se llama tu estacionamiento?";
    case 1: return "¿Dónde opera el negocio?";
    case 2: return "¿En qué horario atienden?";
    case 3: return "Tu primera tarifa";
    default: return "Revisa y confirma";
  }
}

function subtitleFor(step: number): string {
  switch (step) {
    case 0: return "Es el nombre que verán tus clientes en los comprobantes.";
    case 1: return "De aquí salen la divisa y la hora que se usa en todo el sistema.";
    case 2: return "Sirve para señalar los ingresos que ocurren fuera de turno.";
    case 3: return "Con una tarifa ya puedes registrar y cobrar. Luego añades más.";
    default: return "Última oportunidad de revisar antes de guardar.";
  }
}