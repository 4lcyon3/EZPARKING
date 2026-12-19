import { useEffect, useState } from "react";
import { toMinor, type Category, type Expense } from "./api";

type CreateProps = {
  categories: Category[];
  currency: string;
  digits: number;
  busy: boolean;
  onClose: () => void;
  onSave: (concept: string, categoryId: number, amountMinor: number, notes: string) => void;
};

export function CreateExpenseDialog({ categories, currency, digits, busy, onClose, onSave }: CreateProps) {
  const [concept, setConcept] = useState("");
  const [categoryId, setCategoryId] = useState(categories[0]?.id ?? 0);
  const [amount, setAmount] = useState("");
  const [notes, setNotes] = useState("");

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape" && !busy) onClose(); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [busy, onClose]);

  const minor = toMinor(amount, digits);
  const step = digits === 0 ? "1" : digits === 3 ? "0.001" : "0.01";
  const canSave = concept.trim() !== "" && categoryId !== 0 && minor > 0 && !busy;

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Registrar egreso">
      <div className="dialog expense-dialog">
        <h2>Registrar egreso</h2>

        <div className="field">
          <label htmlFor="ex-concept">Concepto</label>
          <input id="ex-concept" autoFocus value={concept}
                 onChange={(e) => setConcept(e.target.value)}
                 placeholder="Recibo de luz, reparación, sueldo…" />
        </div>

        <div className="field">
          <label htmlFor="ex-cat">Categoría</label>
          <select id="ex-cat" value={categoryId} onChange={(e) => setCategoryId(Number(e.target.value))}>
            {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>

        <div className="field">
          <label htmlFor="ex-amount">Importe ({currency})</label>
          <input id="ex-amount" type="number" min="0" step={step} value={amount}
                 onChange={(e) => setAmount(e.target.value)} placeholder="0" />
        </div>

        <div className="field">
          <label htmlFor="ex-notes">Observaciones (opcional)</label>
          <textarea id="ex-notes" rows={3} value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="Detalle para la auditoría" />
        </div>

        <p className="muted">
          El egreso se registra con la hora actual y la divisa del establecimiento.
          Se resta del balance y no podrá borrarse: solo anularse con motivo.
        </p>

        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-primary" disabled={!canSave}
                  onClick={() => onSave(concept.trim(), categoryId, minor, notes.trim())}>
            {busy ? "Guardando…" : "Registrar egreso"}
          </button>
        </div>
      </div>
    </div>
  );
}

type VoidProps = {
  expense: Expense;
  pinRequired: boolean;
  currency: string;
  digits: number;
  busy: boolean;
  onClose: () => void;
  onConfirm: (reason: string, pin: string) => void;
};

export function VoidExpenseDialog({ expense, pinRequired, currency, digits, busy, onClose, onConfirm }: VoidProps) {
  const [reason, setReason] = useState("");
  const [pin, setPin] = useState("");

  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape" && !busy) onClose(); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [busy, onClose]);

  const canConfirm = reason.trim() !== "" && (!pinRequired || pin.trim() !== "") && !busy;
  const amount = (expense.amountMinor / 10 ** digits).toLocaleString(undefined, {
    style: "currency", currency, minimumFractionDigits: digits, maximumFractionDigits: digits,
  });

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Anular egreso">
      <div className="dialog expense-dialog">
        <h2>Anular egreso</h2>

        <div className="exit-summary">
          <strong>{expense.concept}</strong>
          <span className="muted">{expense.categoryName} · {amount}</span>
        </div>

        <p className="muted">
          El egreso se conservará en el historial marcado como anulado y dejará de
          restar en el balance. Esta acción queda registrada en la auditoría.
        </p>

        <div className="field">
          <label htmlFor="ex-void-reason">Motivo</label>
          <textarea id="ex-void-reason" rows={3} autoFocus value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    placeholder="Explica por qué se anula este egreso" />
        </div>

        {pinRequired && (
          <div className="field">
            <label htmlFor="ex-void-pin">PIN de administrador</label>
            <input id="ex-void-pin" type="password" inputMode="numeric" maxLength={12}
                   value={pin} onChange={(e) => setPin(e.target.value)}
                   autoComplete="new-password" placeholder="Requerido para anular" />
          </div>
        )}

        <div className="actions">
          <button className="btn-ghost" onClick={onClose} disabled={busy}>Cancelar</button>
          <button className="btn-danger" disabled={!canConfirm}
                  onClick={() => onConfirm(reason.trim(), pin.trim())}>
            {busy ? "Procesando…" : "Anular egreso"}
          </button>
        </div>
      </div>
    </div>
  );
}