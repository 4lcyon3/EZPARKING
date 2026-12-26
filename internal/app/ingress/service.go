package ingress

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/hours"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

type Deps struct {
	Stays        ports.StayRepository
	Types        ports.VehicleTypeRepository
	Tariffs      ports.TariffRepository
	Installation ports.InstallationRepository
	Blacklist    ports.BlacklistChecker
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
	Hours        ports.HoursRepository
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

type RegisterInput struct {
	VehicleTypeID    int64
	Plate            string
	Description      string
	SchemeID         int64
	Quantity         int
	Operator         string
	AllowBlacklisted bool // confirmación explícita tras la advertencia de lista negra
}

type EditInput struct {
	StayID           int64
	VehicleTypeID    int64
	Plate            string
	Description      string
	SchemeID         int64
	Quantity         int
	Operator         string
	AllowBlacklisted bool
}

type Preview struct {
	Plate           vehicle.Plate
	RequiresPlate   bool
	SchemeName      string
	Unit            tariff.SchemeUnit
	Quantity        int
	HasCoverage     bool
	CoverageUntil   time.Time
	CoverageMinutes int
	ContractedMinor int64
	Currency        string

	// Fuera de horario se informa AQUÍ, antes de registrar. El backend nunca
	// bloquea el ingreso: registra y marca. La advertencia previa necesita
	// estos tres datos para poder mostrarse; sin ellos la interfaz no tiene
	// forma de saber que el establecimiento está cerrado.
	OutOfHours  bool
	HoursDay    string
	HoursWindow string
	HoursAt     string
}

type plan struct {
	scheme   *tariff.Scheme
	version  *tariff.Version
	quantity int
	coverage time.Time
	hasCover bool
	snapshot string
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*stay.Stay, error) {
	now := s.d.Clock.Now().UTC()
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return nil, err
	}

	// Fuera de horario es un hecho del momento del ingreso: se persiste, no se
	// deriva. No bloquea el registro: el negocio puede aceptar el vehículo y
	// queda marcado en rojo para su revisión.
	incident := stay.IncidentNone
	if s.d.Hours != nil {
		sched, err := s.schedule(ctx)
		if err != nil {
			return nil, err
		}
		if !sched.IsOpenAt(now.In(prof.Location())) {
			incident = stay.Incident("FUERA_HORARIO")
		}
	}

	vt, plate, err := s.checkVehicle(ctx, in.VehicleTypeID, in.Plate, 0)
	if err != nil {
		return nil, err
	}
	if err := s.checkBlacklist(ctx, plate, in.AllowBlacklisted); err != nil {
		return nil, err
	}
	p, err := s.plan(ctx, in.SchemeID, vt.ID, in.Quantity, now, prof.Location())
	if err != nil {
		return nil, err
	}

	var created *stay.Stay
	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		n, err := s.d.Stays.NextTicketNumber(c)
		if err != nil {
			return err
		}
		st := &stay.Stay{
			TicketCode:         stay.TicketCode(n),
			VehicleTypeID:      vt.ID,
			Plate:              plate,
			Description:        strings.TrimSpace(in.Description),
			EntryAt:            now,
			TariffVersionID:    p.version.ID,
			QuantityContracted: p.quantity,
			CoverageUntil:      p.coverage,
			TariffSnapshotJSON: p.snapshot,
			Occupancy:          stay.OccupancyInside,
			Financial:          stay.FinancialPending,
			Incident:           incident,
			Operator:           strings.TrimSpace(in.Operator),
		}
		if err := s.d.Stays.Insert(c, st); err != nil {
			return err
		}
		if err := s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: st.Operator, Operation: "INGRESO",
			Entity: "stays", EntityID: st.ID, AfterJSON: encode(stayAudit(st)),
			Description: "Ingreso " + st.TicketCode,
		}); err != nil {
			return err
		}
		created = st
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// Edit permite cambiar placa, tipo, descripción y tarifa ANTES del cobro.
// La hora de ingreso es inmutable (§3.2) y la cobertura se recalcula desde ella.
func (s *Service) Edit(ctx context.Context, in EditInput) (*stay.Stay, error) {
	cur, err := s.d.Stays.GetByID(ctx, in.StayID)
	if err != nil {
		return nil, err
	}
	if cur.Financial != stay.FinancialPending {
		return nil, domain.ErrStayAlreadyPaid
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return nil, err
	}
	vt, plate, err := s.checkVehicle(ctx, in.VehicleTypeID, in.Plate, cur.ID)
	if err != nil {
		return nil, err
	}
	if err := s.checkBlacklist(ctx, plate, in.AllowBlacklisted); err != nil {
		return nil, err
	}
	p, err := s.plan(ctx, in.SchemeID, vt.ID, in.Quantity, cur.EntryAt, prof.Location())
	if err != nil {
		return nil, err
	}

	before := stayAudit(cur)
	updated := *cur
	updated.VehicleTypeID = vt.ID
	updated.Plate = plate
	updated.Description = strings.TrimSpace(in.Description)
	updated.TariffVersionID = p.version.ID
	updated.QuantityContracted = p.quantity
	updated.CoverageUntil = p.coverage
	updated.TariffSnapshotJSON = p.snapshot

	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)
	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Stays.UpdateDetails(c, &updated); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "EDICION_VEHICULO",
			Entity: "stays", EntityID: cur.ID,
			BeforeJSON: encode(before), AfterJSON: encode(stayAudit(&updated)),
			Description: "Edición de " + cur.TicketCode,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// Preview muestra al trabajador qué está vendiendo ANTES de confirmar: hasta
