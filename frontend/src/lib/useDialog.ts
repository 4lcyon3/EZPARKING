import { useEffect, useRef } from "react";

type Options = {

  active?: boolean;
  onEscape?: () => void;

  initialFocus?: "first" | "panel";
  lockScroll?: boolean;

  blockShortcuts?: boolean;
};

const FOCUSABLE = [
  "input:not([disabled])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "button:not([disabled])",
  "a[href]",
  '[tabindex]:not([tabindex="-1"])',
].join(", ");

const EDIT_KEYS = new Set(["a", "c", "v", "x", "z", "y"]);

function visible(el: HTMLElement): boolean {
  return el.offsetParent !== null || el.getClientRects().length > 0;
}

function focusables(panel: HTMLElement): HTMLElement[] {
  return Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(visible);
}
export function useDialog<T extends HTMLElement = HTMLDivElement>(opts: Options = {}) {
  const {
    active = true,
    initialFocus = "first",
    lockScroll = true,
    blockShortcuts = false,
  } = opts;

  const panelRef = useRef<T>(null);

  const escapeRef = useRef(opts.onEscape);
  useEffect(() => { escapeRef.current = opts.onEscape; }, [opts.onEscape]);

  useEffect(() => {
    if (!active) return;
    const panel = panelRef.current;
    if (!panel) return;

    const previous = document.activeElement as HTMLElement | null;
    const prevOverflow = document.body.style.overflow;

    if (lockScroll) document.body.style.overflow = "hidden";

    if (!panel.contains(document.activeElement)) {
      if (initialFocus === "first") {
        const first = focusables(panel)[0];
        (first ?? panel).focus();
      } else {
        panel.focus();
      }
    }

    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape" && escapeRef.current) {
        e.preventDefault();
        e.stopPropagation();
        escapeRef.current();
        return;
      }
      if (e.key !== "Tab") return;
      const nodes = focusables(panel!);
      if (nodes.length === 0) {
        e.preventDefault();
        panel!.focus();
        return;
      }
      const first = nodes[0];
      const last = nodes[nodes.length - 1];
      const inside = panel!.contains(document.activeElement);
      if (!e.shiftKey && (document.activeElement === last || !inside)) {
        e.preventDefault();
        first.focus();
      } else if (e.shiftKey && (document.activeElement === first || !inside)) {
        e.preventDefault();
        last.focus();
      }
    }

    function onShortcut(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !EDIT_KEYS.has(e.key.toLowerCase())) {
        e.stopPropagation();
      }
    }

    window.addEventListener("keydown", onKeyDown);
    if (blockShortcuts) window.addEventListener("keydown", onShortcut, true);

    return () => {
      window.removeEventListener("keydown", onKeyDown);
      if (blockShortcuts) window.removeEventListener("keydown", onShortcut, true);
      if (lockScroll) document.body.style.overflow = prevOverflow;
      if (previous && previous.isConnected) previous.focus();
    };
  }, [active, initialFocus, lockScroll, blockShortcuts]);

  return panelRef;
}