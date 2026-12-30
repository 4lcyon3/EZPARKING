import type { ReactNode } from "react";

// Sistema de iconos propio: SVG vectorial con trazo y relleno derivados de
// currentColor. No depende de fuentes emoji del sistema, escala sin pérdida y
// mantiene la misma identidad visual en Windows, macOS y Linux.

const W = (cx: number, cy: number, r: number) => (
  <g>
    <circle cx={cx} cy={cy} r={r} fill="none" stroke="currentColor" strokeWidth={2} />
    <circle cx={cx} cy={cy} r={Math.max(0.9, r * 0.28)} fill="currentColor" />
  </g>
);

const body = (d: string) => <path d={d} fill="currentColor" fillOpacity={0.14} />;
const line = (d: string, w = 1.8) => <path d={d} fill="none" stroke="currentColor" strokeWidth={w} />;
const box = (x: number, y: number, w: number, h: number, r = 1.5) => (
  <rect x={x} y={y} width={w} height={h} rx={r} fill="currentColor" fillOpacity={0.14} />
);

const GLYPHS: Record<string, ReactNode> = {
  car: <>{body("M3 22V17l4-1 3-5h11l4 5 4 1v5Z")}{line("M11 12h9l3 4H9Z")}{W(9.5, 22.5, 2.6)}{W(22.5, 22.5, 2.6)}</>,
  suv: <>{body("M3 22V15l3-1 3-6h14l3 6 3 1v7Z")}{line("M10 9h12l2 5H8Z")}{line("M9 7h14")}{W(9.5, 22.5, 2.9)}{W(22.5, 22.5, 2.9)}</>,
  pickup: <>{body("M3 22v-6l3-1 3-5h7v6h13v6Z")}{line("M10 12h5v4H8Z")}{W(9, 22.5, 2.6)}{W(24, 22.5, 2.6)}</>,
  van: <>{body("M3 22V12q0-2 2-2h19q2 0 3 2l2 4v6Z")}{line("M6 12h8v4H6Zm10 0h7l2 4h-9Z")}{W(9, 22.5, 2.6)}{W(24, 22.5, 2.6)}</>,
  minibus: <>{body("M2 22V11q0-2 2-2h22q2 0 3 2l1 4v7Z")}{line("M5 12h6v4H5Zm8 0h6v4h-6Zm8 0h5l1 4h-6Z")}{W(8, 22.5, 2.6)}{W(24, 22.5, 2.6)}</>,
  bus: <>{body("M2 22V9h26q2 0 2 2v11Z")}{line("M5 12h5v5H5Zm7 0h5v5h-5Zm7 0h5v5h-5Z")}{line("M26 12v10")}{W(8, 22.5, 2.7)}{W(24, 22.5, 2.7)}</>,
  truck: <>{body("M2 22v-7l3-1 3-4h6v12Z")}{box(14, 8, 16, 14)}{line("M14 8h16v14H14Z")}{line("M9 11h4v4H7Z")}{W(7, 22.5, 2.6)}{W(24, 22.5, 2.6)}</>,
  trailer: <>{body("M2 22v-6l2-1 3-4h5v11Z")}{box(12, 9, 18, 13)}{line("M12 9h18v13H12Z")}{W(6, 22.5, 2.4)}{W(20, 22.5, 2.4)}{W(26, 22.5, 2.4)}</>,
  motorcycle: <>{W(7, 22, 4.6)}{W(25, 22, 4.6)}{line("M7 22l6-8h7l5 8", 2)}{line("M12 14h7", 2.4)}{line("M19 12l6-1", 2)}</>,
  scooter: <>{W(7, 23, 3.6)}{W(25, 23, 3.6)}{line("M7 23h6l2-7h6l2 7h2", 2)}{line("M21 16l1-7h4", 2)}</>,
  bicycle: <>{W(7, 22, 5)}{W(25, 22, 5)}{line("M7 22l8-9 10 9M15 13h-4M15 13l4 9", 1.9)}{line("M22 11h5", 2)}</>,
  tricycle: <>{box(14, 11, 14, 9)}{line("M14 11h14v9H14Z")}{line("M8 23l4-9h4", 2)}{W(8, 23, 3.4)}{W(19, 23, 3.4)}{W(26, 23, 3.4)}</>,
  quad: <>{W(7, 22, 4.2)}{W(25, 22, 4.2)}{body("M9 19l3-5h8l3 5Z")}{line("M9 19l3-5h8l3 5", 2)}{line("M16 14v-4h5", 2)}</>,
  taxi: <>{body("M3 22V17l4-1 3-5h11l4 5 4 1v5Z")}{line("M11 12h9l3 4H9Z")}{box(13, 7, 6, 3, 1)}{line("M13 7h6v3h-6Z")}{W(9.5, 22.5, 2.6)}{W(22.5, 22.5, 2.6)}</>,
  ambulance: <>{body("M3 22V12q0-2 2-2h19q2 0 3 2l2 4v6Z")}{line("M6 12h7v4H6Z")}{line("M20 12v6M17 15h6", 2.4)}{W(9, 22.5, 2.6)}{W(24, 22.5, 2.6)}</>,
  police: <>{body("M3 22V17l4-1 3-5h11l4 5 4 1v5Z")}{line("M11 12h9l3 4H9Z")}{box(11, 7, 5, 3, 1)}{box(17, 7, 5, 3, 1)}{W(9.5, 22.5, 2.6)}{W(22.5, 22.5, 2.6)}</>,
  tow: <>{body("M2 22v-6l3-1 3-4h6v11Z")}{line("M9 12h4v4H7Z")}{line("M14 14l14-6", 2.2)}{line("M28 8v6", 2)}{line("M26 14h4", 2)}{W(7, 22.5, 2.6)}{W(22, 22.5, 2.6)}</>,
  tractor: <>{body("M6 20l2-6h8v6Z")}{box(12, 7, 8, 7)}{line("M12 7h8v7h-8Z")}{W(22, 21, 6)}{W(8, 23, 3.6)}</>,
  forklift: <>{body("M5 20v-6h11v6Z")}{line("M5 14h11v6H5Z")}{line("M18 21V6", 2.2)}{line("M18 21h9", 2.4)}{line("M24 21v-4", 2)}{W(9, 23, 3)}{W(19, 23, 2.6)}</>,
  cash: <>{box(2, 9, 28, 14, 2)}{line("M2 9h28v14H2Z")}{W(16, 16, 3.6)}{line("M6 13v6M26 13v6", 1.6)}</>,
  coins: <>{W(12, 19, 7)}{W(21, 13, 6)}{line("M9 19h6M18 13h6", 1.6)}</>,
  bank: <>{body("M2 12 16 5l14 7Z")}{line("M2 12 16 5l14 7", 2)}{line("M6 15v9M12 15v9M20 15v9M26 15v9", 2)}{line("M2 27h28", 2.2)}</>,
  transfer: <>{line("M4 12h20M20 8l4 4-4 4", 2.2)}{line("M28 20H8M12 16l-4 4 4 4", 2.2)}</>,
  card: <>{box(2, 8, 28, 16, 2.5)}{line("M2 8h28v16H2Z")}{line("M2 13h28", 3)}{box(6, 17, 6, 4, 1)}{line("M20 19h6", 1.6)}</>,
  credit: <>{box(6, 6, 24, 14, 2)}{line("M6 6h24v14H6Z")}{box(2, 12, 24, 14, 2)}{line("M2 12h24v14H2Z")}{line("M2 17h24", 3)}</>,
  wallet: <>{body("M3 10q0-2 2-2h22q2 0 2 2v14q0 2-2 2H5q-2 0-2-2Z")}{line("M3 10q0-2 2-2h22q2 0 2 2v14q0 2-2 2H5q-2 0-2-2Z")}{line("M22 14h7v6h-7Z", 1.8)}{W(25, 17, 1.4)}</>,
  qr: <>{line("M3 3h9v9H3ZM20 3h9v9h-9ZM3 20h9v9H3Z", 2)}{box(6, 6, 3, 3, 0.5)}{box(23, 6, 3, 3, 0.5)}{box(6, 23, 3, 3, 0.5)}{line("M17 17h3v3h-3ZM23 17h3M17 23h3M23 23h3v3h-3Z", 2)}</>,
  mobile: <>{body("M9 4q0-2 2-2h10q2 0 2 2v24q0 2-2 2H11q-2 0-2-2Z")}{line("M9 4q0-2 2-2h10q2 0 2 2v24q0 2-2 2H11q-2 0-2-2Z")}{line("M13 25h6", 1.8)}{line("M26 11q3 5 0 10M29 8q5 8 0 16", 1.7)}</>,
  pos: <>{body("M6 3h20v22q0 2-2 2H8q-2 0-2-2Z")}{line("M6 3h20v22q0 2-2 2H8q-2 0-2-2Z")}{box(9, 6, 14, 6, 1)}{line("M9 6h14v6H9Z")}{line("M10 16h2M15 16h2M20 16h2M10 20h2M15 20h2M20 20h2", 2)}{line("M6 27h20", 1.6)}</>,
  check: <>{box(2, 7, 28, 18, 2)}{line("M2 7h28v18H2Z")}{line("M6 12h12M6 16h8", 1.7)}{line("M17 20q3-4 5 0t5-2", 1.9)}{line("M6 21h6", 1.5)}</>,
  voucher: <>{body("M3 8h26v5a3 3 0 0 0 0 6v5H3v-5a3 3 0 0 0 0-6Z")}{line("M3 8h26v5a3 3 0 0 0 0 6v5H3v-5a3 3 0 0 0 0-6Z")}{line("M16 9v14", 1.6)}{line("M7 13h5M7 18h5M20 13h5M20 18h5", 1.6)}</>,
  __fallback: <>{box(4, 10, 24, 12, 2)}{line("M4 10h24v12H4Z")}{W(10, 23, 2.4)}{W(22, 23, 2.4)}</>,
};

