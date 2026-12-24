import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  notifyApi, toAppError, readDismissed, readSeenKeys, dismissKeys, markReadKeys,
  markUnreadKey, restoreDismissed, pruneKeys, DISMISS_KEY, READ_KEY,
  ALERT_ICONS, SEVERITY_BY_CODE, SEVERITY_INFO, ago,
  type Alert, type Severity, type WatchRule,
} from "./api";
import "./notifications.css";

type Props = {
  onGoToVehicles?: () => void;
  onCountChange?: (unread: number, criticalUnread: number) => void;
};

const POLL_MS = 60_000;
const TOAST_MS = 8_000;
const PANEL_W = 400;
const PANEL_MAX_H = 600;

export function NotificationBell({ onGoToVehicles, onCountChange }: Props) {
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [watch, setWatch] = useState<WatchRule[]>([]);
  const [watchError, setWatchError] = useState("");
  const [dismissed, setDismissed] = useState<string[]>(readDismissed);
  const [seenKeys, setSeenKeys] = useState<string[]>(readSeenKeys);
  const [open, setOpen] = useState(false);
  const [severity, setSeverity] = useState<Severity | null>(null);
  const [explain, setExplain] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [lastSync, setLastSync] = useState<Date | null>(null);
  const [toast, setToast] = useState<{ alert: Alert; extra: number } | null>(null);
  const [copied, setCopied] = useState("");
  const [pos, setPos] = useState({ top: 80, left: 248 });

  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const toasted = useRef<Set<string>>(new Set());
  const firstLoad = useRef(true);
  const dismissedRef = useRef<string[]>(dismissed);
  const seenRef = useRef<string[]>(seenKeys);

  useEffect(() => { dismissedRef.current = dismissed; }, [dismissed]);
  useEffect(() => { seenRef.current = seenKeys; }, [seenKeys]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const rows = await notifyApi.pending();
      const live = new Set(rows.map((r) => r.key));
      const hidden = new Set(dismissedRef.current);
      const alreadyRead = new Set(seenRef.current);

      const fresh = rows.filter(
        (a) => a.severity === "CRITICO" && !toasted.current.has(a.key)
          && !hidden.has(a.key) && !alreadyRead.has(a.key),
      );
      for (const a of rows) toasted.current.add(a.key);

      // Recolección: lo que ya no existe no necesita marca de visto ni descarte.
      for (const k of [...toasted.current]) if (!live.has(k)) toasted.current.delete(k);
      setDismissed((cur) => pruneKeys(DISMISS_KEY, cur, live));
      setSeenKeys((cur) => pruneKeys(READ_KEY, cur, live));

      setAlerts(rows);
      setLastSync(new Date());
      setError("");

      // El arranque no inunda de toasts: el contador del menú ya informa.
      // Excepción: una restauración fallida ocurrió antes de que hubiera
      // interfaz y no puede esperar a que el operador abra la bandeja.
      const boot = fresh.find((a) => a.code === "RESTAURACION" && a.severity === "CRITICO");
      if (boot) {
        setToast({ alert: boot, extra: fresh.length - 1 });
      } else if (!firstLoad.current && fresh.length > 0) {
        setToast({ alert: fresh[0], extra: fresh.length - 1 });
      }
      firstLoad.current = false;
    } catch (e) {
      // Un fallo de sondeo no borra lo ya conocido: se degrada con aviso visible.
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }

    // Las reglas se leen aparte: si fallan, los avisos siguen mostrándose.
    try {
      setWatch(await notifyApi.watchlist());
      setWatchError("");
    } catch (e) {
      setWatchError(toAppError(e).message);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  // Sondeo pausado cuando la ventana no está visible: no trabaja en vano.
  useEffect(() => {
    const id = window.setInterval(() => {
      if (document.visibilityState === "visible") load();
    }, POLL_MS);
    const onVisible = () => { if (document.visibilityState === "visible") load(); };
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      window.clearInterval(id);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [load]);

  const hidden = useMemo(() => new Set(dismissed), [dismissed]);
  const readSet = useMemo(() => new Set(seenKeys), [seenKeys]);
  const visible = useMemo(() => alerts.filter((a) => !hidden.has(a.key)), [alerts, hidden]);
  const unread = useMemo(() => visible.filter((a) => !readSet.has(a.key)), [visible, readSet]);
  const criticalUnread = useMemo(() => unread.filter((a) => a.severity === "CRITICO"), [unread]);
  const counts = useMemo(() => ({
    CRITICO: visible.filter((a) => a.severity === "CRITICO").length,
    AVISO: visible.filter((a) => a.severity === "AVISO").length,
  }), [visible]);

  // Una sola lista: el estado de lectura es el fondo de la fila, no un filtro.
  // Marcar como leído no reordena ni retira nada, así que la fila se queda
  // exactamente en el mismo sitio y solo cambia de blanco.
  const shown = useMemo(
    () => (severity ? visible.filter((a) => a.severity === severity) : visible),
    [visible, severity],
  );
  const activeRules = useMemo(() => watch.filter((r) => r.active), [watch]);

  useEffect(() => {
    onCountChange?.(unread.length, criticalUnread.length);
  }, [unread.length, criticalUnread.length, onCountChange]);

  const markRead = useCallback((key: string) => {
    setSeenKeys((cur) => (cur.includes(key) ? cur : markReadKeys(cur, [key])));
  }, []);

  const markUnread = useCallback((key: string) => {
    setSeenKeys((cur) => markUnreadKey(cur, key));
  }, []);

  // El panel se ancla al botón del menú lateral y se reposiciona si la ventana
  // cambia o el menú se desplaza. Va en un portal: así ningún overflow ni
  // transform del drawer lo recorta.
  const place = useCallback(() => {
    const el = triggerRef.current;
    if (!el) return;
    const r = el.getBoundingClientRect();
    const maxTop = Math.max(12, window.innerHeight - PANEL_MAX_H - 12);
    const maxLeft = Math.max(12, window.innerWidth - PANEL_W - 12);
    setPos({
      top: Math.min(Math.max(12, r.top - 8), maxTop),
      left: Math.min(r.right + 12, maxLeft),
    });
  }, []);

  useEffect(() => {
    if (!open) return;
    place();
    panelRef.current?.focus();
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") { setOpen(false); triggerRef.current?.focus(); }
    }
    function onDown(e: MouseEvent) {
      const t = e.target as Node;
      if (triggerRef.current?.contains(t) || panelRef.current?.contains(t)) return;
      setOpen(false);
    }
    window.addEventListener("keydown", onKey);
    window.addEventListener("mousedown", onDown);
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("mousedown", onDown);
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
    };
  }, [open, place]);

  useEffect(() => {
    if (!toast) return;
    const id = window.setTimeout(() => setToast(null), TOAST_MS);
    return () => window.clearTimeout(id);
  }, [toast]);

  useEffect(() => {
    if (!copied) return;
    const id = window.setTimeout(() => setCopied(""), 1800);
    return () => window.clearTimeout(id);
  }, [copied]);

  useEffect(() => {
    const openTray = () => { place(); setOpen(true); load(); };
    window.addEventListener("ezparking:open-notifications", openTray);
    return () => window.removeEventListener("ezparking:open-notifications", openTray);
  }, [place, load]);

  function toggle() {
    if (open) { setOpen(false); return; }
    place();
    setOpen(true);
    load();
  }

  function dismiss(keys: string[]) {
    setSeenKeys((cur) => markReadKeys(cur, keys));
    setDismissed((cur) => dismissKeys(cur, keys));
  }

  function restore() {
    setDismissed(restoreDismissed());
    load();
  }

  async function copy(a: Alert) {
    markRead(a.key);
    try {
      await navigator.clipboard.writeText(a.reference || a.label);
      setCopied(a.key);
    } catch {
      setCopied("");
    }
  }

  const badge = unread.length;
  const tone = criticalUnread.length > 0 ? "is-critical" : unread.length > 0 ? "is-unread" : "";

  const panel = (
    <div
      className="notif-panel"
      ref={panelRef}
      tabIndex={-1}
      role="dialog"
      aria-label="Bandeja de notificaciones"
      style={{ ["--notif-top" as string]: `${pos.top}px`, ["--notif-left" as string]: `${pos.left}px` }}
    >
      <header className="notif-head">
        <div className="notif-head-text">
          <strong>Notificaciones</strong>
          <span className="notif-sync">
            {unread.length > 0 ? `${unread.length} sin leer · ` : "todo leído · "}
            {lastSync ? `revisado ${lastSync.toLocaleTimeString()}` : "revisando…"}
          </span>
        </div>
        <button className="notif-btn" onClick={load} disabled={loading}>
          {loading ? "Actualizando…" : "Actualizar"}
        </button>
      </header>

      <div className="notif-legend">
        <div className="notif-legend-chips" role="group" aria-label="Filtrar por gravedad">
          {(["CRITICO", "AVISO"] as Severity[]).map((s) => (
            <button
              key={s}
              className={`notif-sev ${s === "CRITICO" ? "is-critical" : "is-warning"} ${severity === s ? "is-on" : ""}`}
              onClick={() => setSeverity((cur) => (cur === s ? null : s))}
              aria-pressed={severity === s}
              title={`${SEVERITY_INFO[s].lead} Toca para ver solo estos.`}
            >
              <span className="notif-sev-dot" aria-hidden />
              {SEVERITY_INFO[s].title}
              <span className="notif-sev-n">{counts[s]}</span>
            </button>
          ))}
        </div>
        <button className={`notif-info ${explain ? "is-on" : ""}`}
                onClick={() => setExplain((v) => !v)} aria-expanded={explain}>
          {explain ? "Ocultar" : "¿Qué significa?"}
        </button>
      </div>

      {explain && (
        <div className="notif-explain">
          {(["CRITICO", "AVISO"] as Severity[]).map((s) => {
            const info = SEVERITY_INFO[s];
            const codes = activeRules.filter((r) => (SEVERITY_BY_CODE[r.code] ?? "AVISO") === s);
            return (
              <section key={s} className={`notif-explain-card ${s === "CRITICO" ? "is-critical" : "is-warning"}`}>
                <h4><span className="notif-sev-dot" aria-hidden />{info.title}</h4>
                <p className="notif-explain-lead">{info.lead}</p>
                <p className="notif-explain-detail">{info.detail}</p>
                {codes.length > 0 && (
                  <ul>
                    {codes.map((r) => (
                      <li key={r.code}>
                        <span aria-hidden>{ALERT_ICONS[r.code] ?? "🔔"}</span>
                        {r.label}
                        {r.requiresThreshold && <em>{r.thresholdMinutes} min</em>}
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            );
          })}
          <p className="notif-explain-note">
            El <b>borde y la etiqueta</b> indican la gravedad. El <b>fondo azul</b> significa que
            aún no has leído el aviso; al marcarlo como leído pasa a <b>blanco</b> y se queda en el
            mismo lugar. Nada se borra: el aviso desaparece solo cuando la situación se resuelve.
          </p>
        </div>
      )}

      {severity && (
        <div className="notif-filtered">
          Mostrando solo {severity === "CRITICO" ? "críticos" : "avisos"} ({shown.length})
          <button className="notif-link" onClick={() => setSeverity(null)}>Mostrar todos</button>
        </div>
      )}

      {error && (
        <div className="notif-error">
          <p>{error}</p>
          <button className="notif-btn" onClick={load}>Reintentar</button>
        </div>
      )}

      <div className="notif-body">
        {loading && visible.length === 0 && (
          <div className="notif-skeleton" aria-busy="true"><span /><span /><span /></div>
        )}

        {!loading && visible.length === 0 && (
          <div className="notif-empty">
            <span className="notif-empty-mark" aria-hidden>✓</span>
            <p className="notif-empty-title">Sin avisos pendientes</p>
            <p className="notif-empty-hint">
              Todo en orden. El evaluador revisa el establecimiento cada 60 segundos.
            </p>

            {watchError ? (
              <div className="notif-watch-error">
                No se pudo leer la configuración de notificaciones: {watchError}
              </div>
            ) : (
              <div className="notif-watch">
                <h4>Vigilando ahora · {activeRules.length}</h4>
                {activeRules.length === 0 ? (
                  <p className="notif-watch-none">
                    No hay eventos activados. Actívalos en Configuración → Notificaciones.
                  </p>
                ) : (
                  <ul>
                    {activeRules.map((r) => {
                      const s = SEVERITY_BY_CODE[r.code] ?? "AVISO";
                      return (
                        <li key={r.code}>
                          <span aria-hidden>{ALERT_ICONS[r.code] ?? "🔔"}</span>
                          <span className="notif-watch-label">{r.label}</span>
                          <span className={`notif-watch-sev ${s === "CRITICO" ? "is-critical" : "is-warning"}`}>
                            {SEVERITY_INFO[s].title}
                          </span>
                          {r.requiresThreshold && (
                            <span className="notif-watch-threshold">{r.thresholdMinutes} min</span>
                          )}
                        </li>
                      );
                    })}
                  </ul>
                )}
              </div>
            )}
          </div>
        )}

        {!loading && visible.length > 0 && shown.length === 0 && (
          <div className="notif-no-filter">
            <span aria-hidden>✓</span>
            <p>No hay {severity === "CRITICO" ? "avisos críticos" : "avisos"} pendientes ahora mismo.</p>
            <button className="notif-btn" onClick={() => setSeverity(null)}>Mostrar todos</button>
          </div>
        )}

        {shown.map((a) => (
          <AlertRow key={a.key} alert={a} unread={!readSet.has(a.key)}
                    copied={copied === a.key} onSeen={markRead} onUnread={markUnread}
                    onCopy={() => copy(a)} onDismiss={() => dismiss([a.key])} />
        ))}
      </div>

      <footer className="notif-foot">
        <span className="notif-foot-info">
          {visible.length} avisos · {unread.length} sin leer · cada 60 s
        </span>
        <div className="notif-foot-actions">
          {unread.length > 0 && (
            <button className="notif-btn is-primary"
                    onClick={() => setSeenKeys((cur) => markReadKeys(cur, visible.map((a) => a.key)))}>
              Marcar todas leídas
            </button>
          )}
          {shown.length > 0 && (
            <button className="notif-btn" onClick={() => dismiss(shown.map((a) => a.key))}>
              Descartar visibles
            </button>
          )}
          {dismissed.length > 0 && (
            <button className="notif-btn" onClick={restore}>
              Restaurar descartados ({dismissed.length})
            </button>
          )}
          {onGoToVehicles && (
            <button className="notif-btn" onClick={() => { setOpen(false); onGoToVehicles(); }}>
              Ir a vehículos
            </button>
          )}
        </div>
      </footer>
    </div>
  );

  const toastEl = toast && (
    <div className={`notif-toast ${toast.alert.severity === "CRITICO" ? "is-critical" : ""}`} role="status">
      <span className="notif-toast-icon" aria-hidden>{ALERT_ICONS[toast.alert.code] ?? "🔔"}</span>
      <div className="notif-toast-body">
        <strong>{toast.alert.label}</strong>
        <span>{toast.alert.reference || toast.alert.message}</span>
        {toast.extra > 0 && <span className="notif-toast-extra">+{toast.extra} más</span>}
      </div>
      <button className="notif-toast-open" onClick={() => { setToast(null); place(); setOpen(true); }}>Ver</button>
      <button className="notif-toast-close" onClick={() => setToast(null)} aria-label="Cerrar aviso">×</button>
    </div>
  );

  return (
    <>
      <button
        ref={triggerRef}
        className={`shell-link notif-trigger ${tone} ${open ? "is-active" : ""}`}
        onClick={toggle}
        aria-expanded={open}
        aria-haspopup="dialog"
        title="Notificaciones"
      >
        <span aria-hidden>🔔</span>
        <span className="shell-link-label">Notificaciones</span>
        {badge > 0 && <span className="notif-count">{badge > 99 ? "99+" : badge}</span>}
      </button>

      {open && createPortal(panel, document.body)}
      {toastEl && createPortal(toastEl, document.body)}
    </>
  );
}

type RowProps = {
  alert: Alert;
  unread: boolean;
  copied: boolean;
  onSeen: (key: string) => void;
  onUnread: (key: string) => void;
  onCopy: () => void;
  onDismiss: () => void;
};

function AlertRow({ alert, unread, copied, onSeen, onUnread, onCopy, onDismiss }: RowProps) {
  const critical = alert.severity === "CRITICO";
  const info = SEVERITY_INFO[alert.severity];

  return (
    <article className={`notif-item ${critical ? "is-critical" : "is-warning"} ${unread ? "is-unread" : "is-read"}`}>
      <span className="notif-item-icon" aria-hidden>{ALERT_ICONS[alert.code] ?? "🔔"}</span>
      <div className="notif-item-body">
        <div className="notif-item-top">
          {unread && <span className="notif-dot" aria-hidden />}
          <strong>{alert.label}</strong>
          <span className="notif-item-time">{ago(alert.at)}</span>
        </div>
        <p className="notif-item-msg">{alert.message}</p>
        {alert.reference && <p className="notif-item-ref">{alert.reference}</p>}
        <div className="notif-item-actions">
          <span className={`notif-tag ${critical ? "is-critical" : "is-warning"}`}
                title={`${info.title}: ${info.lead}`}>
            {info.title}
          </span>
          {unread && <span className="notif-tag is-unread">Sin leer</span>}
          {alert.reference && (
            <button className="notif-link" onClick={onCopy}>
              {copied ? "Copiado ✓" : "Copiar referencia"}
            </button>
          )}
          {unread ? (
            <button className="notif-link" onClick={() => onSeen(alert.key)}>Marcar leído</button>
          ) : (
            <button className="notif-link" onClick={() => onUnread(alert.key)}>Marcar no leído</button>
          )}
          <button className="notif-link is-dismiss" onClick={onDismiss}>Descartar</button>
        </div>
      </div>
    </article>
  );
}