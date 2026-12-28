import { OnboardingService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export interface Status {
  required: boolean;
  done: boolean;
  hasActivity: boolean;
  currency: string;
  minorDigits: number;
  country: string;
  timezone: string;
  language: string;
}

export interface Region {
  country: string;
  name: string;
  currency: string;
  minorDigits: number;
  timezones: string[];
}

export interface Language {
  code: string;
  label: string;
  available: boolean;
}

export interface Suggestions {
  detected: boolean;
  country: string;
  timezone: string;
  currency: string;
  minorDigits: number;
  systemTimezone: string;
  systemOffsetMinutes: number;
  candidates: string[];
  regions: Region[];
  languages: Language[];
  languageNote: string;
}

export interface VehicleType {
  id: number;
  name: string;
  iconKey: string;
  requiresPlate: boolean;
}

export interface CompleteRequest {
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
  priceMinor: number;
  unitMinutes: number;
  pin: string;
  operator?: string;
}

export interface CompleteResult {
  alreadyDone: boolean;
  schemeId: number;
  versionId: number;
  deletedSchemes: number[];
  archivedSchemes: number[];
  fallbackArchived: number[];
  archivedTypes: number[];
  pinConfigured: boolean;
}

export const onboardingApi = {
  status: () => OnboardingService.Status() as Promise<Status>,
  suggestions: () => OnboardingService.Suggestions() as Promise<Suggestions>,
  resolveCountry: (country: string) =>
    OnboardingService.ResolveCountry(country) as Promise<Suggestions>,
  vehicleTypes: () => OnboardingService.VehicleTypes() as Promise<VehicleType[]>,
  complete: (r: CompleteRequest) =>
    OnboardingService.Complete({ ...r, operator: currentOperator() }) as Promise<CompleteResult>,
};

export const HOURS_PRESETS = [
  {
    value: "always",
    title: "Abierto las 24 horas",
    detail: "Todos los días, a cualquier hora. Ningún ingreso se marcará fuera de horario.",
  },
  {
    value: "weekday",
    title: "Lunes a sábado, 08:00 a 20:00",
    detail: "Domingo cerrado. Los ingresos fuera de esa ventana quedarán señalados para revisión.",
  },
  {
    value: "keep",
    title: "Prefiero definirlo después",
    detail: "Se conserva el horario actual y lo ajustas en Configuración → Horarios.",
  },
];

export const STEPS = [
  { key: "business", label: "Establecimiento" },
  { key: "region", label: "Región" },
  { key: "hours", label: "Horario" },
  { key: "tariff", label: "Tarifa" },
  { key: "finish", label: "Confirmar" },
];

export function toMinor(value: string, digits: number): number {
  const n = Number(String(value).replace(",", "."));
  if (!Number.isFinite(n) || n <= 0) return 0;
  return Math.round(n * 10 ** digits);
}

export function onboardingErrorText(e: AppError): string {
  switch (e.code) {
    case "ONBOARDING_NAME_REQUIRED":
      return "Escribe el nombre del establecimiento.";
    case "ONBOARDING_COUNTRY_UNKNOWN":
      return "Elige un país de la lista.";
    case "ONBOARDING_CURRENCY_MISMATCH":
      return "La divisa no corresponde al país elegido. Vuelve a seleccionar el país.";
    case "ONBOARDING_TIMEZONE_INVALID":
      return "La zona horaria no es válida. Elige una de la lista.";
    case "ONBOARDING_HOURS_INVALID":
      return "Elige una de las opciones de horario.";
    case "ONBOARDING_TYPE_INVALID":
      return "Elige un tipo de vehículo activo.";
    case "ONBOARDING_TARIFF_INVALID":
      return "El precio por hora debe ser mayor que cero.";
    case "ONBOARDING_PIN_INVALID":
      return "El PIN debe tener entre 4 y 12 caracteres.";
    case "ONBOARDING_CURRENCY_LOCKED":
      return "Esta instalación ya tiene movimientos: la divisa no puede cambiar.";
    case "ONBOARDING_INVALID":
      return "Revisa los datos: hay un campo que no es válido.";
    default:
      return e.message;
  }
}