import { DiagnosticsService } from "../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";

export type ClientLevel = "ERROR" | "WARN" | "INFO";

export interface ClientReport {
  level?: ClientLevel;
  source?: string;
  code?: string;
  message: string;
}

const THROTTLE_MS = 10_000;
const MAX_PER_SESSION = 60;
const MAX_MESSAGE = 600;

const lastSent = new Map<string, number>();
let sent = 0;

// reportClientError nunca lanza ni devuelve error: registrar un fallo no puede
// provocar otro. Se deduplica por firma y se acota por sesión para que un
// bucle de render no llene el registro con miles de líneas idénticas.
export function reportClientError(r: ClientReport): void {
  const message = String(r.message ?? "").slice(0, MAX_MESSAGE).trim();
  if (!message) return;

  const level: ClientLevel = r.level ?? "ERROR";
  const source = r.source ?? "ui";
  const code = r.code ?? "UI_ERROR";
  const signature = `${level}|${source}|${code}|${message}`;

  const now = Date.now();
  const prev = lastSent.get(signature);
  if (prev !== undefined && now - prev < THROTTLE_MS) return;
  if (sent >= MAX_PER_SESSION) return;

  lastSent.set(signature, now);
  sent += 1;

  try {
    void DiagnosticsService.ReportClient({ level, source, code, message }).catch(() => {
      /* el registro no está disponible: la interfaz sigue funcionando */
    });
  } catch {
    /* bindings aún no inicializados */
  }
}

let installed = 0;
let teardown: (() => void) | null = null;

// installGlobalErrorReporting captura lo que React no alcanza: excepciones en
// manejadores y promesas sin catch. Es idempotente y devuelve el desmontaje.
export function installGlobalErrorReporting(): () => void {
  installed += 1;
  if (teardown) return teardown;

  const onError = (e: ErrorEvent) => {
    const where = e.filename ? ` (${e.filename}:${e.lineno})` : "";
    reportClientError({
      level: "ERROR", source: "ui", code: "WINDOW_ERROR",
      message: `${e.message || "error sin mensaje"}${where}`,
    });
  };
  const onRejection = (e: PromiseRejectionEvent) => {
    const reason = e.reason;
    const text = reason instanceof Error ? reason.message : String(reason);
    reportClientError({
      level: "ERROR", source: "ui", code: "UNHANDLED_REJECTION",
      message: text || "promesa rechazada sin motivo",
    });
  };

  window.addEventListener("error", onError);
  window.addEventListener("unhandledrejection", onRejection);

  teardown = () => {
    window.removeEventListener("error", onError);
    window.removeEventListener("unhandledrejection", onRejection);
    teardown = null;
  };

  return () => {
    installed -= 1;
    if (installed <= 0 && teardown) teardown();
  };
}