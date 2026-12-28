import { ManualService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { currentOperator } from "../../lib/operator";

export interface ManualResult {
  path: string;
  filename: string;
  format: string;
}

export const manualApi = {
  create: (format: "pdf" | "txt") =>
    ManualService.Create(format, currentOperator()) as Promise<ManualResult>,
  open: (path: string) => ManualService.Open(path) as Promise<void>,
};