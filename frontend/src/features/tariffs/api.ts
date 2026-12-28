import { TariffService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { formatMoney } from "../../lib/format";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export type TierKind = "BLOQUE" | "RECURRENTE";
export type LimitMode = "" | "MINUTOS" | "HORA_FIJA";
export type Fraction = "INICIADA_COMPLETA" | "PROPORCIONAL";

export interface Tier {
  order: number;
  kind: TierKind;
  limitMode: string;
  limitMinutes: number;
  limitClockLocal: string;
  forceNextDay: boolean;
  repeat: boolean;
  unitMinutes: number;
  priceMinor: number;
  fraction: string;
}

export interface SchemeView {
  id: number;
  name: string;
  vehicleTypeId: number;
  unit: string;
  allowsQuantity: boolean;
  active: boolean;
  archived: boolean;
  versionId: number;
  versionNum: number;
  tiers: Tier[];
}

export interface Draft {
  schemeId: number;
  name: string;
  vehicleTypeId: number;
  unit: string;
  allowsQuantity: boolean;
  tiers: Tier[];
  operator?: string;
}

export interface SaveResult {
  schemeId: number;
  versionId: number;
  versionNum: number;
  newVersion: boolean;
}

export interface PreviewSegment {
  order: number;
  note: string;
  units: number;
  amountMinor: number;
}

export interface PreviewResult {
  totalMinor: number;
  currency: string;
  digits: number;
  segments: PreviewSegment[];
  hasCover: boolean;
  coverUntil: string;
}

// Debe reflejar exactamente DeleteInfoDTO del backend: active, mustDeactivate
// y willArchive sustituyen al antiguo willRetire.
export interface DeleteInfo {
  active: boolean;
  usageCount: number;
  insideCount: number;
  mustDeactivate: boolean;
  blocked: boolean;
  willDelete: boolean;
  willArchive: boolean;
}

export const UNITS = [
  { value: "HORA", label: "Por hora" },
  { value: "DIA", label: "Por día" },
  { value: "NOCHE", label: "Por noche" },
  { value: "BLOQUE", label: "Por bloque" },
];

export const STATE_FILTERS = [
  { value: "active", label: "Activas" },
  { value: "inactive", label: "Inactivas" },
  { value: "archived", label: "Archivadas" },
  { value: "all", label: "Todas" },
];

export const tariffApi = {
  list: () => TariffService.List() as Promise<SchemeView[]>,
  get: (id: number) => TariffService.Get(id) as Promise<SchemeView>,
  save: (d: Draft) =>
    TariffService.Save({ ...d, operator: currentOperator() }) as Promise<SaveResult>,
  setActive: (id: number, active: boolean, _operator?: string) =>
    TariffService.SetActive(id, active, currentOperator()) as Promise<void>,
  deleteInfo: (id: number) => TariffService.DeleteInfo(id) as Promise<DeleteInfo>,
  delete: (id: number, _operator?: string) =>
    TariffService.Delete(id, currentOperator()) as Promise<DeleteInfo>,
  restore: (id: number, _operator?: string) =>
    TariffService.Restore(id, currentOperator()) as Promise<void>,
  preview: (tiers: Tier[], stayMinutes: number, quantity: number) =>
    TariffService.Preview({ tiers, stayMinutes, quantity }) as Promise<PreviewResult>,
};

export function blankTier(kind: TierKind): Tier {
  if (kind === "BLOQUE") {
    return {
      order: 0, kind, limitMode: "MINUTOS", limitMinutes: 60, limitClockLocal: "",
      forceNextDay: false, repeat: false, unitMinutes: 0, priceMinor: 0, fraction: "INICIADA_COMPLETA",
    };
  }
  return {
    order: 0, kind, limitMode: "", limitMinutes: 0, limitClockLocal: "",
    forceNextDay: false, repeat: false, unitMinutes: 60, priceMinor: 0, fraction: "INICIADA_COMPLETA",
  };
}

export function reindex(tiers: Tier[]): Tier[] {
  return tiers.map((t, i) => ({ ...t, order: i + 1 }));
}

export function template(kind: "hora" | "dia" | "noche" | "fraccion"): Tier[] {
  switch (kind) {
    case "hora":
      return reindex([{ ...blankTier("RECURRENTE"), unitMinutes: 60, priceMinor: 500 }]);
    case "dia":
      return reindex([{ ...blankTier("BLOQUE"), limitMode: "MINUTOS", limitMinutes: 1440, repeat: true, priceMinor: 2000 }]);
    case "noche":
      return reindex([
        { ...blankTier("BLOQUE"), limitMode: "HORA_FIJA", limitClockLocal: "08:00", priceMinor: 1000 },
        { ...blankTier("RECURRENTE"), unitMinutes: 60, priceMinor: 300 },
      ]);
    case "fraccion":
      return reindex([{ ...blankTier("RECURRENTE"), unitMinutes: 60, priceMinor: 500, fraction: "PROPORCIONAL" }]);
  }
}

export function tierSummary(t: Tier, currency: string, digits: number): string {
  const money = (v: number) => formatMoney(v, currency, digits);
  if (t.kind === "BLOQUE") {
    const limit = t.limitMode === "HORA_FIJA"
      ? `hasta ${t.limitClockLocal || "—"}${t.forceNextDay ? " (+1 día)" : ""}`
      : `${t.limitMinutes} min`;
    return `${limit} · ${money(t.priceMinor)}${t.repeat ? " · repite" : ""}`;
  }
  return `cada ${t.unitMinutes} min · ${money(t.priceMinor)}${t.fraction === "PROPORCIONAL" ? " · proporcional" : ""}`;
}

export function tariffErrorText(e: AppError): string {
  switch (e.code) {
    case "TARIFF_NAME_REQUIRED": return "La tarifa necesita un nombre.";
    case "TARIFF_EMPTY": return "Agrega al menos un tramo.";
    case "TARIFF_NOT_TOTAL":
      return "El último tramo debe cubrir todo el tiempo restante: usa un bloque con «repetir» o un tramo recurrente.";
    case "TARIFF_CLOCK_INVALID": return "La hora debe tener formato HH:MM (por ejemplo 08:00).";
    case "TARIFF_TIER_INVALID": return "Revisa el tramo: los minutos y el importe deben ser mayores que cero.";
    case "TARIFF_MUST_BE_INACTIVE": return "Desactiva la tarifa antes de eliminarla.";
    case "TARIFF_INSIDE": return "Hay vehículos dentro usando esta tarifa. Registra su salida antes de archivarla.";
    case "TARIFF_IN_USE": return "Esta tarifa ya tiene historial: se archiva en lugar de borrarse.";
    case "TYPE_NOT_FOUND": return "El tipo de vehículo seleccionado ya no existe.";
    case "TARIFF_NOT_FOUND": return "La tarifa ya no existe.";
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