import { useCallback, useEffect, useState } from "react";
import {
  settingsApi, settingsErrorText, toAppError, TIMEZONES,
  currentOperator, loadOperator, saveOperatorName, subscribeOperator,
  type Business, type HoursDay, type NotificationRule, type Overview,
} from "./api";
import "./settings.css";

type PanelProps = { overview: Overview; onNotice: (m: string) => void; onReload: () => void };

export function BusinessPanel({ overview, onNotice, onReload }: PanelProps) {
  const [b, setB] = useState<Business>(overview.business);
  const [operator, setOperator] = useState(currentOperator());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => { setB(overview.business); }, [overview.business]);
  useEffect(() => {
    loadOperator().then(setOperator);
    return subscribeOperator(setOperator);
  }, []);

  const operatorValid = operator.trim().length >= 2 && operator.trim().length <= 40;
  const dirty = JSON.stringify(b) !== JSON.stringify(overview.business)
    || operator.trim() !== currentOperator();

  async function save() {
    setBusy(true);
    setError("");
    try {
      await settingsApi.saveBusiness(b);
      if (operator.trim() !== currentOperator()) {
        await saveOperatorName(operator.trim());
      }
      onNotice("Datos del negocio guardados");
      onReload();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>Negocio</h2>
          <p className="muted">Estos datos identifican al establecimiento en reportes y comprobantes.</p>
        </div>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <div className="cfg-form">
        <div className="field">
          <label htmlFor="bz-name">Nombre del establecimiento</label>
          <input id="bz-name" value={b.name} onChange={(e) => setB({ ...b, name: e.target.value })}
                 placeholder="Estacionamiento Central" />
        </div>
        <div className="field">
          <label htmlFor="bz-doc">Documento fiscal</label>
          <input id="bz-doc" value={b.document} onChange={(e) => setB({ ...b, document: e.target.value })} />
        </div>
        <div className="field">
          <label htmlFor="bz-addr">Dirección</label>
          <input id="bz-addr" value={b.address} onChange={(e) => setB({ ...b, address: e.target.value })} />
        </div>
        <div className="field">
          <label htmlFor="bz-phone">Teléfono</label>
          <input id="bz-phone" value={b.phone} onChange={(e) => setB({ ...b, phone: e.target.value })} />
        </div>
        <div className="field">
          <label htmlFor="bz-country">País</label>
          <input id="bz-country" value={b.country} onChange={(e) => setB({ ...b, country: e.target.value })}
                 placeholder="PE" />
        </div>
        <div className="field">
          <label htmlFor="bz-lang">Idioma</label>
          <select id="bz-lang" value="es" disabled aria-describedby="bz-lang-note">
            <option value="es">Español</option>
          </select>
          <span id="bz-lang-note" className="cfg-field-note">Más idiomas próximamente</span>
        </div>
        <div className="field cfg-wide">
          <label htmlFor="bz-tz">Zona horaria</label>
          <input id="bz-tz" list="tz-list" value={b.timezone}
                 onChange={(e) => setB({ ...b, timezone: e.target.value })} />
          <datalist id="tz-list">
            {TIMEZONES.map((z) => <option key={z} value={z} />)}
          </datalist>
        </div>
      </div>

      <div className="cfg-operator">
        <div className="field">
          <label htmlFor="bz-operator">Nombre del operador</label>
          <input id="bz-operator" value={operator} maxLength={40}
                 onChange={(e) => setOperator(e.target.value)}
                 placeholder="María Quispe" aria-describedby="bz-operator-note" />
          <span id="bz-operator-note" className="cfg-field-note">
            Aparece en la auditoría de cada ingreso, cobro y anulación. Sin él, el registro
            no permite saber quién hizo qué.
          </span>
        </div>
        {!operatorValid && operator.trim() !== "" && (
          <p className="cfg-warn">Debe tener entre 2 y 40 caracteres.</p>
        )}
      </div>

      <div className={`cfg-currency ${overview.currencyLocked ? "is-locked" : ""}`}>
        <div>
          <span className="field-label">Divisa del establecimiento</span>
          <strong className="cfg-currency-code">{overview.currency} · {overview.minorDigits} decimales</strong>
        </div>
        <p className="muted">
          {overview.currencyLocked
            ? "Bloqueada: ya existen movimientos financieros. Cambiarla dejaría cobros históricos en una divisa distinta a la del balance."
            : "Aún no hay movimientos: la divisa se define en el primer arranque y quedará bloqueada tras el primer cobro."}
        </p>
      </div>

      <div className="actions">
        <button className="btn-primary" onClick={save}
                disabled={busy || b.name.trim() === "" || !operatorValid}>
          {busy ? "Guardando…" : dirty ? "Guardar datos" : "Sin cambios"}
        </button>
      </div>
    </div>
  );
}

