import { useEffect } from "react";

const FOCUSABLE = [
  "a[href]",
  "button:not([disabled])",
  "input:not([disabled])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  '[tabindex]:not([tabindex="-1"])',
].join(", ");

// La última capa modal montada y visible es la que manda: con un diálogo y su
// confirmación encima, el foco queda en la confirmación.
function topDialog(): HTMLElement | null {
  const all = Array.from(
    document.querySelectorAll<HTMLElement>('[role="dialog"], [role="alertdialog"]'),
  );
  for (let i = all.length - 1; i >= 0; i--) {
    if (all[i].getClientRects().length > 0) return all[i];
  }
  return null;
}

function focusables(dlg: HTMLElement): HTMLElement[] {
  return Array.from(dlg.querySelectorAll<HTMLElement>(FOCUSABLE))
    .filter((n) => n.getClientRects().length > 0);
}

// FocusGuard retiene el foco dentro de la capa modal superior. No gestiona
// Escape a propósito: cerrar o no un diálogo es decisión de cada diálogo
// (el asistente de primer arranque, por ejemplo, no debe cerrarse nunca).
export function FocusGuard() {
  useEffect(() => {
    function ensureFocusable(dlg: HTMLElement) {
      if (!dlg.hasAttribute("tabindex")) dlg.setAttribute("tabindex", "-1");
    }

    function onKey(e: KeyboardEvent) {
      if (e.key !== "Tab") return;
      const dlg = topDialog();
      if (!dlg) return;
      const items = focusables(dlg);
      if (items.length === 0) {
        e.preventDefault();
        ensureFocusable(dlg);
        dlg.focus();
        return;
      }
      const first = items[0];
      const last = items[items.length - 1];
      const cur = document.activeElement as HTMLElement | null;
      if (!cur || !dlg.contains(cur)) {
        e.preventDefault();
        first.focus();
        return;
      }
      if (!e.shiftKey && cur === last) { e.preventDefault(); first.focus(); }
      else if (e.shiftKey && cur === first) { e.preventDefault(); last.focus(); }
    }

    // Si el foco se escapa por un clic o por código, se devuelve. Se respeta
    // cualquier otra capa modal por encima para no robarle el foco.
    function onFocusIn(e: FocusEvent) {
      const dlg = topDialog();
      if (!dlg) return;
      const t = e.target as HTMLElement | null;
      if (!t || dlg.contains(t)) return;
      if (t.closest('[role="dialog"], [role="alertdialog"]')) return;
      const items = focusables(dlg);
      ensureFocusable(dlg);
      (items[0] ?? dlg).focus();
    }

    window.addEventListener("keydown", onKey, true);
    document.addEventListener("focusin", onFocusIn);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      document.removeEventListener("focusin", onFocusIn);
    };
  }, []);

  return null;
}