// cuándo llega la cobertura, cuánto cuesta lo contratado y si el instante
// actual cae fuera del horario laboral del establecimiento.
func (s *Service) Preview(ctx context.Context, in RegisterInput) (Preview, error) {
	now := s.d.Clock.Now().UTC()
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return Preview{}, err
	}
	vt, err := s.d.Types.Get(ctx, in.VehicleTypeID)
	if err != nil {
		return Preview{}, err
	}
	p, err := s.plan(ctx, in.SchemeID, vt.ID, in.Quantity, now, prof.Location())
	if err != nil {
		return Preview{}, err
	}
	local := now.In(prof.Location())
	out := Preview{
		Plate: vehicle.Normalize(in.Plate), RequiresPlate: vt.RequiresPlate,
		SchemeName: p.scheme.Name, Unit: p.scheme.Unit, Quantity: p.quantity,
		HasCoverage: p.hasCover, CoverageUntil: p.coverage, Currency: string(prof.Currency),
	}
	if p.hasCover {
		out.CoverageMinutes = int(p.coverage.Sub(now).Minutes())
		// Reutilizamos el motor: nada de duplicar la lógica de precios aquí.
		r, err := pricing.Calculate(pricing.Input{
			EntryAt: now, CutoffAt: p.coverage, Location: prof.Location(),
			Quantity: p.quantity, Tiers: p.version.Tiers,
		})
		if err != nil {
			return Preview{}, err
		}
		out.ContractedMinor = r.TotalMinor
	}

	if s.d.Hours != nil {
		sched, err := s.schedule(ctx)
		if err != nil {
			return Preview{}, err
		}
		out.HoursDay = hours.WeekdayNames[int(local.Weekday())]
		out.HoursWindow = hoursWindowLabel(sched[int(local.Weekday())])
		out.HoursAt = local.Format("15:04")
		out.OutOfHours = !sched.IsOpenAt(local)
	}
	return out, nil
}

func (s *Service) List(ctx context.Context, f stay.Filter) (stay.Page, error) {
	page, err := s.d.Stays.List(ctx, f)
	if err != nil {
		return stay.Page{}, err
	}
	now := s.d.Clock.Now().UTC()
	for i := range page.Items {
		page.Items[i].Incident = stay.DeriveIncident(&page.Items[i], now)
	}
	return page, nil
}

func (s *Service) Get(ctx context.Context, id int64) (*stay.Stay, error) {
	st, err := s.d.Stays.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	st.Incident = stay.DeriveIncident(st, s.d.Clock.Now().UTC())
	return st, nil
}

