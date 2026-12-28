import { MaintenanceService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export interface AutoConfig {
  autoEnabled: boolean;
  intervalMinutes: number;
  keepCopies: number;
  backupOnExit: boolean;
  lastAttempt: string;
  lastSuccess: string;
  lastName: string;
  lastError: string;
  skippedCount: number;
  nextRun: string;
  minInterval: number;
  maxInterval: number;
  minKeep: number;
  maxKeep: number;
}

export interface RestoreOutcome {
  present: boolean;
  applied: boolean;
  source: string;
  safetyCopy: string;
  error: string;
  at: string;
}

export interface Status {
  dbPath: string;
  dbSizeBytes: number;
  dir: string;
  keep: number;
  count: number;
  newestName: string;
  newestAt: string;
  newestAgeMinutes: number;
  pinRequired: boolean;
  pendingSource: string;
  pendingAt: string;
  confirmWord: string;
  auto: AutoConfig;
  outcome: RestoreOutcome;
}

export interface Backup {
  name: string;
  sizeBytes: number;
  createdAt: string;
}

export interface AutoRequest {
  autoEnabled: boolean;
  intervalMinutes: number;
  keepCopies: number;
  backupOnExit: boolean;
  operator?: string;
}

export interface RunResult {
  created: boolean;
  skipped: boolean;
  name: string;
  error: string;
}

export interface RestorePlan {
  source: string;
  safetyCopy: string;
  preparedAt: string;
}

export const maintenanceApi = {
  status: () => MaintenanceService.Status() as Promise<Status>,
  list: () => MaintenanceService.List() as Promise<Backup[]>,
  saveAuto: (r: AutoRequest) =>
    MaintenanceService.SaveAuto({ ...r, operator: currentOperator() }) as Promise<void>,
  runNow: (_operator?: string) =>
    MaintenanceService.RunNow(currentOperator()) as Promise<RunResult>,
  verify: (name: string) => MaintenanceService.Verify(name) as Promise<void>,
  openFolder: () => MaintenanceService.OpenFolder() as Promise<void>,
  prepareRestore: (name: string, confirm: string, pin: string, _operator?: string) =>
    MaintenanceService.PrepareRestore({ name, confirm, pin, operator: currentOperator() }) as Promise<RestorePlan>,
  cancelRestore: (_operator?: string) =>
    MaintenanceService.CancelRestore(currentOperator()) as Promise<void>,
  acknowledgeRestore: (_operator?: string) =>
    MaintenanceService.AcknowledgeRestore(currentOperator()) as Promise<void>,
};

export const INTERVAL_PRESETS = [
  { minutes: 15, label: "15 min" },
  { minutes: 30, label: "30 min" },
  { minutes: 60, label: "1 h" },
  { minutes: 360, label: "6 h" },
  { minutes: 1440, label: "24 h" },
];

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return "0 KB";
  const kb = n / 1024;
  if (kb < 1024) return `${kb.toFixed(kb < 10 ? 1 : 0)} KB`;
  const mb = kb / 1024;
  if (mb < 1024) return `${mb.toFixed(mb < 10 ? 2 : 1)} MB`;
  return `${(mb / 1024).toFixed(2)} GB`;
}

export function humanMinutes(m: number): string {
  if (!Number.isFinite(m) || m < 0) return "—";
  if (m < 1) return "menos de un minuto";
  if (m < 60) return `${Math.round(m)} min`;
  const h = Math.floor(m / 60);
  const rest = Math.round(m % 60);
  if (h < 24) return rest === 0 ? `${h} h` : `${h} h ${rest} min`;
  const d = Math.floor(h / 24);
  return d === 1 ? "1 día" : `${d} días`;
}

export function formatWhen(iso: string): string {
  if (!iso) return "—";
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return "—";
  return t.toLocaleString();
}

export function minutesSince(iso: string): number {
  if (!iso) return -1;
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return -1;
  return (Date.now() - t) / 60_000;
}

export type Health = "ok" | "warn" | "bad";

// La salud se mide contra el intervalo configurado: una copia cada 24 h es
// normal para quien así lo configuró, y no debe disparar una alarma.
export function healthOf(s: Status): { level: Health; title: string; detail: string } {
  if (s.auto.lastError) {
    return { level: "bad", title: "El último intento falló", detail: s.auto.lastError };
  }
  if (s.count === 0) {
    return {
      level: "bad",
      title: "Todavía no hay ninguna copia",
      detail: "Crea la primera ahora: sin copia no hay forma de recuperar el historial.",
    };
  }
  const age = s.newestAgeMinutes;
  const limit = s.auto.autoEnabled ? Math.max(s.auto.intervalMinutes * 2, 60) : 1440;
  if (age > limit) {
    return {
      level: "warn",
      title: "La copia más reciente es antigua",
      detail: `Tiene ${humanMinutes(age)}. Con la política actual se espera una cada ${humanMinutes(s.auto.intervalMinutes)}.`,
    };
  }
  return {
    level: "ok",
    title: "Los datos están protegidos",
    detail: `Última copia hace ${humanMinutes(age)} · se conservan ${s.keep} copias.`,
  };
}

export function maintenanceErrorText(e: AppError): string {
  switch (e.code) {
    case "RESTORE_CONFIRM_REQUIRED": return "Escribe la palabra de confirmación exactamente como se muestra.";
    case "INVALID_PIN": return "El PIN no es correcto. Vuelve a intentarlo.";
    case "RESTORE_PENDING": return "Ya hay una restauración preparada. Cancélala o reinicia la aplicación.";
    case "BACKUP_INVALID": return "Esa copia no superó la verificación de integridad: no es seguro restaurarla.";
    case "BACKUP_NOT_FOUND": return "Esa copia ya no existe en la carpeta.";
    case "RESTORE_NOTHING_PENDING": return "No hay ninguna restauración preparada.";
    case "AUTO_BACKUP_INVALID": return "Revisa el intervalo y el número de copias: están fuera del rango permitido.";
    default: return e.message;
  }
}