// Claves heredadas. El catálogo inicial sembró "bike" donde el sistema de
// iconos llama "bicycle": sin esta equivalencia, una bicicleta se dibujaba con
// el glifo de reserva, que parece un bus. La migración normaliza los datos, y
// esta tabla cubre cualquier registro antiguo que aún llegue con la clave vieja.
const ICON_ALIASES: Record<string, string> = {
  bike: "bicycle",
  bicycl: "bicycle",
  moto: "motorcycle",
  auto: "car",
  camion: "truck",
  camión: "truck",
  efectivo: "cash",
  transferencia: "transfer",
  billetera: "wallet",
};

// resolveIconKey lleva cualquier clave al nombre canónico del catálogo.
export function resolveIconKey(name: string): string {
  const key = (name ?? "").trim().toLowerCase();
  const mapped = ICON_ALIASES[key] ?? key;
  return GLYPHS[mapped] ? mapped : "__fallback";
}

export const ICON_LABELS: Record<string, string> = {
  car: "Automóvil", suv: "Camioneta", pickup: "Pick-up", van: "Furgón",
  minibus: "Minibús", bus: "Autobús", truck: "Camión", trailer: "Remolque",
  motorcycle: "Motocicleta", scooter: "Scooter", bicycle: "Bicicleta",
  tricycle: "Triciclo", quad: "Cuatrimoto", taxi: "Taxi",
  ambulance: "Ambulancia", police: "Patrulla", tow: "Grúa",
  tractor: "Tractor", forklift: "Montacargas",
  cash: "Efectivo", coins: "Monedas", bank: "Banco", transfer: "Transferencia",
  card: "Tarjeta", credit: "Crédito", wallet: "Billetera", qr: "Código QR",
  mobile: "Pago móvil", pos: "Terminal", check: "Cheque", voucher: "Vale",
};

export function iconLabel(name: string): string {
  const key = resolveIconKey(name);
  return ICON_LABELS[key] ?? name;
}

type Props = { name: string; size?: number; className?: string; title?: string };

export function Icon({ name, size = 24, className, title }: Props) {
  const glyph = GLYPHS[resolveIconKey(name)];
  return (
    <svg viewBox="0 0 32 32" width={size} height={size} className={className}
         strokeLinecap="round" strokeLinejoin="round" focusable="false"
         role={title ? "img" : undefined} aria-label={title} aria-hidden={title ? undefined : true}>
      {glyph}
    </svg>
  );
}