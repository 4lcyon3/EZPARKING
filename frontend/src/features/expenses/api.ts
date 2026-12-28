import { ExpenseService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { toISO } from "../../lib/dates";
import { currentOperator } from "../../lib/operator";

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
  operator?: string;
}

export interface VoidReq {
  id: number;
  reason: string;
  operator?: string;
  pin: string;
}

export const expenseApi = {
  categories: () => ExpenseService.Categories() as Promise<Category[]>,
  pinRequired: () => ExpenseService.PINRequired() as Promise<boolean>,
  list: (r: ListReq) => ExpenseService.List(r) as Promise<Page>,
  register: (r: CreateReq) =>
    ExpenseService.Register({ ...r, operator: currentOperator() }) as Promise<Expense>,
  void: (r: VoidReq) =>
    ExpenseService.Void({ ...r, operator: currentOperator() }) as Promise<void>,
};

// toMinor pasa de la cantidad escrita por el administrador a unidades mínimas.
// Se redondea al entero más cercano: el dinero nunca viaja en float.
export function toMinor(value: string, digits: number): number {
  const n = Number(value.replace(",", "."));
  if (!Number.isFinite(n)) return 0;
  return Math.round(n * 10 ** digits);
}

export { toISO };