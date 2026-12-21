// Package tariff administra el catálogo de tarifas. Publica versiones nuevas
// en lugar de editar las existentes: así ningún cobro pasado cambia de precio.
package tariff

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/pricing"
	dtariff "github.com/4lcyon3/ezparking/internal/domain/tariff"
)

type Deps struct {
	Tariffs      ports.TariffRepository
	Types        ports.VehicleTypeRepository
	Installation ports.InstallationRepository
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

// SchemeView es lo que el editor necesita para pintar una tarifa completa.
type SchemeView struct {
	Scheme  dtariff.Scheme
	Version *dtariff.Version // nil si el esquema aún no tiene versión publicada
}

func (s *Service) List(ctx context.Context) ([]SchemeView, error) {
	schemes, err := s.d.Tariffs.ListAllSchemes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SchemeView, 0, len(schemes))
	for _, sc := range schemes {
		v, err := s.d.Tariffs.LatestVersion(ctx, sc.ID)
		if err != nil && err != domain.ErrTariffVersionInvalid {
			return nil, err
		}
		out = append(out, SchemeView{Scheme: sc, Version: v})
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, schemeID int64) (SchemeView, error) {
	sc, err := s.d.Tariffs.SchemeByID(ctx, schemeID)
	if err != nil {
		return SchemeView{}, err
	}
	v, err := s.d.Tariffs.LatestVersion(ctx, schemeID)
	if err != nil && err != domain.ErrTariffVersionInvalid {
		return SchemeView{}, err
	}
	return SchemeView{Scheme: *sc, Version: v}, nil
}

func (s *Service) SetActive(ctx context.Context, schemeID int64, active bool, operator string) error {
	if err := s.d.Tariffs.SetSchemeActive(ctx, schemeID, active); err != nil {
		return err
	}
	return s.d.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.d.Clock.Now().UTC(), Operator: strings.TrimSpace(operator),
		Operation: "TARIFA_ESTADO", Entity: "tariff_schemes", EntityID: schemeID,
		AfterJSON:   encode(map[string]any{"activo": active}),
		Description: "Estado de tarifa actualizado",
	})
}

type SaveResult struct {
	SchemeID   int64
	VersionID  int64
	VersionNum int
	NewVersion bool
}

// Save valida el borrador con el motor y solo entonces escribe. Si los tramos
// no cambiaron, no publica una versión nueva: evita inflar el historial.
func (s *Service) Save(ctx context.Context, draft dtariff.Draft, operator string) (SaveResult, error) {
	name := strings.TrimSpace(draft.Name)
	if name == "" {
		return SaveResult{}, domain.ErrTariffNameRequired
	}
	if err := pricing.Validate(draft.Tiers); err != nil {
		return SaveResult{}, err
	}
	draft.Tiers = dtariff.NormalizeTiers(draft.Tiers)
	if draft.VehicleTypeID != 0 {
		if _, err := s.d.Types.Get(ctx, draft.VehicleTypeID); err != nil {
			return SaveResult{}, err
		}
	}
	unit := draft.Unit
	if unit == "" {
		unit = dtariff.UnitHour
	}

	now := s.d.Clock.Now().UTC()
	op := strings.TrimSpace(operator)
	var res SaveResult

	err := s.d.Tx.Within(ctx, func(c context.Context) error {
		sc := &dtariff.Scheme{
			ID: draft.SchemeID, Name: name, VehicleTypeID: draft.VehicleTypeID,
			Unit: unit, AllowsQuantity: draft.AllowsQuantity, Active: true,
		}
		var before *dtariff.Version
		if sc.ID == 0 {
			if err := s.d.Tariffs.InsertScheme(c, sc); err != nil {
				return err
			}
		} else {
			current, err := s.d.Tariffs.SchemeByID(c, sc.ID)
			if err != nil {
				return err
			}
			sc.Active = current.Active
			if err := s.d.Tariffs.UpdateScheme(c, sc); err != nil {
				return err
			}
			v, err := s.d.Tariffs.LatestVersion(c, sc.ID)
			if err != nil && err != domain.ErrTariffVersionInvalid {
				return err
			}
			before = v
		}
		res.SchemeID = sc.ID

		unchanged := before != nil && dtariff.SameTiers(before.Tiers, draft.Tiers)
		if unchanged {
			res.VersionID, res.VersionNum = before.ID, before.Version
			return nil
		}

		v, err := s.d.Tariffs.PublishVersion(c, sc.ID, draft.Tiers, now)
		if err != nil {
			return err
		}
		res.VersionID, res.VersionNum, res.NewVersion = v.ID, v.Version, true

		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: op, Operation: "TARIFA_PUBLICADA",
			Entity: "tariff_scheme_versions", EntityID: v.ID,
			BeforeJSON:  encode(versionAudit(before)),
			AfterJSON:   encode(map[string]any{"esquema": name, "version": v.Version, "tramos": v.Tiers}),
			Description: "Tarifa " + name + " · versión " + itoa(v.Version),
		})
	})
	if err != nil {
		return SaveResult{}, err
	}
	return res, nil
}

type PreviewInput struct {
	Tiers       []dtariff.Tier
	StayMinutes int
	Quantity    int
}

