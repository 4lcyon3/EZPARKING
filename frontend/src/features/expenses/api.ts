import { ExpenseService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";

export { toAppError, type AppError };

export interface Category { id: number; name: string }

export interface Expense {
  id: number;
  concept: string;
  categoryId: number;
  categoryName: string;
  amountMinor: number;
  currency: string;
  at: string;
  notes: string;
  operator: string;
  voided: boolean;
  voidReason: string;
}

export interface Page {
  items: Expense[];
  total: number;
  sumMinor: number;
  currency: string;
  minorDigits: number;
}

export interface ListReq {
  query: string;
  categoryId: number;
  from: string;
  to: string;
  includeVoided: boolean;
  limit: number;
  offset: number;
}

export interface CreateReq {
  concept: string;
  categoryId: number;
  amountMinor: number;
  notes: string;
  operator: string;
}

export interface VoidReq {
  id: number;
  reason: string;
  operator: string;
  pin: string;
}

export const expenseApi = {
  categories: () => ExpenseService.Categories() as Promise<Category[]>,
  pinRequired: () => ExpenseService.PINRequired() as Promise<boolean>,
  list: (r: ListReq) => ExpenseService.List(r) as Promise<Page>,
  register: (r: CreateReq) => ExpenseService.Register(r) as Promise<Expense>,
  void: (r: VoidReq) => ExpenseService.Void(r) as Promise<void>,
};

// toISO convierte una fecha del calendario local a instante UTC. El borde
// "hasta" es exclusivo: se suma un día para incluir la jornada completa.
export function toISO(date: string, endExclusive = false): string {
  if (!date) return "";
  const [y, m, d] = date.split("-").map(Number);
  const base = new Date(y, m - 1, d);
  if (endExclusive) base.setDate(base.getDate() + 1);
  return base.toISOString();
}

// toMinor pasa de la cantidad escrita por el administrador a unidades mínimas.
// Se redondea al entero más cercano: el dinero nunca viaja en float.
export function toMinor(value: string, digits: number): number {
  const n = Number(value.replace(",", "."));
  if (!Number.isFinite(n)) return 0;
  return Math.round(n * 10 ** digits);
}