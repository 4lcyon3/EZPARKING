package config

import (
	"context"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/catalog"
	"github.com/4lcyon3/ezparking/internal/domain/money"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

// Catalog unifica los cuatro listados en la vista que consume la pantalla.
func (s *Service) Catalog(ctx context.Context, kind catalog.Kind) ([]catalog.Row, error) {
	switch kind {
	case catalog.KindTypes:
		rows, err := s.d.Types.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]catalog.Row, 0, len(rows))
		for _, v := range rows {
			out = append(out, catalog.Row{
				ID: v.ID, Name: v.Name, IconKey: v.IconKey, RequiresPlate: v.RequiresPlate,
				Active: v.Active, Archived: v.Archived,
				UsageCount: v.UsageCount, InsideCount: v.InsideCount,
			})
		}
		return out, nil

	case catalog.KindMethods:
		rows, err := s.d.Methods.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]catalog.Row, 0, len(rows))
		for _, m := range rows {
			out = append(out, catalog.Row{
				ID: m.ID, Name: m.Name, IconKey: m.IconKey,
				Active: m.Active, Archived: m.Archived, UsageCount: m.UsageCount,
			})
		}
		return out, nil

	case catalog.KindPenalties:
		rows, err := s.d.Penalties.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]catalog.Row, 0, len(rows))
		for _, p := range rows {
			out = append(out, catalog.Row{
				ID: p.ID, Name: p.Name, Description: p.Description, AmountMinor: int64(p.AmountMinor),
				Active: p.Active, Archived: p.Archived, UsageCount: p.UsageCount,
			})
		}
		return out, nil

	case catalog.KindCategories:
		rows, err := s.d.Categories.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]catalog.Row, 0, len(rows))
		for _, c := range rows {
			out = append(out, catalog.Row{
				ID: c.ID, Name: c.Name, Active: c.Active, Archived: c.Archived, UsageCount: c.UsageCount,
			})
		}
		return out, nil
	}
	return nil, domain.ErrCatalogNotFound
}

func (s *Service) SaveCatalog(ctx context.Context, kind catalog.Kind, r catalog.Row, operator string) error {
	switch kind {
	case catalog.KindTypes:
		return s.SaveVehicleType(ctx, catalog.VehicleType{
			ID: r.ID, Name: r.Name, IconKey: r.IconKey, RequiresPlate: r.RequiresPlate, Active: r.Active,
		}, operator)
	case catalog.KindMethods:
		return s.SavePaymentMethod(ctx, catalog.Method{
			ID: r.ID, Name: r.Name, IconKey: r.IconKey, Active: r.Active,
		}, operator)
	case catalog.KindPenalties:
		return s.SavePenalty(ctx, catalog.Penalty{
			ID: r.ID, Name: r.Name, Description: r.Description,
			AmountMinor: money.Amount(r.AmountMinor), Active: r.Active,
		}, operator)
	case catalog.KindCategories:
		return s.SaveExpenseCategory(ctx, catalog.Category{ID: r.ID, Name: r.Name, Active: r.Active}, operator)
	}
	return domain.ErrCatalogNotFound
}

func (s *Service) SetCatalogActive(ctx context.Context, kind catalog.Kind, id int64, active bool, operator string) error {
	switch kind {
	case catalog.KindTypes:
		return s.SetVehicleTypeActive(ctx, id, active, operator)
	case catalog.KindMethods:
		return s.SetPaymentMethodActive(ctx, id, active, operator)
	case catalog.KindPenalties:
		return s.SetPenaltyActive(ctx, id, active, operator)
	case catalog.KindCategories:
		return s.SetExpenseCategoryActive(ctx, id, active, operator)
	}
	return domain.ErrCatalogNotFound
}

type RemovalInfo struct {
	Active         bool
	UsageCount     int
	InsideCount    int
	MustDeactivate bool
	Blocked        bool
	WillDelete     bool
	WillArchive    bool
}

func (s *Service) RemovalInfo(ctx context.Context, kind catalog.Kind, id int64) (RemovalInfo, error) {
	rows, err := s.Catalog(ctx, kind)
	if err != nil {
		return RemovalInfo{}, err
	}
	var row *catalog.Row
	for i := range rows {
		if rows[i].ID == id {
			row = &rows[i]
		}
	}
	if row == nil {
		return RemovalInfo{}, domain.ErrCatalogNotFound
	}
	usage, inside, err := s.d.Lifecycle.Usage(ctx, kind, id)
	if err != nil {
		return RemovalInfo{}, err
	}
	info := RemovalInfo{Active: row.Active, UsageCount: usage, InsideCount: inside}
	switch {
	case row.Active:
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

// Remove exige el registro inactivo. Sin uso lo borra; con historial lo archiva
// para que los reportes y cobros ya registrados conserven su origen.
func (s *Service) Remove(ctx context.Context, kind catalog.Kind, id int64, operator string) (RemovalInfo, error) {
	info, err := s.RemovalInfo(ctx, kind, id)
	if err != nil {
		return RemovalInfo{}, err
	}
	if info.MustDeactivate {
		return RemovalInfo{}, domain.ErrCatalogMustBeInactive
	}
	if info.Blocked {
		return RemovalInfo{}, domain.ErrCatalogInside
	}
	now := s.d.Clock.Now().UTC()
	op := strings.TrimSpace(operator)

	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if info.WillDelete {
			if err := s.d.Lifecycle.Delete(c, kind, id); err != nil {
				return err
			}
			return s.audit(c, now, op, "CATALOGO_ELIMINADO", string(kind), id,
				encode(map[string]any{"uso": info.UsageCount}), "Registro de catálogo eliminado")
		}
		if err := s.d.Lifecycle.SetArchived(c, kind, id, true); err != nil {
			return err
		}
		return s.audit(c, now, op, "CATALOGO_ARCHIVADO", string(kind), id,
			encode(map[string]any{"archivado": true, "uso": info.UsageCount}), "Registro de catálogo archivado")
	})
	if err != nil {
		return RemovalInfo{}, err
	}
	return info, nil
}

func (s *Service) RestoreCatalog(ctx context.Context, kind catalog.Kind, id int64, operator string) error {
	now := s.d.Clock.Now().UTC()
	return s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Lifecycle.SetArchived(c, kind, id, false); err != nil {
			return err
		}
		return s.audit(c, now, strings.TrimSpace(operator), "CATALOGO_RESTAURADO", string(kind), id,
			encode(map[string]any{"archivado": false}), "Registro de catálogo restaurado")
	})
}

var _ = ports.AuditEntry{}
var _ = time.RFC3339
