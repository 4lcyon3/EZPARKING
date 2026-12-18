import { BlacklistService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";

export { toAppError, type AppError };

export interface Entry {
  id: number;
  plate: string;
  reason: string;
  createdAt: string;
  active: boolean;
}

export interface Page { items: Entry[]; total: number }
export interface Mutation { plate: string; reason: string; operator: string }

export const blacklistApi = {
  list: (active: boolean, query: string, limit: number, offset: number) =>
    BlacklistService.List(active, query, limit, offset) as Promise<Page>,
  add: (r: Mutation) => BlacklistService.Add(r) as Promise<void>,
  update: (r: Mutation) => BlacklistService.Update(r) as Promise<void>,
  remove: (plate: string, operator: string) =>
    BlacklistService.Remove(plate, operator) as Promise<void>,
};