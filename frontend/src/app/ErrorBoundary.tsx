import { Component, type ErrorInfo, type ReactNode } from "react";
import { installGlobalErrorReporting, reportClientError } from "../lib/reportClientError";
import "../features/diagnostics/diagnostics.css";

type Props = { children: ReactNode };
type State = { error: Error | null };

// ErrorBoundary envuelve el contenido, no el menú: si un módulo falla, la
// navegación sigue viva y el fallo queda registrado con su código. Se monta con
// key={view} para que cambiar de módulo reinicie el estado.
export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };
  private release: (() => void) | null = null;

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidMount(): void {
    this.release = installGlobalErrorReporting();
  }

  componentWillUnmount(): void {
    this.release?.();
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    const where = (info.componentStack ?? "").split("\n").slice(1, 4).join(" · ").trim();
    reportClientError({
      level: "ERROR", source: "ui", code: "REACT_RENDER",
      message: `${error.message}${where ? ` — ${where}` : ""}`,
    });
  }

  private reset = () => this.setState({ error: null });

  render(): ReactNode {
    const { error } = this.state;
    if (!error) return this.props.children;

    return (
      <div className="dg-boundary" role="alert">
        <span className="dg-boundary-mark" aria-hidden>⚠️</span>
        <h2>Esta sección no pudo mostrarse</h2>
        <p>
          El fallo quedó registrado en el diagnóstico. El resto de la aplicación sigue
          funcionando: puedes cambiar de módulo desde el menú.
        </p>
        <pre className="dg-boundary-detail">{error.message}</pre>
        <div className="dg-boundary-actions">
          <button className="dg-btn is-primary" onClick={this.reset}>Reintentar</button>
        </div>
        <p className="dg-hint">
          Si vuelve a ocurrir, abre <b>Configuración → Diagnóstico</b> y exporta el paquete
          de soporte.
        </p>
      </div>
    );
  }
}