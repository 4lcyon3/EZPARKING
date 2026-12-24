// isEditable evita que los atajos secuestren la escritura: mientras el usuario
// teclea en un campo, solo se respetan los atajos con modificador y Escape.
export function isEditable(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el || !el.tagName) return false;
  const tag = el.tagName.toLowerCase();
  if (tag === "input" || tag === "textarea" || tag === "select") return true;
  return el.isContentEditable === true;
}

// comboOf normaliza el evento a una cadena comparable: "ctrl+k", "shift+?", "f1".
// Cmd en macOS se trata como Ctrl para que un mismo atajo sirva en ambos.
export function comboOf(e: KeyboardEvent): string {
  const parts: string[] = [];
  if (e.ctrlKey || e.metaKey) parts.push("ctrl");
  if (e.altKey) parts.push("alt");
  if (e.shiftKey) parts.push("shift");

  let key = e.key.toLowerCase();
  if (key === " ") key = "space";
  if (key === "escape") key = "esc";
  if (key === "?") { key = "?"; }
  parts.push(key);
  return parts.join("+");
}

export const IS_MAC =
  typeof navigator !== "undefined" && /mac|iphone|ipad/i.test(navigator.platform || navigator.userAgent);

export function prettyShortcut(combo: string): string {
  return combo
    .split("+")
    .map((p) => {
      if (p === "ctrl") return IS_MAC ? "⌘" : "Ctrl";
      if (p === "shift") return IS_MAC ? "⇧" : "Shift";
      if (p === "alt") return IS_MAC ? "⌥" : "Alt";
      if (p === "esc") return "Esc";
      if (p === "enter") return "↵";
      if (p === "arrowup") return "↑";
      if (p === "arrowdown") return "↓";
      if (p.length === 1) return p.toUpperCase();
      return p.charAt(0).toUpperCase() + p.slice(1);
    })
    .join(IS_MAC ? "" : " + ");
}