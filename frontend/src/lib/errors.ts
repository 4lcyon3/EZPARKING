export interface AppError {
  code: string;
  message: string;
  details?: Record<string, string>;
}

// toAppError traduce el error que devuelve Go (serializado por MarshalError)
// a un objeto con código estable. Si no llega JSON, envuelve el texto.
export function toAppError(e: unknown): AppError {
  const raw = e instanceof Error ? e.message : String(e);
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed.code === "string") return parsed as AppError;
  } catch {
    /* el backend no siempre devuelve JSON */
  }
  return { code: "UNKNOWN", message: raw };
}