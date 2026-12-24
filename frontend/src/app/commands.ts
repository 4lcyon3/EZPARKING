export type Command = {
  id: string;
  title: string;
  hint: string;
  group: string;
  keywords: string;
  shortcut?: string;
  run: () => void;
};

export type Match = { command: Command; score: number; hits: number[] };

// scoreCommand puntúa una coincidencia por subsecuencia: premio por inicio de
// palabra y por letras contiguas, penalizo los huecos. Así "nuein" encuentra
// "Nuevo ingreso" y "tar" encuentra "Tarifas" antes que un texto disperso.
export function scoreCommand(cmd: Command, query: string): Match | null {
  const q = query.trim().toLowerCase();
  if (!q) return { command: cmd, score: 0, hits: [] };

  const haystack = `${cmd.title} ${cmd.keywords}`.toLowerCase();
  const title = cmd.title.toLowerCase();

  const direct = title.indexOf(q);
  if (direct >= 0) {
    const hits = Array.from({ length: q.length }, (_, i) => direct + i);
    const wordStart = direct === 0 || title[direct - 1] === " ";
    return { command: cmd, score: 1000 - direct * 4 + (wordStart ? 120 : 0), hits };
  }

  let ti = 0;
  let score = 0;
  let streak = 0;
  const hits: number[] = [];
  for (let qi = 0; qi < q.length; qi++) {
    const ch = q[qi];
    let found = -1;
    while (ti < title.length) {
      if (title[ti] === ch) { found = ti; break; }
      ti++;
    }
    if (found < 0) break;
    const wordStart = found === 0 || title[found - 1] === " ";
    streak = hits.length > 0 && hits[hits.length - 1] === found - 1 ? streak + 1 : 0;
    score += 30 + streak * 12 + (wordStart ? 25 : 0) - Math.min(found, 20);
    hits.push(found);
    ti = found + 1;
  }

  if (hits.length === q.length) return { command: cmd, score, hits };
  if (haystack.includes(q)) return { command: cmd, score: 40, hits: [] };
  return null;
}

export function searchCommands(commands: Command[], query: string): Match[] {
  const out: Match[] = [];
  for (const c of commands) {
    const m = scoreCommand(c, query);
    if (m) out.push(m);
  }
  out.sort((a, b) => b.score - a.score || a.command.title.localeCompare(b.command.title));
  return out;
}

const RECENT_KEY = "ezparking.cmd.recent";
const MAX_RECENT = 5;

export function readRecent(): string[] {
  try {
    const raw = localStorage.getItem(RECENT_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.filter((v): v is string => typeof v === "string") : [];
  } catch {
    return [];
  }
}

export function pushRecent(id: string): string[] {
  const next = [id, ...readRecent().filter((v) => v !== id)].slice(0, MAX_RECENT);
  try {
    localStorage.setItem(RECENT_KEY, JSON.stringify(next));
  } catch {
    /* almacenamiento no disponible: el historial durará solo esta sesión */
  }
  return next;
}