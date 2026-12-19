import { DashboardService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";

export { toAppError, type AppError };

export type RangeCode = "today" | "7d" | "30d" | "month";

export interface Summary {
  insideNow: number;
  exited: number;
  thefts: number;
  grossMinor: number;
  reversalsMinor: number;
  netMinor: number;
  penaltiesMinor: number;
  chargesCount: number;
  currency: string;
  minorDigits: number;
  from: string;
  to: string;
  rangeCode: string;
}

export interface Point {
  label: string;
  netMinor: number;
  charges: number;
}

export interface Overview {
  summary: Summary;
  series: Point[];
}

export const RANGES: Array<{ code: RangeCode; label: string }> = [
  { code: "today", label: "Hoy" },
  { code: "7d", label: "7 días" },
  { code: "30d", label: "30 días" },
  { code: "month", label: "Este mes" },
];

export const dashboardApi = {
  overview: (range: RangeCode) => DashboardService.Overview(range) as Promise<Overview>,
};