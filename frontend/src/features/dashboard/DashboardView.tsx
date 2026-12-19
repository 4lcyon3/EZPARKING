import { useCallback, useEffect, useRef, useState } from "react";
import * as echarts from "echarts";
import { dashboardApi, toAppError, RANGES, type Overview, type RangeCode } from "./api";
import { formatMoney } from "../../lib/format";
import "../vehicles/vehicles.css";
import "./dashboard.css";

type Tone = "brand" | "paid" | "incident" | "parked" | "neutral";

export function DashboardView() {
  const [range, setRange] = useState<RangeCode>("today");
  const [data, setData] = useState<Overview | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [updatedAt, setUpdatedAt] = useState<Date | null>(null);

  const host = useRef<HTMLDivElement>(null);
  const chart = useRef<echarts.ECharts | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const ov = await dashboardApi.overview(range);
      setData(ov);
      setUpdatedAt(new Date());
      setError("");
    } catch (e) {
      setError(toAppError(e).message);
    } finally {
      setLoading(false);
    }
  }, [range]);

  useEffect(() => { load(); }, [load]);

  // El panel se refresca solo: el operador lo deja abierto mientras trabaja.
  useEffect(() => {
    const id = setInterval(load, 60_000);
    return () => clearInterval(id);
  }, [load]);

  // El gráfico se crea una sola vez y se redimensiona con su contenedor.
  useEffect(() => {
    if (!host.current) return;
    const instance = echarts.init(host.current);
    chart.current = instance;
    const observer = new ResizeObserver(() => instance.resize());
    observer.observe(host.current);
    return () => {
      observer.disconnect();
      instance.dispose();
      chart.current = null;
    };
  }, []);

  useEffect(() => {
    if (!chart.current || !data) return;
    chart.current.setOption(buildOption(data), true);
  }, [data]);

  const s = data?.summary;
  const digits = s?.minorDigits ?? 2;
  const currency = s?.currency ?? "PEN";
  const money = (v: number) => formatMoney(v, currency, digits);

  return (
    <section className="veh">
      <div className="veh-head">
        <div className="veh-title">
          <h1>Panel</h1>
          <span className="veh-count">
            {updatedAt ? `Actualizado ${updatedAt.toLocaleTimeString()}` : "Cargando…"}
          </span>
        </div>
        <button className="btn-ghost btn-sm" onClick={load} disabled={loading}>
          {loading ? "Actualizando…" : "Actualizar"}
        </button>
      </div>

      <div className="range-bar" role="group" aria-label="Rango de tiempo">
        {RANGES.map((r) => (
          <button key={r.code} className={`range-chip ${range === r.code ? "is-on" : ""}`}
                  onClick={() => setRange(r.code)} aria-pressed={range === r.code}>
            {r.label}
          </button>
        ))}
      </div>

      {error && (
        <div className="alert alert-error">
          <p>{error}</p>
          <button className="btn-ghost" onClick={load}>Reintentar</button>
        </div>
      )}

      {!s ? (
        <div className="kpi-grid" aria-busy="true">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="kpi skeleton-card">
              <span className="skeleton-line w40" />
              <span className="skeleton-line w70" />
              <span className="skeleton-line w55" />
            </div>
          ))}
        </div>
      ) : (
        <div className={`kpi-grid ${loading ? "is-loading" : ""}`}>
          <Kpi tone="brand" icon="🚗" label="Dentro ahora" value={String(s.insideNow)}
               hint="vehículos en el establecimiento" />
          <Kpi tone="paid" icon="✅" label="Salidos" value={String(s.exited)}
               hint="salidas con pago registrado" />
          <Kpi tone="incident" icon="⚠️" label="Fugas" value={String(s.thefts)}
               hint="salidas sin cobro" />
          <Kpi tone="brand" icon="💰" label="Ingresos netos" value={money(s.netMinor)}
               hint={`bruto ${money(s.grossMinor)} · anulado ${money(s.reversalsMinor)}`} />
          <Kpi tone="parked" icon="🧾" label="Penalidades" value={money(s.penaltiesMinor)}
               hint="incluidas en los cobros" />
          <Kpi tone="neutral" icon="🧮" label="Cobros" value={String(s.chargesCount)}
               hint="operaciones registradas" />
        </div>
      )}

      <div className="chart-card">
        <header className="chart-head">
          <h2>Evolución de ingresos</h2>
          <span className="muted">
            Neto por {range === "today" ? "hora" : "día"} · barras bajo cero indican anulaciones mayores que los cobros
          </span>
        </header>
        <div ref={host} className="chart-canvas" role="img"
             aria-label="Gráfico de ingresos netos y cantidad de cobros" />
        {data && data.series.every((p) => p.netMinor === 0 && p.charges === 0) && (
          <p className="chart-empty muted">
            Todavía no hay movimientos en este rango. Registra y cobra un vehículo para ver la evolución.
          </p>
        )}
      </div>
    </section>
  );
}

