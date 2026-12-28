import { TicketService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export type PaperFormat = "T58" | "T80" | "A4";

export interface TicketBusiness {
  name: string; document: string; address: string; phone: string;
}
export interface TicketLine { name: string; amountMinor: number }
export interface TicketPayment {
  id: number; tariffMinor: number; penaltiesMinor: number; totalMinor: number;
  method: string; reference: string; operator: string; paidAt: string;
  lines: TicketLine[];
}
export interface TicketPrint {
  number: number; format: PaperFormat; reason: string; operator: string; printedAt: string;
}
export interface TicketDetail {
  stayId: number; ticket: string; plate: string; vehicleType: string; iconKey: string;
  description: string; entryAt: string; coverageUntil: string; hasCoverage: boolean;
  quantity: number; schemeName: string; schemeVersion: number;
  occupancy: string; financial: string; incident: string;
  exitAt?: string; exitMode: string; operator: string;
  currency: string; minorDigits: number; timezone: string;
  business: TicketBusiness; durationSeconds: number;
  paid: boolean; payment?: TicketPayment;
  prints: TicketPrint[]; printCount: number; nextNumber: number;
  reasonRequired: boolean; generatedAt: string;
}
export interface PrintResult {
  path: string; filename: string; number: number; printCount: number; reason: string;
}

export const ticketApi = {
  detail: (stayId: number) => TicketService.Detail(stayId) as Promise<TicketDetail>,
  print: (stayId: number, format: PaperFormat, reason: string) =>
    TicketService.Print({ stayId, format, reason, operator: currentOperator() }) as Promise<PrintResult>,
  openFile: (path: string) => TicketService.OpenFile(path) as Promise<void>,
  openFolder: () => TicketService.OpenFolder() as Promise<void>,
};

export const FORMATS: Array<{ value: PaperFormat; label: string; hint: string; mm: number }> = [
  { value: "T58", label: '58 mm · 2"', hint: "Térmica angosta", mm: 58 },
  { value: "T80", label: '80 mm · 3"', hint: "Térmica estándar", mm: 80 },
  { value: "A4", label: "A4 / Carta", hint: "Impresora común", mm: 210 },
];

export const REASON_PRESETS = [
  "Ticket extraviado",
  "Falla de impresora",
  "Solicitud del cliente",
  "Copia para administración",
];

export const MIN_REASON = 4;
export const MAX_REASON = 200;

export function formatLabel(f: string): string {
  return FORMATS.find((x) => x.value === f)?.label ?? f;
}

export function ticketErrorText(e: AppError): string {
  switch (e.code) {
    case "TICKET_REASON_REQUIRED":
      return "Escribe el motivo de la reimpresión: al menos 4 caracteres.";
    case "TICKET_REASON_TOO_LONG":
      return "El motivo no puede superar los 200 caracteres.";
    case "TICKET_FORMAT_INVALID":
      return "Elige un formato de papel de la lista.";
    case "STAY_NOT_FOUND":
      return "Ese vehículo ya no existe. Actualiza la lista.";
    default:
      return e.message;
  }
}