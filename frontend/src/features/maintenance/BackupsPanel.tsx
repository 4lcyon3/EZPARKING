import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  maintenanceApi, maintenanceErrorText, toAppError, formatBytes, formatWhen,
  humanMinutes, minutesSince, healthOf, INTERVAL_PRESETS,
  type Backup, type RestorePlan, type Status,
} from "./api";
import "./backups.css";

const OP = "admin";
const TOAST_MS = 6500;

type Level = "ok" | "warn" | "bad";
type Toast = { id: number; level: Level; text: string; sticky: boolean };
type VerifyState = { level: "ok" | "bad"; text: string };

export function BackupsPanel() {
  const [status, setStatus] = useState<Status | null>(null);
  const [items, setItems] = useState<Backup[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [toasts, setToasts] = useState<Toast[]>([]);

  const [autoEnabled, setAutoEnabled] = useState(true);
  const [interval, setIntervalValue] = useState(60);
  const [keep, setKeep] = useState(14);
  const [onExit, setOnExit] = useState(true);
  const [savingPolicy, setSavingPolicy] = useState(false);
  const [policyDirty, setPolicyDirty] = useState(false);

  const [running, setRunning] = useState(false);
  const [verifying, setVerifying] = useState("");
  const [verified, setVerified] = useState<Record<string, VerifyState>>({});

  const [restoring, setRestoring] = useState<Backup | null>(null);
  const [plan, setPlan] = useState<RestorePlan | null>(null);
  const [busyRestore, setBusyRestore] = useState(false);
  const [cancelling, setCancelling] = useState(false);

  const toastId = useRef(0);
  const outcomeAnnounced = useRef(false);

  const push = useCallback((level: Level, text: string, sticky = false) => {
    toastId.current += 1;
    const t: Toast = { id: toastId.current, level, text, sticky: sticky || level === "bad" };
    setToasts((cur) => [...cur.slice(-3), t]);
  }, []);

  const dropToast = useCallback((id: number) => {
    setToasts((cur) => cur.filter((t) => t.id !== id));
  }, []);

  useEffect(() => {
    const timers = toasts
      .filter((t) => !t.sticky)
      .map((t) => window.setTimeout(() => dropToast(t.id), TOAST_MS));
    return () => timers.forEach((id) => window.clearTimeout(id));
  }, [toasts, dropToast]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [st, list] = await Promise.all([maintenanceApi.status(), maintenanceApi.list()]);
      setStatus(st);
      setItems(list);
      setError("");
      if (!policyDirty) {
        setAutoEnabled(st.auto.autoEnabled);
        setIntervalValue(st.auto.intervalMinutes);
        setKeep(st.auto.keepCopies);
        setOnExit(st.auto.backupOnExit);
      }
      // El resultado del arranque se anuncia una sola vez por sesión: ocurrió
      // antes de que hubiera interfaz y el administrador debe enterarse.
      if (st.outcome.present && !outcomeAnnounced.current) {
        outcomeAnnounced.current = true;
        if (st.outcome.applied) {
          push("ok", `Restauración aplicada correctamente desde ${st.outcome.source}.`, true);
        } else {
          push("bad", `No se pudo restaurar: ${st.outcome.error}`, true);
        }
      }
    } catch (e) {
      setError(maintenanceErrorText(toAppError(e)));
    } finally {
      setLoading(false);
    }
  }, [policyDirty, push]);

  useEffect(() => { load(); }, [load]);

  const health = useMemo(() => (status ? healthOf(status) : null), [status]);
  const sorted = useMemo(
    () => [...items].sort((a, b) => b.createdAt.localeCompare(a.createdAt)),
    [items],
  );

  const policyValid = status
    ? interval >= status.auto.minInterval && interval <= status.auto.maxInterval
      && keep >= status.auto.minKeep && keep <= status.auto.maxKeep
    : false;

  function touch<T>(setter: (v: T) => void) {
    return (v: T) => { setter(v); setPolicyDirty(true); };
  }

  async function savePolicy() {
    if (!status || !policyValid || savingPolicy) return;
    setSavingPolicy(true);
    try {
      await maintenanceApi.saveAuto({
        autoEnabled, intervalMinutes: interval, keepCopies: keep, backupOnExit: onExit, operator: OP,
      });
      setPolicyDirty(false);
      push("ok", `Cambios aplicados: respaldo ${autoEnabled ? `cada ${humanMinutes(interval)}` : "desactivado"}, ${keep} copias, ${onExit ? "con copia al cerrar" : "sin copia al cerrar"}.`);
      await load();
    } catch (e) {
      push("bad", maintenanceErrorText(toAppError(e)));
    } finally {
      setSavingPolicy(false);
    }
  }

  async function runNow() {
    setRunning(true);
    try {
      const r = await maintenanceApi.runNow(OP);
      if (r.error) push("bad", r.error);
      else if (r.skipped) {
        push("warn", "No hubo cambios desde la última copia, así que no se creó un archivo nuevo. Tus datos ya están respaldados.");
      } else push("ok", `Copia creada y verificada: ${r.name}`);
      await load();
    } catch (e) {
      push("bad", maintenanceErrorText(toAppError(e)));
    } finally {
      setRunning(false);
    }
  }

  async function verify(b: Backup) {
    setVerifying(b.name);
    try {
      await maintenanceApi.verify(b.name);
      setVerified((cur) => ({ ...cur, [b.name]: { level: "ok", text: "Íntegra y con el esquema completo" } }));
      push("ok", `Verificada: ${b.name}`);
    } catch (e) {
      const text = maintenanceErrorText(toAppError(e));
      setVerified((cur) => ({ ...cur, [b.name]: { level: "bad", text } }));
      push("bad", `${b.name}: ${text}`);
    } finally {
      setVerifying("");
    }
  }

  async function openFolder() {
    try {
      await maintenanceApi.openFolder();
    } catch (e) {
      push("bad", maintenanceErrorText(toAppError(e)));
    }
  }

  async function prepare(confirm: string, pin: string) {
    if (!restoring) return;
    setBusyRestore(true);
    try {
      const p = await maintenanceApi.prepareRestore(restoring.name, confirm, pin, OP);
      setPlan(p);
      setRestoring(null);
      push("ok", `Restauración preparada desde ${p.source}. Estado actual guardado en ${p.safetyCopy}. Reinicia para aplicarla.`, true);
      await load();
    } catch (e) {
      const text = maintenanceErrorText(toAppError(e));
      push("bad", `No se pudo preparar la restauración: ${text}`);
      throw e;
    } finally {
      setBusyRestore(false);
    }
  }

  async function cancelPending() {
    setCancelling(true);
    try {
      await maintenanceApi.cancelRestore(OP);
      push("ok", "Restauración cancelada. La base actual sigue intacta.");
      setPlan(null);
      await load();
    } catch (e) {
      push("bad", maintenanceErrorText(toAppError(e)));
    } finally {
      setCancelling(false);
    }
  }

  async function acknowledge() {
    try {
      await maintenanceApi.acknowledgeRestore(OP);
      outcomeAnnounced.current = false;
      await load();
    } catch (e) {
      push("bad", maintenanceErrorText(toAppError(e)));
    }
  }

  if (loading && !status) {
    return (
      <div className="bk-skeleton" aria-busy="true">
        <span /><span /><span /><span />
      </div>
    );
  }

  if (!status) {
    return (
      <div className="bk-alert is-bad">
        <p>{error || "No se pudo leer el estado de los respaldos."}</p>
        <button className="bk-btn" onClick={load}>Reintentar</button>
      </div>
    );
  }

  const toastLayer = toasts.length > 0 && (
    <div className="bk-toasts" role="region" aria-label="Notificaciones de respaldos">
      {toasts.map((t) => (
        <div key={t.id} className={`bk-toast is-${t.level}`} role={t.level === "bad" ? "alert" : "status"}>
          <span className="bk-toast-mark" aria-hidden>
            {t.level === "ok" ? "✓" : t.level === "warn" ? "!" : "✕"}
          </span>
          <p>{t.text}</p>
          <button className="bk-toast-close" onClick={() => dropToast(t.id)} aria-label="Cerrar notificación">×</button>
        </div>
      ))}
    </div>
  );

  return (
    <section className="bk">
      <header className="bk-head">
        <div>
          <h2>Respaldos</h2>
          <p>Copias del historial completo del negocio, verificadas al crearse.</p>
        </div>
        <div className="bk-head-actions">
          <button className="bk-btn" onClick={openFolder}>Abrir carpeta</button>
          <button className="bk-btn is-primary" onClick={runNow} disabled={running}>
            {running ? "Creando…" : "Crear copia ahora"}
          </button>
        </div>
      </header>

      {status.outcome.present && (
        <div className={`bk-alert ${status.outcome.applied ? "is-ok" : "is-bad"}`} role="alert">
          <p>
            {status.outcome.applied ? (
              <>
                <b>Restauración aplicada correctamente.</b> Los datos provienen de{" "}
                <b>{status.outcome.source}</b>
                {status.outcome.safetyCopy && <> y el estado anterior quedó guardado en <b>{status.outcome.safetyCopy}</b></>}.
              </>
            ) : (
              <>
                <b>La restauración no se aplicó.</b> {status.outcome.error} La aplicación sigue
                usando los datos actuales; puedes cancelar la restauración preparada e intentarlo
                con otra copia.
              </>
            )}
          </p>
          <button className="bk-btn" onClick={acknowledge}>Entendido</button>
        </div>
      )}

      {status.pendingSource && (
        <div className="bk-pending" role="alert">
          <span className="bk-pending-mark" aria-hidden>⏳</span>
          <div className="bk-pending-body">
            <strong>Restauración preparada: {status.pendingSource}</strong>
            <p>
              Se aplicará al próximo arranque, antes de abrir la base.
              <b> Cierra y vuelve a abrir ezparking</b> para completarla. Hasta entonces
              la aplicación sigue usando los datos actuales.
            </p>
            <span className="bk-pending-meta">Preparada {formatWhen(status.pendingAt)}</span>
          </div>
          <button className="bk-btn is-danger" onClick={cancelPending} disabled={cancelling}>
            {cancelling ? "Cancelando…" : "Cancelar restauración"}
          </button>
        </div>
      )}

      {plan && (
        <div className="bk-alert is-ok">
          <p>
            Restauración lista desde <b>{plan.source}</b>. El estado actual quedó guardado en
            <b> {plan.safetyCopy}</b>, así que siempre puedes volver atrás.
            Cierra y vuelve a abrir la aplicación para aplicarla.
          </p>
          <button className="bk-btn" onClick={() => setPlan(null)}>Entendido</button>
        </div>
      )}

      {error && (
        <div className="bk-alert is-bad">
          <p>{error}</p>
          <button className="bk-btn" onClick={() => { setError(""); load(); }}>Reintentar</button>
        </div>
      )}

      {health && (
        <article className={`bk-health is-${health.level}`}>
          <div className="bk-health-main">
            <span className="bk-health-dot" aria-hidden />
            <div>
              <strong>{health.title}</strong>
              <p>{health.detail}</p>
            </div>
          </div>
          <dl className="bk-health-facts">
            <div>
              <dt>Última copia</dt>
              <dd>{status.newestName ? formatWhen(status.newestAt) : "—"}</dd>
            </div>
            <div>
              <dt>Próxima programada</dt>
              <dd>{status.auto.autoEnabled && status.auto.nextRun ? formatWhen(status.auto.nextRun) : "Desactivada"}</dd>
            </div>
            <div>
              <dt>Tamaño de la base</dt>
              <dd className="bk-mono">{formatBytes(status.dbSizeBytes)}</dd>
            </div>
            <div>
              <dt>Copias guardadas</dt>
              <dd className="bk-mono">{status.count} de {status.keep}</dd>
            </div>
          </dl>
        </article>
      )}

      <article className="bk-card">
        <header className="bk-card-head">
          <h3>Respaldo automático</h3>
          <p>
            Se ejecuta dentro de la aplicación, no en la interfaz: así también ocurre al cerrar.
            Si no hubo cambios desde la última copia, el ciclo se omite para no llenar el disco
            de archivos idénticos.
          </p>
        </header>

        <div className="bk-policy">
          <label className="bk-switch">
            <input type="checkbox" checked={autoEnabled}
                   onChange={(e) => touch(setAutoEnabled)(e.target.checked)} />
            <span className="bk-switch-track" aria-hidden><span className="bk-switch-thumb" /></span>
            <span className="bk-switch-text">
              <strong>Respaldar cada cierto tiempo</strong>
              <span>Mientras la aplicación esté abierta</span>
            </span>
          </label>

          <div className="bk-field">
            <label htmlFor="bk-interval">Intervalo (minutos)</label>
            <input id="bk-interval" type="number" value={interval}
                   min={status.auto.minInterval} max={status.auto.maxInterval}
                   onChange={(e) => touch(setIntervalValue)(Number(e.target.value))} />
            <div className="bk-presets">
              {INTERVAL_PRESETS.map((p) => (
                <button key={p.minutes}
                        className={`bk-chip ${interval === p.minutes ? "is-on" : ""}`}
                        onClick={() => touch(setIntervalValue)(p.minutes)}>
                  {p.label}
                </button>
              ))}
            </div>
            <span className="bk-hint">
              Entre {status.auto.minInterval} y {status.auto.maxInterval} minutos.
            </span>
          </div>

          <div className="bk-field">
            <label htmlFor="bk-keep">Copias a conservar</label>
            <input id="bk-keep" type="number" value={keep}
                   min={status.auto.minKeep} max={status.auto.maxKeep}
                   onChange={(e) => touch(setKeep)(Number(e.target.value))} />
            <span className="bk-hint">
              Las más antiguas se eliminan al crear una nueva. Entre {status.auto.minKeep} y {status.auto.maxKeep}.
            </span>
          </div>

          <label className="bk-switch">
            <input type="checkbox" checked={onExit}
                   onChange={(e) => touch(setOnExit)(e.target.checked)} />
            <span className="bk-switch-track" aria-hidden><span className="bk-switch-thumb" /></span>
            <span className="bk-switch-text">
              <strong>Respaldar al cerrar la aplicación</strong>
              <span>Última copia del turno, si hubo movimientos</span>
            </span>
          </label>
        </div>

        <footer className="bk-card-foot">
          <span className="bk-hint">
            {status.auto.skippedCount > 0
              ? `${status.auto.skippedCount} ciclos omitidos por no haber cambios.`
              : "Aún no se ha omitido ningún ciclo."}
            {status.auto.lastAttempt ? ` Último intento: ${formatWhen(status.auto.lastAttempt)}.` : ""}
          </span>
          <button className="bk-btn is-primary" onClick={savePolicy}
                  disabled={!policyDirty || !policyValid || savingPolicy}>
            {savingPolicy ? "Guardando…" : policyDirty ? "Guardar política" : "Sin cambios"}
          </button>
        </footer>
      </article>

      <article className="bk-card">
        <header className="bk-card-head">
          <h3>Copias disponibles · {sorted.length}</h3>
          <p className="bk-mono bk-path" title={status.dir}>{status.dir}</p>
        </header>

        {sorted.length === 0 ? (
          <div className="bk-empty">
            <span aria-hidden>💾</span>
            <p className="bk-empty-title">Todavía no hay copias</p>
            <p className="bk-empty-hint">
              Crea la primera ahora. A partir de ahí la aplicación lo hará sola según la política.
            </p>
            <button className="bk-btn is-primary" onClick={runNow} disabled={running}>
              Crear la primera copia
            </button>
          </div>
        ) : (
          <div className="bk-table-wrap">
            <table className="bk-table">
              <thead>
                <tr>
                  <th>Archivo</th>
                  <th className="bk-right">Tamaño</th>
                  <th>Creada</th>
                  <th className="bk-center">Acciones</th>
                </tr>
              </thead>
              <tbody>
                {sorted.map((b) => {
                  const v = verified[b.name];
                  const age = minutesSince(b.createdAt);
                  return (
                    <tr key={b.name}>
                      <td>
                        <div className="bk-mono bk-name">{b.name}</div>
                        {v && (
                          <div className={`bk-verify is-${v.level}`}>
                            {v.level === "ok" ? "✓ " : "✕ "}{v.text}
                          </div>
                        )}
                      </td>
                      <td className="bk-right bk-mono">{formatBytes(b.sizeBytes)}</td>
                      <td>
                        <div>{formatWhen(b.createdAt)}</div>
                        <div className="bk-muted">hace {humanMinutes(age)}</div>
                      </td>
                      <td className="bk-center">
                        <div className="bk-row-actions">
                          <button className="bk-btn is-sm" onClick={() => verify(b)}
                                  disabled={verifying === b.name}>
                            {verifying === b.name ? "Verificando…" : "Verificar"}
                          </button>
                          <button className="bk-btn is-sm is-danger-ghost"
                                  onClick={() => setRestoring(b)}
                                  disabled={!!status.pendingSource}>
                            Restaurar
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </article>

      {restoring && (
        <RestoreDialog backup={restoring} status={status} busy={busyRestore}
                       onClose={() => setRestoring(null)} onConfirm={prepare} />
      )}

      {toastLayer && createPortal(toastLayer, document.body)}
    </section>
  );
}

type SecretProps = {
  id: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  maxLength?: number;
};

// Campo con ojo propio: el botón vive dentro del mismo contenedor relativo que
// el input, así nunca queda fuera por reglas de ancho de otro módulo. El
// preventDefault del mousedown evita que el botón robe el foco al pulsarlo.
function SecretField({ id, value, onChange, placeholder, maxLength }: SecretProps) {
  const [show, setShow] = useState(false);
  return (
    <div className="bk-secret">
      <input id={id} className="bk-secret-input" type={show ? "text" : "password"}
             value={value} onChange={(e) => onChange(e.target.value)}
             placeholder={placeholder} maxLength={maxLength}
             autoComplete="new-password" spellCheck={false} />
      <button type="button" className="bk-secret-eye"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => setShow((v) => !v)}
              aria-pressed={show}
              aria-label={show ? "Ocultar PIN" : "Mostrar PIN"}
              title={show ? "Ocultar" : "Mostrar"}>
        <svg viewBox="0 0 20 20" aria-hidden focusable="false">
          <path d="M1.6 10S4.6 4.8 10 4.8 18.4 10 18.4 10 15.4 15.2 10 15.2 1.6 10 1.6 10Z"
                fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" />
          <circle cx="10" cy="10" r="2.6" fill="none" stroke="currentColor" strokeWidth="1.5" />
          {!show && <path d="M3.5 16.5 L16.5 3.5" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />}
        </svg>
      </button>
    </div>
  );
}

type DialogProps = {
  backup: Backup;
  status: Status;
  busy: boolean;
  onClose: () => void;
  onConfirm: (confirm: string, pin: string) => Promise<void>;
};

function RestoreDialog({ backup, status, busy, onClose, onConfirm }: DialogProps) {
  const [confirm, setConfirm] = useState("");
  const [pin, setPin] = useState("");
  const [localError, setLocalError] = useState("");

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape" && !busy) onClose(); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [busy, onClose]);

  const word = status.confirmWord || "RESTAURAR";
  const ready = confirm.trim() === word && (!status.pinRequired || pin.trim() !== "") && !busy;

  async function submit() {
    setLocalError("");
    try {
      await onConfirm(confirm.trim(), pin.trim());
    } catch (e) {
      setLocalError(maintenanceErrorText(toAppError(e)));
    }
  }

  return (
    <div className="bk-overlay" role="dialog" aria-modal="true" aria-label="Restaurar una copia">
      <div className="bk-dialog">
        <h2>Restaurar esta copia</h2>

        <div className="bk-dialog-target">
          <strong className="bk-mono">{backup.name}</strong>
          <span className="bk-muted">
            {formatBytes(backup.sizeBytes)} · creada {formatWhen(backup.createdAt)}
          </span>
        </div>

        <div className="bk-warn-box">
          <p>
            <b>Esto reemplaza todo el historial actual</b> por el de esa copia: ingresos, cobros,
            egresos y auditoría posteriores a ella dejarán de estar en la aplicación.
          </p>
          <ul>
            <li>Antes de aplicar se crea una copia del estado actual, para poder volver atrás.</li>
            <li>La copia elegida se verifica; si no es íntegra, no se aplica.</li>
            <li>Se aplica al reiniciar, con la base cerrada, para no arriesgar corrupción.</li>
          </ul>
        </div>

        <div className="bk-field">
          <label htmlFor="bk-confirm">Escribe <b className="bk-mono">{word}</b> para confirmar</label>
          <input id="bk-confirm" className="bk-wide" value={confirm} autoFocus autoComplete="off"
                 onChange={(e) => setConfirm(e.target.value)} placeholder={word} />
        </div>

        {status.pinRequired && (
          <div className="bk-field">
            <label htmlFor="bk-pin">PIN de administrador</label>
            <SecretField id="bk-pin" value={pin} onChange={setPin}
                         placeholder="Requerido para restaurar" maxLength={12} />
          </div>
        )}

        {localError && <div className="bk-alert is-bad"><p>{localError}</p></div>}

        <div className="bk-dialog-actions">
          <button className="bk-btn" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="bk-btn is-danger" onClick={submit} disabled={!ready}>
            {busy ? "Preparando…" : "Preparar restauración"}
          </button>
        </div>
      </div>
    </div>
  );
}