type KpiProps = { tone: Tone; icon: string; label: string; value: string; hint: string };

function Kpi({ tone, icon, label, value, hint }: KpiProps) {
  return (
    <article className={`kpi kpi-${tone}`}>
      <div className="kpi-top">
        <span className="kpi-icon" aria-hidden>{icon}</span>
        <span className="kpi-label">{label}</span>
      </div>
      <strong className="kpi-value tabular">{value}</strong>
      <span className="kpi-hint">{hint}</span>
    </article>
  );
}

// buildOption lee los colores de los tokens CSS para que el gráfico nunca
// se desincronice de la paleta de la aplicación.
function buildOption(data: Overview): echarts.EChartsOption {
  const css = getComputedStyle(document.documentElement);
  const read = (name: string, fallback: string) => css.getPropertyValue(name).trim() || fallback;
  const brand = read("--brand", "#2563EB");
  const paid = read("--paid", "#16A34A");
  const incident = read("--incident", "#DC2626");
  const text = read("--text-muted", "#64748B");
  const border = read("--border", "#E2E8F0");

  const digits = data.summary.minorDigits;
  const currency = data.summary.currency;
  const scale = 10 ** digits;
  const compact = new Intl.NumberFormat(undefined, { notation: "compact", maximumFractionDigits: 1 });

  return {
    animationDuration: 320,
    grid: { left: 64, right: 52, top: 34, bottom: 34 },
    legend: { data: ["Ingresos netos", "Cobros"], textStyle: { color: text }, top: 0 },
    tooltip: {
      trigger: "axis",
      axisPointer: { type: "shadow" },
      formatter: (params) => {
        const list = Array.isArray(params) ? params : [params];
        const title = String(list[0]?.axisValue ?? "");
        const rows = list.map((p) => {
          const item = p as { seriesName?: string; value?: number; marker?: string };
          const raw = Number(item.value ?? 0);
          const shown = item.seriesName === "Ingresos netos"
            ? formatMoney(raw, currency, digits)
            : String(raw);
          return `${item.marker ?? ""}${item.seriesName}: <b>${shown}</b>`;
        });
        return `${title}<br/>${rows.join("<br/>")}`;
      },
    },
    xAxis: {
      type: "category",
      data: data.series.map((p) => p.label),
      axisLabel: { color: text },
      axisLine: { lineStyle: { color: border } },
      axisTick: { show: false },
    },
    yAxis: [
      {
        type: "value",
        axisLabel: { color: text, formatter: (v: number) => compact.format(v / scale) },
        splitLine: { lineStyle: { color: border } },
      },
      {
        type: "value",
        minInterval: 1,
        axisLabel: { color: text },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: "Ingresos netos",
        type: "bar",
        barMaxWidth: 30,
        data: data.series.map((p) => ({
          value: p.netMinor,
          itemStyle: {
            color: p.netMinor < 0 ? incident : brand,
            borderRadius: [4, 4, 0, 0],
          },
        })),
      },
      {
        name: "Cobros",
        type: "line",
        yAxisIndex: 1,
        smooth: true,
        symbolSize: 6,
        data: data.series.map((p) => p.charges),
        lineStyle: { color: paid, width: 2 },
        itemStyle: { color: paid },
      },
    ],
  };
}