// schedule arma la semana completa. Un día sin fila queda con el valor cero,
// que IsOpenAt interpreta como horario mal formado y no penaliza al vehículo.
func (s *Service) schedule(ctx context.Context) (hours.Schedule, error) {
	var sched hours.Schedule
	days, err := s.d.Hours.List(ctx)
	if err != nil {
		return sched, err
	}
	for _, d := range days {
		if d.Weekday >= 0 && d.Weekday <= 6 {
			sched[d.Weekday] = d
		}
	}
	return sched, nil
}

func (s *Service) checkVehicle(ctx context.Context, typeID int64, raw string, selfID int64) (*vehicle.Type, vehicle.Plate, error) {
	vt, err := s.d.Types.Get(ctx, typeID)
	if err != nil {
		return nil, "", err
	}
	if !vt.Active {
		return nil, "", domain.ErrVehicleTypeInactive
	}
	plate := vehicle.Normalize(raw)
	if !plate.Valid() {
		return nil, "", domain.ErrPlateInvalid
	}
	if vt.RequiresPlate && plate == "" {
		return nil, "", domain.ErrPlateRequired
	}
	if plate != "" {
		active, err := s.d.Stays.GetActiveByPlate(ctx, plate)
		if err != nil {
			return nil, "", err
		}
		if active != nil && active.ID != selfID {
			return nil, "", domain.ErrPlateDuplicate
		}
	}
	return vt, plate, nil
}

// checkBlacklist verifica si la placa está activa en la lista negra.
// Si no hay repositorio configurado, o la placa está vacía, o el trabajador
// confirmó explícitamente tras la advertencia, no se bloquea el ingreso.
func (s *Service) checkBlacklist(ctx context.Context, plate vehicle.Plate, allowed bool) error {
	if s.d.Blacklist == nil || plate == "" || allowed {
		return nil
	}
	reason, found, err := s.d.Blacklist.Lookup(ctx, plate)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	return &BlacklistWarning{Plate: string(plate), Reason: reason}
}

// hoursWindowLabel describe la ventana de un día para los avisos de horario.
func hoursWindowLabel(d hours.Day) string {
	switch {
	case d.AlwaysOpen:
		return "24 h"
	case d.Closed:
		return "Cerrado"
	case d.OpenLocal == "" || d.CloseLocal == "":
		return "Sin definir"
	default:
		return d.OpenLocal + "–" + d.CloseLocal
	}
}

func (s *Service) plan(ctx context.Context, schemeID, typeID int64, qty int, entry time.Time, loc *time.Location) (plan, error) {
	sc, err := s.d.Tariffs.SchemeByID(ctx, schemeID)
	if err != nil {
		return plan{}, err
	}
	if !sc.Active {
		return plan{}, domain.ErrTariffSchemeInactive
	}
	if sc.VehicleTypeID != 0 && sc.VehicleTypeID != typeID {
		return plan{}, domain.ErrTariffTypeMismatch
	}
	v, err := s.d.Tariffs.LatestVersion(ctx, sc.ID)
	if err != nil {
		return plan{}, err
	}
	if qty < 1 || !sc.AllowsQuantity {
		qty = 1
	}
	coverage, has, err := pricing.Coverage(entry, v.Tiers, qty, loc)
	if err != nil {
		return plan{}, err
	}
	if !has {
		coverage = entry // tarifa por unidad: no hay periodo contratado
	}
	snap, err := tariff.NewSnapshot(sc, v, entry).JSON()
	if err != nil {
		return plan{}, err
	}
	return plan{scheme: sc, version: v, quantity: qty, coverage: coverage, hasCover: has, snapshot: snap}, nil
}

func stayAudit(s *stay.Stay) map[string]any {
	return map[string]any{
		"ticket": s.TicketCode, "placa": string(s.Plate), "tipo_id": s.VehicleTypeID,
		"entrada_utc":       s.EntryAt.UTC().Format(time.RFC3339),
		"tarifa_version_id": s.TariffVersionID, "cantidad": s.QuantityContracted,
		"cobertura_utc": s.CoverageUntil.UTC().Format(time.RFC3339),
		"ocupacion":     string(s.Occupancy), "financiero": string(s.Financial),
		"incidencia": string(s.Incident),
	}
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
