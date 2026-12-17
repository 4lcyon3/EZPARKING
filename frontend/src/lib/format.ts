export function formatMoney(minor: number, currency: string, digits = 2): string {
  const value = minor / 10 ** digits;
  return new Intl.NumberFormat(undefined, {
    style: "currency", currency,
    minimumFractionDigits: digits, maximumFractionDigits: digits,
  }).format(value);
}

export function formatDateTime(iso?: string): string {
  if (!iso) return "—";
  return new Intl.DateTimeFormat(undefined, { dateStyle: "short", timeStyle: "medium" }).format(new Date(iso));
}

export function formatDuration(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds));
  return `${Math.floor(s / 3600)} h ${Math.floor((s % 3600) / 60)} min ${s % 60} s`;
}

export function elapsedSeconds(fromIso: string, toIso?: string): number {
  const end = toIso ? new Date(toIso).getTime() : Date.now();
  return (end - new Date(fromIso).getTime()) / 1000;
}