import { BillingService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { currentOperator } from "../../lib/operator";

export interface Penalty {
  id: number;
  name: string;
  description: string;
  amountMinor: number;
}

export interface Method {
  id: number;
  name: string;
  iconKey: string;
}

export interface BillingCatalog {
  penalties: Penalty[];
  methods: Method[];
  exitMode: string;
  currency: string;
  minorDigits: number;
}

export interface Segment {
  order: number;
  kind: string;
  from: string;
  to: string;
  units: number;
  unitMinutes: number;
  amountMinor: number;
  note: string;
}

export interface Quote {
  stayId: number;
  ticket: string;
  plate: string;
  vehicleTypeId: number;
  entryAt: string;
  cutoffAt: string;
  staySeconds: number;
  currency: string;
  tariffMinor: number;
  schemeName: string;
  segments: Segment[];
  hasCoverage: boolean;
  coverageUntil: string;
  exceeded: boolean;
}

export interface ChargeReq {
  stayId: number;
  penaltyIds: number[];
  methodId: number;
  reference: string;
  operator?: string;
  idempotencyKey: string;
}

export interface Receipt {
  paymentId: number;
  stayId: number;
  ticket: string;
  tariffMinor: number;
  penaltiesMinor: number;
  totalMinor: number;
  currency: string;
  methodName: string;
  paidAt: string;
  exitRegistered: boolean;
  lines: Array<{ name: string; amountMinor: number }>;
}

export interface VoidPreview {
  chargeId: number;
  stayId: number;
  ticket: string;
  plate: string;
  totalMinor: number;
  currency: string;
  minorDigits: number;
  methodName: string;
  paidAt: string;
  occupancy: string;
  immediate: boolean;
  pinRequired: boolean;
  reasons: string[];
}

export interface VoidReq {
  stayId: number;
  reason: string;
  description: string;
  operator?: string;
  pin: string;
}

export interface VoidResult {
  stayId: number;
  ticket: string;
  amountMinor: number;
  currency: string;
  immediate: boolean;
}

// El operador real se inyecta aquí. Las pantallas siguen pudiendo pasar un
// valor, pero se ignora: quien manda es el nombre configurado en Negocio, para
// que un cobro o una anulación nunca queden registrados como "admin".
export const billingApi = {
  catalog: () => BillingService.Catalog() as Promise<BillingCatalog>,
  quote: (stayId: number) => BillingService.Quote(stayId) as Promise<Quote>,
  charge: (r: ChargeReq) =>
    BillingService.Charge({ ...r, operator: currentOperator() }) as Promise<Receipt>,
  registerExit: (stayId: number, _operator?: string) =>
    BillingService.RegisterExit(stayId, currentOperator()) as Promise<void>,
  setExitMode: (mode: string) => BillingService.SetExitMode(mode) as Promise<void>,
  voidPreview: (stayId: number, _operator?: string) =>
    BillingService.VoidPreview(stayId, currentOperator()) as Promise<VoidPreview>,
  voidCharge: (r: VoidReq) =>
    BillingService.Void({ ...r, operator: currentOperator() }) as Promise<VoidResult>,
  setAdminPIN: (pin: string) => BillingService.SetAdminPIN(pin) as Promise<void>,
};
export function newIdempotencyKey(): string {
  const c = globalThis.crypto;
  if (c && typeof c.randomUUID === "function") return c.randomUUID();
  const bytes = new Uint8Array(16);
  if (c && typeof c.getRandomValues === "function") c.getRandomValues(bytes);
  else for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}