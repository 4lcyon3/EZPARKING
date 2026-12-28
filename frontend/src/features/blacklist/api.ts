import { BlacklistService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

export interface Entry {
  id: number;
  plate: string;
  reason: string;
  createdAt: string;
  active: boolean;
}

export interface Page { items: Entry[]; total: number }
export interface Mutation { plate: string; reason: string; operator?: string }

export const blacklistApi = {
  list: (active: boolean, query: string, limit: number, offset: number) =>
    BlacklistService.List(active, query, limit, offset) as Promise<Page>,
  add: (r: Mutation) =>
    BlacklistService.Add({ ...r, operator: currentOperator() }) as Promise<void>,
  update: (r: Mutation) =>
    BlacklistService.Update({ ...r, operator: currentOperator() }) as Promise<void>,
  remove: (plate: string, _operator?: string) =>
    BlacklistService.Remove(plate, currentOperator()) as Promise<void>,
};