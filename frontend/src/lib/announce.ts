// announce publica mensajes para lectores de pantalla sin ensuciar la vista.
// Se limpia antes de escribir para que dos anuncios idénticos seguidos se lean.
let node: HTMLDivElement | null = null;
let timer: number | undefined;

export function announce(message: string): void {
  if (typeof document === "undefined") return;
  if (!node) {
    node = document.createElement("div");
    node.setAttribute("role", "status");
    node.setAttribute("aria-live", "polite");
    node.setAttribute("aria-atomic", "true");
    node.className = "sr-live";
    document.body.appendChild(node);
  }
  node.textContent = "";
  if (timer !== undefined) window.clearTimeout(timer);
  timer = window.setTimeout(() => {
    if (node) node.textContent = message;
  }, 60);
}