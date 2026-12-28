import { DiagnosticsService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export interface Contact {
  pageUrl: string;
  hasPage: boolean;
  email: string;
  phone: string;
  hours: string;
  hasContacts: boolean;
  stale: boolean;
  vendor: string;
  version: string;
}

export interface SupportPackage {
  name: string;
  path: string;
  sizeBytes: number;
  createdAt: string;
}

export interface SupportReport {
  path: string;
  filename: string;
  entries: number;
}

export type Level = "ERROR" | "WARN" | "INFO" | "DEBUG";
export type LevelFilter = "" | Level;

export interface LogEntry {
  at: string;
  level: Level;
  source: string;
  code: string;
  message: string;
  fields: Record<string, string> | null;
}

export interface Overview {
  version: string;
  vendor: string;
  timezone: string;
  dir: string;
  files: { name: string; sizeBytes: number; modified: string }[];
  totalBytes: number;
  errors: number;
  warnings: number;
  infos: number;
  lastAt: string;
}

export const supportApi = {
  contact: () => DiagnosticsService.Contact() as Promise<Contact>,
  openSupportPage: () => DiagnosticsService.OpenSupportPage() as Promise<void>,
  packages: () => DiagnosticsService.Packages() as Promise<SupportPackage[]>,
  createReport: (note: string, _operator?: string) =>
    DiagnosticsService.CreateReport(note, currentOperator()) as Promise<SupportReport>,
  openReport: (path: string) => DiagnosticsService.OpenReport(path) as Promise<void>,
  removeReport: (name: string, _operator?: string) =>
    DiagnosticsService.RemoveReport(name, currentOperator()) as Promise<void>,
  openFolder: () => DiagnosticsService.OpenFolder() as Promise<void>,
  openLogsFolder: () => DiagnosticsService.OpenLogsFolder() as Promise<void>,
  overview: () => DiagnosticsService.Overview() as Promise<Overview>,
  entries: (level: LevelFilter, query: string, limit: number) =>
    DiagnosticsService.Entries(level, query, limit) as Promise<LogEntry[]>,
};

export const LEVEL_LABEL: Record<Level, string> = {
  ERROR: "Fallo", WARN: "Aviso", INFO: "Evento", DEBUG: "Detalle",
};

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return "0 KB";
  const kb = n / 1024;
  if (kb < 1024) return `${kb.toFixed(kb < 10 ? 1 : 0)} KB`;
  return `${(kb / 1024).toFixed(2)} MB`;
}

export function formatWhen(iso: string): string {
  if (!iso) return "—";
  const t = new Date(iso);
  return Number.isNaN(t.getTime()) ? "—" : t.toLocaleString();
}

export function formatClock(iso: string): string {
  if (!iso) return "—";
  const t = new Date(iso);
  return Number.isNaN(t.getTime()) ? "—" : t.toLocaleTimeString(undefined, { hour12: false });
}

// telHref deja solo lo que un marcador telefónico acepta.
export function telHref(phone: string): string {
  return "tel:" + phone.replace(/[^\d+]/g, "");
}

export function supportErrorText(e: AppError): string {
  switch (e.code) {
    case "INTERNAL": return "No se pudo completar la acción. Vuelve a intentarlo.";
    default: return e.message;
  }
}