export function OperationPanel({ overview, onNotice, onReload }: PanelProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function change(mode: string) {
    setBusy(true);
    try {
      await settingsApi.setExitMode(mode);
      onNotice(`Modo de salida: ${mode === "AUTOMATICA" ? "automático" : "manual"}`);
      onReload();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>Operación</h2>
          <p className="muted">Cómo se cierra la permanencia de un vehículo.</p>
        </div>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <div className="cfg-choices">
        <button className={`cfg-choice ${overview.exitMode === "MANUAL" ? "is-on" : ""}`}
                onClick={() => change("MANUAL")} disabled={busy}>
          <strong>Manual</strong>
          <span className="muted">
            Cobrar y registrar la salida son dos acciones separadas. El vehículo sigue figurando
            dentro hasta que el trabajador confirme su salida física.
          </span>
        </button>
        <button className={`cfg-choice ${overview.exitMode === "AUTOMATICA" ? "is-on" : ""}`}
                onClick={() => change("AUTOMATICA")} disabled={busy}>
          <strong>Automático</strong>
          <span className="muted">
            Al cobrar se cierra también la permanencia de manera inmediata. Más rápido, pero no se podrá distinguir si el usuario
            «Realizó el pago» y/o «Ya se retiró del establecimiento».
          </span>
        </button>
      </div>
    </div>
  );
}

export function SecurityPanel({ overview, onNotice, onReload }: PanelProps) {
  const [pin, setPin] = useState("");
  const [confirm, setConfirm] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const mismatch = confirm !== "" && pin !== confirm;
  const canSave = pin.length >= 4 && pin.length <= 12 && pin === confirm && !busy;

  async function save() {
    setBusy(true);
    try {
      await settingsApi.setPIN(pin);
      onNotice("PIN de administrador actualizado");
      setPin(""); setConfirm(""); setError("");
      onReload();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    setBusy(true);
    try {
      await settingsApi.setPIN("");
      onNotice("PIN desactivado");
      onReload();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>Seguridad</h2>
          <p className="muted">
            El PIN protege las anulaciones y la entrada a Configuración. Se guarda con hash, nunca en claro.
          </p>
        </div>
        <span className={`badge badge-${overview.pinConfigured ? "paid" : "neutral"}`}>
          {overview.pinConfigured ? "PIN activo" : "Sin PIN"}
        </span>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <div className="cfg-form">
        <div className="field">
          <label htmlFor="sec-pin">{overview.pinConfigured ? "Nuevo PIN" : "PIN"}</label>
          <input id="sec-pin" type="password" maxLength={12} value={pin}
                 autoComplete="new-password" onChange={(e) => setPin(e.target.value)}
                 placeholder="4 a 12 caracteres" />
        </div>
        <div className="field">
          <label htmlFor="sec-pin2">Confirmar PIN</label>
          <input id="sec-pin2" type="password" maxLength={12} value={confirm}
                 autoComplete="new-password" onChange={(e) => setConfirm(e.target.value)} />
        </div>
      </div>

      {mismatch && <p className="cfg-warn">Los dos campos no coinciden.</p>}

      <div className="actions">
        {overview.pinConfigured && (
          <button className="btn-act btn-delete" onClick={remove} disabled={busy}>Quitar PIN</button>
        )}
        <button className="btn-primary" onClick={save} disabled={!canSave}>
          {busy ? "Guardando…" : overview.pinConfigured ? "Cambiar PIN" : "Activar PIN"}
        </button>
      </div>
    </div>
  );
}

export function HoursPanel({ overview, onNotice }: Omit<PanelProps, "onReload">) {
  const [days, setDays] = useState<HoursDay[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setDays(await settingsApi.hours());
      setError("");
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  function patch(i: number, changes: Partial<HoursDay>) {
    setDays((prev) => prev.map((d, k) => (k === i ? { ...d, ...changes } : d)));
  }

  async function save() {
    setBusy(true);
    try {
      await settingsApi.saveHours(days);
      onNotice("Horarios guardados");
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>Horarios</h2>
          <p className="muted">
            En hora local del establecimiento. Un cierre menor que la apertura se interpreta como
            horario que cruza la medianoche (20:00 → 06:00).
          </p>
        </div>
        <button className="btn-primary btn-sm" onClick={save} disabled={busy || loading}>
          {busy ? "Guardando…" : "Guardar horarios"}
        </button>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <div className="cfg-hours" aria-busy={loading}>
        {days.map((d, i) => (
          <div key={d.weekday} className={`cfg-hour-row ${d.closed ? "is-closed" : ""}`}>
            <span className="cfg-hour-day">{overview.weekdayNames[d.weekday] ?? d.weekday}</span>
            <input type="time" value={d.openLocal} aria-label="Apertura"
                   disabled={d.closed || d.alwaysOpen}
                   onChange={(e) => patch(i, { openLocal: e.target.value })} />
            <span className="muted">→</span>
            <input type="time" value={d.closeLocal} aria-label="Cierre"
                   disabled={d.closed || d.alwaysOpen}
                   onChange={(e) => patch(i, { closeLocal: e.target.value })} />
            <label className="switch cfg-hour-flag">
              <input type="checkbox" checked={d.alwaysOpen}
                     onChange={(e) => patch(i, { alwaysOpen: e.target.checked, closed: false })} />
              <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
              <span className="switch-text">24 h</span>
            </label>
            <label className="switch cfg-hour-flag">
              <input type="checkbox" checked={d.closed}
                     onChange={(e) => patch(i, { closed: e.target.checked, alwaysOpen: false })} />
              <span className="switch-track" aria-hidden><span className="switch-thumb" /></span>
              <span className="switch-text">Cerrado</span>
            </label>
          </div>
        ))}
        {days.length === 0 && !loading && <p className="muted">No se pudieron cargar los horarios.</p>}
      </div>
    </div>
  );
}

export function NotificationsPanel({ onNotice }: { onNotice: (m: string) => void }) {
  const [rules, setRules] = useState<NotificationRule[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setRules(await settingsApi.notifications());
      setError("");
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  async function update(r: NotificationRule, active: boolean, threshold: number) {
    setBusy(true);
    try {
      await settingsApi.setNotification(r.code, active, threshold);
      onNotice(`${r.label} · ${active ? "activada" : "desactivada"}`);
      load();
    } catch (e) {
      setError(settingsErrorText(toAppError(e)));
    } finally {
      setBusy(false);
    }
  }

  function patchLocal(code: string, threshold: number) {
    setRules((prev) => prev.map((r) => (r.code === code ? { ...r, thresholdMinutes: threshold } : r)));
  }

  return (
    <div className="cfg-panel">
      <header className="cfg-panel-head">
        <div>
          <h2>Notificaciones</h2>
          <p className="muted">
            Eventos que el sistema ya sabe detectar. Activa los que quieras vigilar; los casos
            nuevos se añaden al catálogo sin cambiar esta pantalla.
          </p>
        </div>
      </header>

      {error && <div className="alert alert-error"><p>{error}</p></div>}

      <div className="cfg-notifications" aria-busy={loading}>
        {rules.map((r) => (
          <article key={r.code} className={`cfg-notif ${r.active ? "is-on" : ""}`}>
            <div className="cfg-notif-body">
              <strong>{r.label}</strong>
              <p className="muted">{r.description}</p>
              {r.requiresThreshold && (
                <div className="cfg-notif-threshold">
                  <label htmlFor={`th-${r.code}`}>Umbral (minutos)</label>
                  <input id={`th-${r.code}`} type="number" min={1} value={r.thresholdMinutes}
                         disabled={!r.active || busy}
                         onChange={(e) => patchLocal(r.code, Number(e.target.value))}
                         onBlur={(e) => update(r, r.active, Number(e.target.value))} />
                </div>
              )}
            </div>
            <button className={`state-box ${r.active ? "is-on" : "is-off"}`}
                    onClick={() => update(r, !r.active, r.thresholdMinutes)}
                    disabled={busy} aria-pressed={r.active}
                    title={r.active ? "Activada · clic para desactivar" : "Desactivada · clic para activar"}>
              <span aria-hidden>{r.active ? "✓" : "✕"}</span>
            </button>
          </article>
        ))}
        {rules.length === 0 && !loading && <p className="muted">Sin eventos en el catálogo.</p>}
      </div>

      <p className="cfg-note muted">
        Los avisos aparecen en la campana del menú lateral.{" "}
        <b>El resultado de una restauración se aplica al reiniciar; pulsa «Entendido» en
        Respaldos para retirar el aviso una vez revisado.</b>
      </p>
    </div>
  );
}