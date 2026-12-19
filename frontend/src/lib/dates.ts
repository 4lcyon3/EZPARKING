// toISO convierte una fecha del calendario local a instante UTC. El borde
// "hasta" es exclusivo: se suma un día para incluir la jornada completa.
export function toISO(date: string, endExclusive = false): string {
  if (!date) return "";
  const [y, m, d] = date.split("-").map(Number);
  const base = new Date(y, m - 1, d);
  if (endExclusive) base.setDate(base.getDate() + 1);
  return base.toISOString();
}