import { useEffect, useState, type ReactNode } from "react";
import { settingsApi, toAppError } from "./api";
import { SecretInput } from "../../components/SecretInput";
import "../vehicles/vehicles.css";

type Props = { children: ReactNode; onExit: () => void };

// SettingsGate interpone un desbloqueo por PIN antes de mostrar Configuración.
// Sin PIN configurado deja pasar; con PIN, exige verificar. Al salir de la
// sección el componente se desmonta, de modo que la próxima entrada vuelve a
// pedir el PIN (barrera por entrada, como se pidió).
export function SettingsGate({ children, onExit }: Props) {
  const [state, setState] = useState<"loading" | "locked" | "open">("loading");
  const [pin, setPin] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let alive = true;
    settingsApi.pinConfigured()
      .then((need) => { if (alive) setState(need ? "locked" : "open"); })
      .catch((e) => { if (alive) { setError(toAppError(e).message); setState("locked"); } });
    return () => { alive = false; };
  }, []);

  async function unlock() {
    if (busy || pin.trim() === "") return;
    setBusy(true);
    setError("");
    try {
      await settingsApi.verifyPin(pin.trim());
      setState("open");
    } catch (e) {
      const appErr = toAppError(e);
      setError(appErr.code === "INVALID_PIN" ? "El PIN no es correcto. Vuelve a intentarlo." : appErr.message);
    } finally {
      setBusy(false);
    }
  }

  if (state === "open") return <>{children}</>;

  if (state === "loading") {
    return (
      <div className="skeleton-card" aria-busy="true">
        <span className="skeleton-line w40" />
        <span className="skeleton-line w70" />
        <p className="muted">Comprobando seguridad…</p>
      </div>
    );
  }

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Desbloquear Configuración">
      <div className="dialog exit-dialog">
        <h2>Configuración protegida</h2>
        <p className="muted">
          Este establecimiento tiene PIN de administrador. Introdúcelo para abrir Configuración.
        </p>
        <div className="field">
          <label htmlFor="gate-pin">PIN de administrador</label>
          <SecretInput id="gate-pin" value={pin} onChange={setPin}
                       placeholder="4 a 12 caracteres" maxLength={12} />
        </div>
        {error && <div className="alert alert-error"><p>{error}</p></div>}
        <div className="actions">
          <button className="btn-ghost" onClick={onExit} disabled={busy}>Cancelar</button>
          <button className="btn-primary" onClick={unlock} disabled={busy || pin.trim() === ""}>
            {busy ? "Verificando…" : "Desbloquear"}
          </button>
        </div>
      </div>
    </div>
  );
}