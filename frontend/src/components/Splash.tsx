import { useState } from "react";
import "./splash.css";

const BRAND_ICON = "/brand.ico";

export function Splash({ label = "Preparando…" }: { label?: string }) {
  const [failed, setFailed] = useState(false);

  return (
    <div className="splash" role="status" aria-live="polite">
      <div className="splash-field" aria-hidden />
      <div className="splash-bays" aria-hidden />
      <div className="splash-grain" aria-hidden />

      <div className="splash-core">
        <div className="splash-badge">
          <div className="splash-mark">
            {failed ? (
              <span className="splash-fallback" aria-hidden>e</span>
            ) : (
              <img src={BRAND_ICON} alt="" draggable={false} onError={() => setFailed(true)} />
            )}
          </div>
        </div>

        <h1 className="splash-name">EZPARKING</h1>
        <span className="splash-rule" aria-hidden />
        <p className="splash-vendor">By Genesys</p>

        <div className="splash-bar" aria-hidden><span /></div>
        <p className="splash-label">{label}</p>
      </div>
    </div>
  );
}