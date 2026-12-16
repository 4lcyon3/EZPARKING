package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
	"github.com/4lcyon3/ezparking/internal/infra/sqlite/sqlcgen"
)

type StayRepo struct{ db *sql.DB }

func NewStayRepo(db *sql.DB) *StayRepo { return &StayRepo{db: db} }

var _ ports.StayRepository = (*StayRepo)(nil)

func (r *StayRepo) Insert(ctx context.Context, s *stay.Stay) error {
	if !s.Plate.Valid() {
		return errors.New("placa inválida")
	}
	if s.QuantityContracted <= 0 {
		s.QuantityContracted = 1
	}
	if s.Occupancy == "" {
		s.Occupancy = stay.OccupancyInside
	}
	if s.Financial == "" {
		s.Financial = stay.FinancialPending
	}
	if s.Incident == "" {
		s.Incident = stay.IncidentNone
	}
	if s.TariffSnapshotJSON == "" {
		s.TariffSnapshotJSON = "{}"
	}

	id, err := sqlcgen.New(dbtx(ctx, r.db)).InsertStay(ctx, sqlcgen.InsertStayParams{
		TicketCode:         s.TicketCode,
		VehicleTypeID:      s.VehicleTypeID,
		PlacaNorm:          nullPlate(s.Plate),
		Descripcion:        nullString(s.Description),
		EntradaUtc:         formatTime(s.EntryAt),
		TariffVersionID:    s.TariffVersionID,
		CantidadContratada: int64(s.QuantityContracted),
		CoberturaHastaUtc:  formatTime(s.CoverageUntil),
		TariffSnapshotJson: s.TariffSnapshotJSON,
		Ocupacion:          string(s.Occupancy),
		Financiero:         string(s.Financial),
		Incidencia:         string(s.Incident),
		Operador:           nullString(s.Operator),
	})
	if err != nil {
		return mapConstraintError(err)
	}
	s.ID = id
	return nil
}

func (r *StayRepo) GetByID(ctx context.Context, id int64) (*stay.Stay, error) {
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetStayByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrStayNotFound
	}
	if err != nil {
		return nil, err
	}
	return toStay(row)
}

// GetActiveByPlate devuelve nil, nil cuando no hay ningún vehículo activo
// con esa placa: la ausencia es un resultado normal, no un error.
func (r *StayRepo) GetActiveByPlate(ctx context.Context, plate vehicle.Plate) (*stay.Stay, error) {
	if plate == "" {
		return nil, nil
	}
	row, err := sqlcgen.New(dbtx(ctx, r.db)).GetActiveStayByPlate(ctx, nullPlate(plate))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toStay(row)
}

func (r *StayRepo) CountInside(ctx context.Context) (int, error) {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).CountStaysInside(ctx)
	return int(n), err
}

func (r *StayRepo) MarkPaid(ctx context.Context, id int64, exitMode string, exitAt time.Time) error {
	q := sqlcgen.New(dbtx(ctx, r.db))
	var n int64
	var err error
	if exitMode == "AUTOMATICA" {
		n, err = q.MarkStayPaidAndOut(ctx, sqlcgen.MarkStayPaidAndOutParams{
			SalidaFisicaUtc: sql.NullString{String: formatTime(exitAt), Valid: true},
			ID:              id,
		})
	} else {
		n, err = q.MarkStayPaid(ctx, id)
	}
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		if _, e := r.GetByID(ctx, id); e != nil {
			return e
		}
		return domain.ErrStayAlreadyPaid
	}
	return nil
}

func (r *StayRepo) MarkOut(ctx context.Context, id int64, exitAt time.Time) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).MarkStayOut(ctx, sqlcgen.MarkStayOutParams{
		SalidaFisicaUtc: sql.NullString{String: formatTime(exitAt), Valid: true},
		ID:              id,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		if _, e := r.GetByID(ctx, id); e != nil {
			return e
		}
		return domain.ErrStayNotInside
	}
	return nil
}

func (r *StayRepo) MarkReopened(ctx context.Context, id int64) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).MarkStayReopened(ctx, id)
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		return domain.ErrStayNotFound
	}
	return nil
}

func toStay(row sqlcgen.Stay) (*stay.Stay, error) {
	entry, err := parseTime(row.EntradaUtc)
	if err != nil {
		return nil, fmt.Errorf("entrada inválida en estancia %d: %w", row.ID, err)
	}
	cover, err := parseTime(row.CoberturaHastaUtc)
	if err != nil {
		return nil, fmt.Errorf("cobertura inválida en estancia %d: %w", row.ID, err)
	}
	s := &stay.Stay{
		ID:                 row.ID,
		TicketCode:         row.TicketCode,
		VehicleTypeID:      row.VehicleTypeID,
		Plate:              vehicle.Plate(row.PlacaNorm.String),
		Description:        row.Descripcion.String,
		EntryAt:            entry,
		TariffVersionID:    row.TariffVersionID,
		QuantityContracted: int(row.CantidadContratada),
		CoverageUntil:      cover,
		TariffSnapshotJSON: row.TariffSnapshotJson,
		Occupancy:          stay.Occupancy(row.Ocupacion),
		Financial:          stay.Financial(row.Financiero),
		Incident:           stay.Incident(row.Incidencia),
		ExitMode:           row.SalidaModo.String,
		Operator:           row.Operador.String,
	}
	if row.SalidaFisicaUtc.Valid {
		t, err := parseTime(row.SalidaFisicaUtc.String)
		if err != nil {
			return nil, fmt.Errorf("salida inválida en estancia %d: %w", row.ID, err)
		}
		s.ExitAt = &t
	}
	return s, nil
}

func (r *StayRepo) NextTicketNumber(ctx context.Context) (int64, error) {
	return sqlcgen.New(dbtx(ctx, r.db)).NextTicketNumber(ctx)
}

func (r *StayRepo) UpdateDetails(ctx context.Context, s *stay.Stay) error {
	n, err := sqlcgen.New(dbtx(ctx, r.db)).UpdateStayDetails(ctx, sqlcgen.UpdateStayDetailsParams{
		PlacaNorm:          nullPlate(s.Plate),
		Descripcion:        nullString(s.Description),
		VehicleTypeID:      s.VehicleTypeID,
		TariffVersionID:    s.TariffVersionID,
		CantidadContratada: int64(s.QuantityContracted),
		CoberturaHastaUtc:  formatTime(s.CoverageUntil),
		TariffSnapshotJson: s.TariffSnapshotJSON,
		ID:                 s.ID,
	})
	if err != nil {
		return mapConstraintError(err)
	}
	if n == 0 {
		if _, e := r.GetByID(ctx, s.ID); e != nil {
			return e
		}
		return domain.ErrStayAlreadyPaid
	}
	return nil
}
