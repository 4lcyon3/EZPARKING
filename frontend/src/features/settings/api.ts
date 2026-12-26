import { ConfigService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator, loadOperator, saveOperatorName, subscribeOperator } from "../../lib/operator";

export { toAppError, type AppError };
export { currentOperator, loadOperator, saveOperatorName, subscribeOperator };

export interface Business {
  name: string; document: string; address: string; phone: string;
  country: string; language: string; timezone: string;
}

export interface Overview {
  business: Business;
  currency: string;
  minorDigits: number;
  currencyLocked: boolean;
  exitMode: string;
  pinConfigured: boolean;
  vehicleIcons: string[];
  methodIcons: string[];
  weekdayNames: string[];
}

export type CatalogKind = "types" | "methods" | "penalties" | "categories";

export interface Row {
  id: number;
  name: string;
  iconKey: string;
  requiresPlate: boolean;
  description: string;
  amountMinor: number;
  active: boolean;
  archived: boolean;
  usageCount: number;
  insideCount: number;
}

export interface RemovalInfo {
  active: boolean;
  usageCount: number;
  insideCount: number;
  mustDeactivate: boolean;
  blocked: boolean;
  willDelete: boolean;
  willArchive: boolean;
}

export interface HoursDay {
  weekday: number; openLocal: string; closeLocal: string;
  closed: boolean; alwaysOpen: boolean;
}

export interface NotificationRule {
  code: string; label: string; description: string;
  requiresThreshold: boolean; active: boolean; thresholdMinutes: number;
}

const op = () => currentOperator();

export const STATE_FILTERS = [
  { value: "active", label: "Activos" },
  { value: "inactive", label: "Inactivos" },
  { value: "archived", label: "Archivados" },
  { value: "all", label: "Todos" },
];

export const settingsApi = {
  overview: () => ConfigService.Overview() as Promise<Overview>,
  saveBusiness: (b: Business) => ConfigService.SaveBusiness({ ...b, operator: op() }) as Promise<void>,
  setExitMode: (mode: string) => ConfigService.SetExitMode(mode, op()) as Promise<void>,
  setPIN: (pin: string) => ConfigService.SetPIN(pin, op()) as Promise<void>,
  pinConfigured: () => ConfigService.PINConfigured() as Promise<boolean>,
  verifyPin: (pin: string) => ConfigService.VerifyPIN(pin) as Promise<void>,
  catalog: (kind: CatalogKind) => ConfigService.Catalog(kind) as Promise<Row[]>,
  saveCatalog: (kind: CatalogKind, r: Row) => ConfigService.SaveCatalog(kind, r, op()) as Promise<void>,
  setCatalogActive: (kind: CatalogKind, id: number, active: boolean) =>
    ConfigService.SetCatalogActive(kind, id, active, op()) as Promise<void>,
  removalInfo: (kind: CatalogKind, id: number) => ConfigService.RemovalInfo(kind, id) as Promise<RemovalInfo>,
  removeCatalog: (kind: CatalogKind, id: number) => ConfigService.RemoveCatalog(kind, id, op()) as Promise<RemovalInfo>,
  restoreCatalog: (kind: CatalogKind, id: number) => ConfigService.RestoreCatalog(kind, id, op()) as Promise<void>,
  hours: () => ConfigService.Hours() as Promise<HoursDay[]>,
  saveHours: (days: HoursDay[]) => ConfigService.SaveHours(days, op()) as Promise<void>,
  notifications: () => ConfigService.Notifications() as Promise<NotificationRule[]>,
  setNotification: (code: string, active: boolean, threshold: number) =>
    ConfigService.SetNotification(code, active, threshold, op()) as Promise<void>,
};

export const TIMEZONES = [
  "America/Lima", "America/Bogota", "America/Mexico_City", "America/Santiago",
  "America/Argentina/Buenos_Aires", "America/Caracas", "America/La_Paz",
  "America/Guayaquil", "America/Montevideo", "America/Asuncion", "America/Panama",
  "America/Costa_Rica", "America/Guatemala", "Europe/Madrid", "UTC",
];

export function settingsErrorText(e: AppError): string {
  switch (e.code) {
    case "CATALOG_NAME_REQUIRED": return "El nombre no puede quedar vacío.";
    case "CATALOG_DUPLICATE": return "Ya existe un registro con ese nombre.";
    case "CATALOG_ICON_INVALID": return "Elige un icono del catálogo.";
    case "CATALOG_AMOUNT_INVALID": return "El importe no puede ser negativo.";
    case "CATALOG_NOT_FOUND": return "Ese registro ya no existe.";
    case "CATALOG_MUST_BE_INACTIVE": return "Desactiva el registro antes de retirarlo.";
    case "CATALOG_INSIDE": return "Hay vehículos dentro usando este registro. Registra su salida antes de archivarlo.";
    case "CATALOG_IN_USE": return "Este registro ya tiene historial: se archiva en lugar de borrarse.";
    case "TIMEZONE_INVALID": return "La zona horaria no es válida. Usa un identificador como America/Lima.";
    case "HOURS_INVALID": return "Revisa las horas: deben tener formato HH:MM.";
    case "NOTIFICATION_UNKNOWN": return "Ese evento de notificación no existe.";
    case "OPERATOR_NAME_INVALID": return "El nombre del operador debe tener entre 2 y 40 caracteres.";
    case "INVALID_PIN": return "El PIN no es correcto.";
    default: return e.message;
  }
}

export function toMinor(value: string, digits: number): number {
  const n = Number(String(value).replace(",", "."));
  if (!Number.isFinite(n)) return 0;
  return Math.round(n * 10 ** digits);
}

export function fromMinor(minor: number, digits: number): string {
  return (minor / 10 ** digits).toFixed(digits);
}