type PreviewResult struct {
	TotalMinor int64
	Currency   string
	Digits     int
	Segments   []pricing.Segment
	HasCover   bool
	CoverUntil time.Time
}

// Preview calcula con los tramos propuestos SIN guardar nada. Usa el mismo
// motor que el cobro real: lo que se ve en el editor es lo que se cobrará.
func (s *Service) Preview(ctx context.Context, in PreviewInput) (PreviewResult, error) {
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return PreviewResult{}, err
	}
	entry := s.d.Clock.Now().UTC()
	if in.StayMinutes < 0 {
		in.StayMinutes = 0
	}
	cutoff := entry.Add(time.Duration(in.StayMinutes) * time.Minute)

	res, err := pricing.Calculate(pricing.Input{
		EntryAt: entry, CutoffAt: cutoff, Location: prof.Location(),
		Quantity: in.Quantity, Tiers: in.Tiers,
	})
	if err != nil {
		return PreviewResult{}, err
	}
	return PreviewResult{
		TotalMinor: res.TotalMinor, Currency: string(prof.Currency), Digits: prof.MinorDigits,
		Segments: res.Segments, HasCover: res.HasCoverage, CoverUntil: res.CoverageUntil,
	}, nil
}

func versionAudit(v *dtariff.Version) map[string]any {
	if v == nil {
		return map[string]any{"version": nil}
	}
	return map[string]any{"version": v.Version, "tramos": v.Tiers}
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

type DeleteInfo struct {
	Active         bool
	UsageCount     int
	InsideCount    int
	MustDeactivate bool // hay que desactivar antes de eliminar
	Blocked        bool // hay vehículos dentro
	WillDelete     bool // borrado físico
	WillArchive    bool // pasa a archivada
}

func (s *Service) DeleteInfo(ctx context.Context, schemeID int64) (DeleteInfo, error) {
	sc, err := s.d.Tariffs.SchemeByID(ctx, schemeID)
	if err != nil {
		return DeleteInfo{}, err
	}
	usage, err := s.d.Tariffs.CountSchemeUsage(ctx, schemeID)
	if err != nil {
		return DeleteInfo{}, err
	}
	inside, err := s.d.Tariffs.CountSchemeInside(ctx, schemeID)
	if err != nil {
		return DeleteInfo{}, err
	}
	info := DeleteInfo{Active: sc.Active, UsageCount: usage, InsideCount: inside}
	switch {
	case sc.Active:
		info.MustDeactivate = true
	case inside > 0:
		info.Blocked = true
	case usage == 0:
		info.WillDelete = true
	default:
		info.WillArchive = true
	}
	return info, nil
}

// Delete exige la tarifa inactiva. Sin historial la borra de verdad; con
// historial la archiva: sale de la lista de gestión pero sus versiones siguen
// disponibles para los reportes y cobros ya registrados.
func (s *Service) Delete(ctx context.Context, schemeID int64, operator string) (DeleteInfo, error) {
	sc, err := s.d.Tariffs.SchemeByID(ctx, schemeID)
	if err != nil {
		return DeleteInfo{}, err
	}
	info, err := s.DeleteInfo(ctx, schemeID)
	if err != nil {
		return DeleteInfo{}, err
	}
	if info.MustDeactivate {
		return DeleteInfo{}, domain.ErrTariffMustBeInactive
	}
	if info.Blocked {
		return DeleteInfo{}, domain.ErrTariffInside
	}

	now := s.d.Clock.Now().UTC()
	op := strings.TrimSpace(operator)

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if info.WillDelete {
			if err := s.d.Tariffs.DeleteScheme(c, schemeID); err != nil {
				return err
			}
			return s.d.Audit.Write(c, ports.AuditEntry{
				Timestamp: now, Operator: op, Operation: "TARIFA_ELIMINADA",
				Entity: "tariff_schemes", EntityID: schemeID,
				BeforeJSON:  encode(map[string]any{"nombre": sc.Name, "unidad": string(sc.Unit)}),
				Description: "Tarifa eliminada " + sc.Name,
			})
		}
		if err := s.d.Tariffs.SetSchemeArchived(c, schemeID, true); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: op, Operation: "TARIFA_ARCHIVADA",
			Entity: "tariff_schemes", EntityID: schemeID,
			BeforeJSON:  encode(map[string]any{"nombre": sc.Name, "activo": sc.Active}),
			AfterJSON:   encode(map[string]any{"archivado": true, "estancias_historicas": info.UsageCount}),
			Description: "Tarifa archivada " + sc.Name,
		})
	})
	if err != nil {
		return DeleteInfo{}, err
	}
	return info, nil
}

// Restore devuelve una tarifa archivada a la lista de gestión, inactiva.
// El administrador decide después si la reactiva.
func (s *Service) Restore(ctx context.Context, schemeID int64, operator string) error {
	sc, err := s.d.Tariffs.SchemeByID(ctx, schemeID)
	if err != nil {
		return err
	}
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Tariffs.SetSchemeArchived(c, schemeID, false); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(operator), Operation: "TARIFA_RESTAURADA",
			Entity: "tariff_schemes", EntityID: schemeID,
			AfterJSON:   encode(map[string]any{"archivado": false, "nombre": sc.Name}),
			Description: "Tarifa restaurada " + sc.Name,
		})
	})
}
