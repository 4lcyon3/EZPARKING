import { UIService } from "../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";

let announced = false;
export function signalReady(): void {
  if (announced) return;
  announced = true;

  const reveal = () => {
    try {
      void UIService.Ready().catch(() => {
        // El vigilante del backend muestra la ventana aunque esto falle.
      });
    } catch {
      /* bindings aún no inicializados: el vigilante se encarga */
    }
  };

  if (typeof requestAnimationFrame !== "function") {
    reveal();
    return;
  }
  requestAnimationFrame(() => requestAnimationFrame(reveal));
}