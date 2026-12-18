import { useId, useRef, useState } from "react";
import "./secret-input.css";

type Props = {
  id?: string;
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  maxLength?: number;
  inputMode?: "numeric" | "text";
  disabled?: boolean;
};

// SecretInput sustituye el revelado nativo de Edge/WebView2, que se queda con el
// foco al pulsarlo e impide seguir escribiendo. El botón propio evita el robo de
// foco y devuelve el cursor a la posición exacta en la que estaba.
export function SecretInput({
  id, value, onChange, placeholder, maxLength = 12, inputMode = "numeric", disabled,
}: Props) {
  const autoId = useId();
  const inputId = id ?? autoId;
  const [visible, setVisible] = useState(false);
  const ref = useRef<HTMLInputElement>(null);

  function toggle() {
    const el = ref.current;
    const start = el?.selectionStart ?? null;
    const end = el?.selectionEnd ?? null;

    setVisible((v) => !v);

    // Cambiar entre password y text puede reiniciar el cursor: se restaura
    // después del repintado para poder seguir escribiendo donde se estaba.
    requestAnimationFrame(() => {
      const input = ref.current;
      if (!input) return;
      input.focus({ preventScroll: true });
      if (start !== null && end !== null) {
        try {
          input.setSelectionRange(start, end);
        } catch {
          /* el tipo de campo no admite selección: se ignora */
        }
      }
    });
  }

  return (
    <div className="secret-wrap">
      <input
        ref={ref}
        id={inputId}
        className="secret-input"
        type={visible ? "text" : "password"}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        maxLength={maxLength}
        inputMode={inputMode}
        disabled={disabled}
        autoComplete="new-password"
        autoCapitalize="off"
        spellCheck={false}
      />
      <button
        type="button"
        className="secret-toggle"
        // Sin esto, el mousedown mueve el foco al botón y el input deja de escribir.
        onMouseDown={(e) => e.preventDefault()}
        onClick={toggle}
        disabled={disabled}
        aria-label={visible ? "Ocultar PIN" : "Mostrar PIN"}
        aria-pressed={visible}
        title={visible ? "Ocultar" : "Mostrar"}
      >
        {visible ? (
          <svg viewBox="0 0 20 20" aria-hidden focusable="false">
            <path d="M2 10s3-5 8-5c1.4 0 2.6.4 3.6 1M18 10s-3 5-8 5c-1.4 0-2.6-.4-3.6-1"
                  fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
            <circle cx="10" cy="10" r="2.4" fill="none" stroke="currentColor" strokeWidth="1.6" />
            <path d="M3.5 16.5 L16.5 3.5" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
          </svg>
        ) : (
          <svg viewBox="0 0 20 20" aria-hidden focusable="false">
            <path d="M2 10s3-5 8-5 8 5 8 5-3 5-8 5-8-5-8-5Z"
                  fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" />
            <circle cx="10" cy="10" r="2.4" fill="none" stroke="currentColor" strokeWidth="1.6" />
          </svg>
        )}
      </button>
    </div>
  );
}