import { VehicleService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";

export interface VehicleType {
  id: number;
  name: string;
  iconKey: string;
  requiresPlate: boolean;
}

export interface Scheme {
  id: number;
  name: string;
  vehicleTypeId: number;
  unit: string;
  allowsQuantity: boolean;
}

export interface Catalog {
  types: VehicleType[];
  schemes: Scheme[];
  currency: string;
  minorDigits: number;
  timezone: string;
}

export interface Stay {
  id: number;
  ticket: string;
  vehicleTypeId: number;
  vehicleTypeName: string;
  iconKey: string;
  plate: string;
  description: string;
  entryAt: string;
  coverageUntil: string;
  hasCoverage: boolean;
  quantity: number;
  schemeId: number;
  schemeName: string;
  occupancy: string;
  financial: string;
  incident: string;
  exitAt?: string;
}

export interface Page {
  items: Stay[];
  total: number;
}

export interface RegisterReq {
  vehicleTypeId: number;
  plate: string;
  description: string;
  schemeId: number;
  quantity: number;
  operator: string;
  allowBlacklisted?: boolean;
}

export interface Preview {
  plate: string;
  requiresPlate: boolean;
  schemeName: string;
  unit: string;
  quantity: number;
  hasCoverage: boolean;
  coverageUntil: string;
  coverageMinutes: number;
  contractedMinor: number;
  currency: string;
}

export interface AppError {
  code: string;
  message: string;
  details?: Record<string, string>;
}

// toAppError mapea los errores de Go (serializados por MarshalError) a objetos
// manipulables en TypeScript. Si el backend devuelve JSON, lo parsea; si no,
// envuelve el mensaje en un objeto AppError genérico.
export function toAppError(e: unknown): AppError {
  const raw = e instanceof Error ? e.message : String(e);
  try {
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed.code === "string") return parsed as AppError;
  } catch {
    /* el backend no siempre devuelve JSON válido */
  }
  return { code: "UNKNOWN", message: raw };
}

export const api = {
  catalog: () => VehicleService.Catalog() as Promise<Catalog>,
  list: (r: { plate: string; vehicleTypeId: number; onlyInside: boolean; limit: number; offset: number;
    sortBy?: string; sortDesc?: boolean; financial?: string }) =>
    VehicleService.List({ sortBy: "", sortDesc: false, financial: "", ...r }) as Promise<Page>,
  preview: (r: RegisterReq) =>
    VehicleService.Preview({ ...r, allowBlacklisted: r.allowBlacklisted ?? false }) as Promise<Preview>,
  register: (r: RegisterReq) =>
    VehicleService.Register({ ...r, allowBlacklisted: r.allowBlacklisted ?? false }) as Promise<Stay>,
  edit: (r: RegisterReq & { stayId: number }) =>
    VehicleService.Edit({ ...r, allowBlacklisted: r.allowBlacklisted ?? false }) as Promise<Stay>,
};