import { OperatorService } from "../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";

const FALLBACK = "operador";

let cached = "";
let loading: Promise<string> | null = null;
const subscribers = new Set<(name: string) => void>();

function publish(name: string) {
  cached = name;
  subscribers.forEach((fn) => fn(name));
}

export function loadOperator(): Promise<string> {
  if (loading) return loading;
  loading = OperatorService.Name()
    .then((n: string) => {
      publish((n ?? "").trim() || FALLBACK);
      return cached;
    })
    .catch(() => {
      publish(FALLBACK);
      return cached;
    });
  return loading;
}

export function currentOperator(): string {
  return cached || FALLBACK;
}

export async function saveOperatorName(name: string): Promise<string> {
  const saved = (await OperatorService.SetName(name, currentOperator())) as string;
  publish((saved ?? "").trim() || FALLBACK);
  return cached;
}

export function subscribeOperator(fn: (name: string) => void): () => void {
  subscribers.add(fn);
  return () => { subscribers.delete(fn); };
}

void loadOperator();