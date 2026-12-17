export type Tone = "parked" | "paid" | "incident" | "neutral";
export interface VisualState { tone: Tone; label: string; secondary: string[] }

// Matriz de estado aprobada: la incidencia manda el color pero nunca oculta
// los otros estados (§11.2).
export function resolveState(occupancy: string, financial: string, incident: string): VisualState {
  const inside = occupancy === "DENTRO";
  const paid = financial === "PAGADO";
  const voided = financial === "ANULADO";
  const secondary = [inside ? "Dentro" : "Salido", paid ? "Pagado" : voided ? "Anulado" : "Pendiente"];

  if (incident === "FUGA") return { tone: "incident", label: "Fuga", secondary };
  if (incident === "FUERA_HORARIO") return { tone: "incident", label: "Fuera de horario", secondary };
  if (incident === "PERIODO_VENCIDO") return { tone: "incident", label: "Periodo vencido", secondary };
  if (voided) return { tone: "neutral", label: "Anulado", secondary };
  if (!inside && !paid) return { tone: "neutral", label: "Retirado · Sin cobro", secondary };
  if (paid) return { tone: "paid", label: inside ? "Pagado · Dentro" : "Finalizado", secondary: [] };
  return { tone: "parked", label: "Estacionado", secondary: [] };
}