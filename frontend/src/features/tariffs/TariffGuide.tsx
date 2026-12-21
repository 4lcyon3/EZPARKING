import { useEffect } from "react";
import "./tariffs.css";

export function TariffGuide({ onClose }: { onClose: () => void }) {
  useEffect(() => {
    function onKey(e: KeyboardEvent) { if (e.key === "Escape") onClose(); }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="Cómo funcionan las tarifas">
      <div className="dialog guide-dialog">
        <header className="tariff-head">
          <h2>Cómo configurar una tarifa</h2>
          <button className="dialog-close" onClick={onClose} aria-label="Cerrar guía">×</button>
        </header>

        <section className="guide-block">
          <h3>La idea en una frase</h3>
          <p>
            Una tarifa es una <b>lista ordenada de tramos</b>. El tiempo del vehículo se va
            consumiendo tramo por tramo, en el orden en que los colocas.
          </p>
        </section>

        <section className="guide-block">
          <h3>Los dos tipos de tramo</h3>
          <dl>
            <dt>Bloque</dt>
            <dd>
              Cubre un periodo completo por un precio fijo. Su límite puede ser una
              <b> duración</b> (1440 min = 1 día) o una <b>hora del reloj</b> (hasta las 08:00).
              Si marcas <i>repetir</i>, el bloque se aplica tantas veces como quepa.
            </dd>
            <dt>Recurrente</dt>
            <dd>
              Se cobra por cada unidad de tiempo: «cada 60 min, 3.00». Es el tramo que
              normalmente cierra la tarifa, porque nunca se agota.
            </dd>
          </dl>
        </section>

        <section className="guide-block">
          <h3>La regla que no puedes romper</h3>
          <p>
            El <b>último tramo</b> debe cubrir todo el tiempo que quede: un recurrente, o un
            bloque con <i>repetir</i>. Si no, habría vehículos sin precio y el sistema
            rechaza la tarifa al guardar.
          </p>
        </section>

        <section className="guide-block">
          <h3>Fracción de unidad</h3>
          <dl>
            <dt>Unidad iniciada se cobra completa</dt>
            <dd>2 h 03 min con tarifa por hora = 3 horas. Es lo habitual en estacionamientos.</dd>
            <dt>Proporcional</dt>
            <dd>2 h 03 min = 2,05 horas. Más justo, pero menos común.</dd>
          </dl>
        </section>

        <section className="guide-block">
          <h3>Cuatro recetas listas</h3>
          <ul className="guide-recipes">
            <li><b>Por hora</b> — un recurrente: cada 60 min · 5.00</li>
            <li><b>Por día</b> — un bloque de 1440 min · 20.00 con <i>repetir</i>. Dos días = 40.00</li>
            <li>
              <b>Nocturna</b> — bloque hasta las 08:00 · 10.00, luego recurrente cada 60 min · 3.00.
              Quien entra 22:00 y sale 09:30 paga 10.00 + 2 horas de exceso = 16.00
            </li>
            <li><b>Fracción</b> — recurrente cada 60 min · 5.00 en modo proporcional</li>
          </ul>
        </section>

        <section className="guide-block">
          <h3>Cantidad contratada</h3>
          <p>
            Si la tarifa tiene bloques, puedes permitir que el trabajador elija cantidad al
            ingresar: 2 noches, 3 días. El sistema calcula hasta cuándo llega esa cobertura y
            cobra exceso solo después.
          </p>
        </section>

        <section className="guide-block guide-safe">
          <h3>Cambiar precios es seguro</h3>
          <p>
            Cada vez que guardas cambios en los tramos se publica una <b>versión nueva</b>.
            Los vehículos que ya entraron siguen cobrándose con la versión que se les vendió.
            Por eso una tarifa con historial se <b>retira</b> en lugar de borrarse: tus reportes
            antiguos siguen teniendo la tarifa con la que se cobró.
          </p>
        </section>

        <div className="actions">
          <button className="btn-primary" onClick={onClose}>Entendido</button>
        </div>
      </div>
    </div>
  );
}