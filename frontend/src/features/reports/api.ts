import { ReportService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { toISO } from "../../lib/dates";

export { toAppError, toISO, type AppError };

export type RangeCode = "today" | "7d" | "30d" | "month";
export type RangeMode = RangeCode | "custom";
export type MovementKind = "" | "COBRO" | "ANULACION" | "EGRESO";
export type ExportFormat = "xlsx" | "csv" | "pdf";

export interface Filter {
  rangeCode: string;
  from: string;
  to: string;
  kind: string;
  methodId: number;
  categoryId: number;
  query: string;
  includeVoided: boolean;
  limit: number;
  offset: number;
}

export interface Balance {
  grossMinor: number;
  reversalsMinor: number;
  netMinor: number;
  penaltiesMinor: number;
  expensesMinor: number;
  profitMinor: number;
  chargesCount: number;
  reversalsCount: number;
  expensesCount: number;
  currency: string;
  minorDigits: number;
  from: string;
  to: string;
}

export interface Movement {
  at: string;
  kind: string;
  reference: string;
  detail: string;
  amountMinor: number;
  currency: string;
  operator: string;
  voided: boolean;
}

export interface MovementPage { items: Movement[]; total: number }

export interface ExportResult { path: string; filename: string; rows: number }

export const RANGES: Array<{ code: RangeMode; label: string }> = [
  { code: "today", label: "Hoy" },
  { code: "7d", label: "7 días" },
  { code: "30d", label: "30 días" },
  { code: "month", label: "Este mes" },
  { code: "custom", label: "Personalizado" },
];

export const KINDS: Array<{ value: MovementKind; label: string }> = [
  { value: "", label: "Todos los movimientos" },
  { value: "COBRO", label: "Cobros" },
  { value: "ANULACION", label: "Anulaciones" },
  { value: "EGRESO", label: "Egresos" },
];

export const FORMATS: Array<{ value: ExportFormat; label: string; icon: string }> = [
  { value: "xlsx", label: "Excel", icon: "📊" },
  { value: "csv", label: "CSV", icon: "📄" },
  { value: "pdf", label: "PDF", icon: "🧾" },
];

export const reportApi = {
  balance: (f: Filter) => ReportService.Balance(f) as Promise<Balance>,
  movements: (f: Filter) => ReportService.Movements(f) as Promise<MovementPage>,
  export: (f: Filter, format: ExportFormat) => ReportService.Export(f, format) as Promise<ExportResult>,
  openFolder: () => ReportService.OpenExportFolder() as Promise<void>,
  folder: () => ReportService.ExportFolder() as Promise<string>,
  open: (path: string) => ReportService.OpenExport(path) as Promise<void>,
};

export function kindLabel(kind: string): string {
  if (kind === "COBRO") return "Cobro";
  if (kind === "ANULACION") return "Anulación";
  return "Egreso";
}

export function kindTone(kind: string): string {
  if (kind === "COBRO") return "paid";
  if (kind === "ANULACION") return "incident";
  return "parked";
}