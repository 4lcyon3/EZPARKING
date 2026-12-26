import { VehicleService } from "../../../bindings/github.com/4lcyon3/ezparking/internal/uiapi";
import { toAppError, type AppError } from "../../lib/errors";
import { currentOperator } from "../../lib/operator";

export { toAppError, type AppError };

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
  operator?: string;
  allowBlacklisted?: boolean;
  // Solo de interfaz: el backend siempre registra y marca FUERA_HORARIO.
  // La confirmación previa vive en el diálogo y nunca viaja al binding.
  allowOutOfHours?: boolean;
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
  outOfHours: boolean;
  hoursDay: string;
  hoursWindow: string;
  hoursAt: string;
}

// wire construye el payload campo por campo. Un spread ciego arrastraría los
// campos de UX al contrato del backend y rompería la compilación.
function wire(r: RegisterReq) {
  return {
    vehicleTypeId: r.vehicleTypeId,
    plate: r.plate,
    description: r.description,
    schemeId: r.schemeId,
    quantity: r.quantity,
    operator: currentOperator(),
    allowBlacklisted: r.allowBlacklisted ?? false,
  };
}

export const api = {
  catalog: () => VehicleService.Catalog() as Promise<Catalog>,
  list: (r: {
    plate: string; vehicleTypeId: number; onlyInside: boolean;
    financial: string; sortBy: string; sortDesc: boolean;
    limit: number; offset: number;
  }) => VehicleService.List(r) as Promise<Page>,
  preview: (r: RegisterReq) => VehicleService.Preview(wire(r)) as Promise<Preview>,
  register: (r: RegisterReq) => VehicleService.Register(wire(r)) as Promise<Stay>,
  edit: (r: RegisterReq & { stayId: number }) =>
    VehicleService.Edit({ ...wire(r), stayId: r.stayId }) as Promise<Stay>,
};

export type { AppError as VehicleAppError };