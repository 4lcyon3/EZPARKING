import { ConfigService, NotifyService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";

export { toAppError, type AppError };

export type Severity = "CRITICO" | "AVISO";

export interface Alert {
  key: string;
  code: string;
  label: string;
  severity: Severity;
  message: string;
  reference: string;
  stayId: number;
  at: string;
}

export interface WatchRule {
  code: string;
  label: string;
  description: string;
  requiresThreshold: boolean;
  active: boolean;
  thresholdMinutes: number;
}

export const notifyApi = {
  pending: () => NotifyService.Pending() as Promise<Alert[]>,
  // Leer las reglas permite explicar qué se vigila y con qué gravedad, incluso
  // cuando todavía no hay ningún aviso que mostrar.
  watchlist: () => ConfigService.Notifications() as Promise<WatchRule[]>,
};

// SEVERITY_BY_CODE refleja la clasificación del evaluador en Go
// (internal/app/notify/service.go). Se usa solo para explicar la gravedad de
// cada evento; las filas usan la severidad que ya trae el aviso del backend.
// RESTAURACION se muestra por su caso más grave: aplicada es aviso, fallida
// es crítica, y esa decisión la toma el evaluador con el resultado real.
export const SEVERITY_BY_CODE: Record<string, Severity> = {
  FUGA: "CRITICO",
  RESPALDO_FALLIDO: "CRITICO",
  RESTAURACION: "CRITICO",
  PERIODO_VENCIDO: "AVISO",
  FUERA_HORARIO: "AVISO",
  LISTA_NEGRA: "AVISO",
  PERMANENCIA_PROLONGADA: "AVISO",
};

export const SEVERITY_INFO: Record<Severity, { title: string; lead: string; detail: string }> = {
  CRITICO: {
    title: "Crítico",
    lead: "Hay dinero o datos en riesgo. Atiéndelo ahora.",
    detail:
      "Un vehículo se retiró sin pagar, la copia de seguridad no existe o no superó la verificación, o una restauración no pudo aplicarse al reiniciar. Si no se actúa, se pierde ingresos o no se podrá recuperar la información.",
  },
  AVISO: {
    title: "Aviso",
    lead: "Requiere revisión, pero no hay pérdida inmediata.",
    detail:
      "Situaciones que conviene confirmar durante el turno: cobertura contratada vencida, permanencia por encima del umbral, ingreso fuera del horario laboral, ingreso de una placa restringida o una restauración aplicada correctamente.",
  },
};

export const DISMISS_KEY = "ezparking.notify.dismissed";
export const READ_KEY = "ezparking.notify.read";
const MAX_KEYS = 500;

// Visto y descartado son preferencias del puesto de trabajo: viven en el
// equipo, no en la base. Nunca alteran el aviso real, que el backend sigue
// calculando mientras la condición siga vigente.
function load(storageKey: string): string[] {
  try {
    const raw = localStorage.getItem(storageKey);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.filter((k): k is string => typeof k === "string") : [];
  } catch {
    return [];
  }
}

function save(storageKey: string, keys: string[]): string[] {
  const trimmed = keys.slice(-MAX_KEYS);
  try {
    localStorage.setItem(storageKey, JSON.stringify(trimmed));
  } catch {
    /* almacenamiento no disponible: el estado durará solo esta sesión */
  }
  return trimmed;
}

export const readDismissed = () => load(DISMISS_KEY);
export const readSeenKeys = () => load(READ_KEY);

export function dismissKeys(current: string[], keys: string[]): string[] {
  const set = new Set(current);
  for (const k of keys) set.add(k);
  return save(DISMISS_KEY, [...set]);
}

export function markReadKeys(current: string[], keys: string[]): string[] {
  const set = new Set(current);
  for (const k of keys) set.add(k);
  return save(READ_KEY, [...set]);
}

export function markUnreadKey(current: string[], key: string): string[] {
  return save(READ_KEY, current.filter((k) => k !== key));
}

export function restoreDismissed(): string[] {
  try {
    localStorage.removeItem(DISMISS_KEY);
  } catch {
    /* sin almacenamiento */
  }
  return [];
}

// pruneKeys recolecta los registros huérfanos: si el aviso ya no existe porque
// su condición se resolvió, su marca de visto o descarte es basura. Sin esto la
// lista crecería hasta la poda FIFO y podría expulsar la marca de un aviso que
// sigue vigente, haciéndolo reaparecer como no leído.
export function pruneKeys(storageKey: string, current: string[], live: Set<string>): string[] {
  const next = current.filter((k) => live.has(k));
  if (next.length === current.length) return current;
  return save(storageKey, next);
}

export const ALERT_ICONS: Record<string, string> = {
  PERIODO_VENCIDO: "⏰",
  FUERA_HORARIO: "🕒",
  LISTA_NEGRA: "⛔",
  FUGA: "⚠️",
  PERMANENCIA_PROLONGADA: "⏳",
  RESPALDO_FALLIDO: "💾",
  RESTAURACION: "♻️",
};

export function ago(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  if (!Number.isFinite(diff) || diff < 60_000) return "ahora";
  const m = Math.floor(diff / 60_000);
  if (m < 60) return `hace ${m} min`;
  const h = Math.floor(m / 60);
  if (h < 24) return `hace ${h} h`;
  const d = Math.floor(h / 24);
  return d === 1 ? "ayer" : `hace ${d} d`;
}