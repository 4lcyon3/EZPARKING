package uiapi

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/ingress"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

// VehicleService es la capa de adaptación hacia la interfaz. Traduce DTOs y
// nada más: ninguna regla de negocio vive aquí.
type VehicleService struct{ svc *ingress.Service }

func NewVehicleService(s *ingress.Service) *VehicleService { return &VehicleService{svc: s} }

type SchemeDTO struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	VehicleTypeID  int64  `json:"vehicleTypeId"`
	Unit           string `json:"unit"`
	AllowsQuantity bool   `json:"allowsQuantity"`
}

type CatalogDTO struct {
	Types       []VehicleTypeDTO `json:"types"`
	Schemes     []SchemeDTO      `json:"schemes"`
	Currency    string           `json:"currency"`
	MinorDigits int              `json:"minorDigits"`
	Timezone    string           `json:"timezone"`
}

type StayDTO struct {
	ID              int64  `json:"id"`
	Ticket          string `json:"ticket"`
	VehicleTypeID   int64  `json:"vehicleTypeId"`
	VehicleTypeName string `json:"vehicleTypeName"`
	IconKey         string `json:"iconKey"`
	Plate           string `json:"plate"`
	Description     string `json:"description"`
	EntryAt         string `json:"entryAt"`
	CoverageUntil   string `json:"coverageUntil"`
	HasCoverage     bool   `json:"hasCoverage"`
	Quantity        int    `json:"quantity"`
	SchemeID        int64  `json:"schemeId"`
	SchemeName      string `json:"schemeName"`
	Occupancy       string `json:"occupancy"`
	Financial       string `json:"financial"`
	Incident        string `json:"incident"`
	ExitAt          string `json:"exitAt,omitempty"`
}

type PageDTO struct {
	Items []StayDTO `json:"items"`
	Total int       `json:"total"`
}

type RegisterRequest struct {
	VehicleTypeID    int64  `json:"vehicleTypeId"`
	Plate            string `json:"plate"`
	Description      string `json:"description"`
	SchemeID         int64  `json:"schemeId"`
	Quantity         int    `json:"quantity"`
	Operator         string `json:"operator"`
	AllowBlacklisted bool   `json:"allowBlacklisted"`
}

type EditRequest struct {
	StayID           int64  `json:"stayId"`
	VehicleTypeID    int64  `json:"vehicleTypeId"`
	Plate            string `json:"plate"`
	Description      string `json:"description"`
	SchemeID         int64  `json:"schemeId"`
	Quantity         int    `json:"quantity"`
	Operator         string `json:"operator"`
	AllowBlacklisted bool   `json:"allowBlacklisted"`
}

type ListRequest struct {
	Plate         string `json:"plate"`
	VehicleTypeID int64  `json:"vehicleTypeId"`
	OnlyInside    bool   `json:"onlyInside"`
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
	SortBy        string `json:"sortBy"`
	SortDesc      bool   `json:"sortDesc"`
	Financial     string `json:"financial"`
}

type PreviewDTO struct {
	Plate           string `json:"plate"`
	RequiresPlate   bool   `json:"requiresPlate"`
	SchemeName      string `json:"schemeName"`
	Unit            string `json:"unit"`
	Quantity        int    `json:"quantity"`
	HasCoverage     bool   `json:"hasCoverage"`
	CoverageUntil   string `json:"coverageUntil"`
	CoverageMinutes int    `json:"coverageMinutes"`
	ContractedMinor int64  `json:"contractedMinor"`
	Currency        string `json:"currency"`
	OutOfHours      bool   `json:"outOfHours"`
	HoursDay        string `json:"hoursDay"`
	HoursWindow     string `json:"hoursWindow"`
	HoursAt         string `json:"hoursAt"`
}

func (s *VehicleService) Catalog() (CatalogDTO, error) {
	c, err := s.svc.Catalog(context.Background())
	if err != nil {
		return CatalogDTO{}, err
	}
	out := CatalogDTO{
		Types:       make([]VehicleTypeDTO, 0, len(c.Types)),
		Schemes:     make([]SchemeDTO, 0, len(c.Schemes)),
		Currency:    string(c.Currency),
		MinorDigits: c.MinorDigits,
		Timezone:    c.Timezone,
	}
	for _, t := range c.Types {
		out.Types = append(out.Types, VehicleTypeDTO{ID: t.ID, Name: t.Name, IconKey: t.IconKey, RequiresPlate: t.RequiresPlate})
	}
	for _, sc := range c.Schemes {
		out.Schemes = append(out.Schemes, SchemeDTO{ID: sc.ID, Name: sc.Name, VehicleTypeID: sc.VehicleTypeID, Unit: string(sc.Unit), AllowsQuantity: sc.AllowsQuantity})
	}
	return out, nil
}

func (s *VehicleService) Preview(r RegisterRequest) (PreviewDTO, error) {
	p, err := s.svc.Preview(context.Background(), toRegisterInput(r))
	if err != nil {
		return PreviewDTO{}, err
	}
	out := PreviewDTO{
		Plate: string(p.Plate), RequiresPlate: p.RequiresPlate, SchemeName: p.SchemeName,
		Unit: string(p.Unit), Quantity: p.Quantity, HasCoverage: p.HasCoverage,
		CoverageMinutes: p.CoverageMinutes, ContractedMinor: p.ContractedMinor, Currency: p.Currency,
		OutOfHours: p.OutOfHours, HoursDay: p.HoursDay, HoursWindow: p.HoursWindow, HoursAt: p.HoursAt,
	}
	if p.HasCoverage {
		out.CoverageUntil = p.CoverageUntil.UTC().Format(time.RFC3339)
	}
	return out, nil
}

func (s *VehicleService) Register(r RegisterRequest) (StayDTO, error) {
	st, err := s.svc.Register(context.Background(), toRegisterInput(r))
	if err != nil {
		return StayDTO{}, err
	}
	return s.one(context.Background(), st)
}

func (s *VehicleService) Edit(r EditRequest) (StayDTO, error) {
	ctx := context.Background()
	st, err := s.svc.Edit(ctx, ingress.EditInput{
		StayID: r.StayID, VehicleTypeID: r.VehicleTypeID, Plate: r.Plate, Description: r.Description,
		SchemeID: r.SchemeID, Quantity: r.Quantity,
		Operator:         resolveOperator(r.Operator),
		AllowBlacklisted: r.AllowBlacklisted,
	})
	if err != nil {
		return StayDTO{}, err
	}
	return s.one(ctx, st)
}

func (s *VehicleService) List(r ListRequest) (PageDTO, error) {
	ctx := context.Background()
	f := stay.Filter{PlateQuery: r.Plate, TypeID: r.VehicleTypeID, Limit: r.Limit, Offset: r.Offset}
	f.SortBy, f.SortDesc = r.SortBy, r.SortDesc
	if r.Financial != "" {
		fin := stay.Financial(r.Financial)
		f.Financial = &fin
	}
	if r.OnlyInside {
		inside := stay.OccupancyInside
		f.Occupancy = &inside
	}
	page, err := s.svc.List(ctx, f)
	if err != nil {
		return PageDTO{}, err
	}
	types, err := s.typeMap(ctx)
	if err != nil {
		return PageDTO{}, err
	}
	out := PageDTO{Items: make([]StayDTO, 0, len(page.Items)), Total: page.Total}
	for i := range page.Items {
		out.Items = append(out.Items, toStayDTO(&page.Items[i], types))
	}
	return out, nil
}

func (s *VehicleService) one(ctx context.Context, st *stay.Stay) (StayDTO, error) {
	types, err := s.typeMap(ctx)
	if err != nil {
		return StayDTO{}, err
	}
	return toStayDTO(st, types), nil
}

func (s *VehicleService) typeMap(ctx context.Context) (map[int64]vehicle.Type, error) {
	types, err := s.svc.AllTypes(ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]vehicle.Type, len(types))
	for _, t := range types {
		m[t.ID] = t
	}
	return m, nil
}

func toRegisterInput(r RegisterRequest) ingress.RegisterInput {
	return ingress.RegisterInput{
		VehicleTypeID: r.VehicleTypeID, Plate: r.Plate, Description: r.Description,
		SchemeID: r.SchemeID, Quantity: r.Quantity,
		Operator:         resolveOperator(r.Operator),
		AllowBlacklisted: r.AllowBlacklisted,
	}
}

func toStayDTO(s *stay.Stay, types map[int64]vehicle.Type) StayDTO {
	d := StayDTO{
		ID: s.ID, Ticket: s.TicketCode, VehicleTypeID: s.VehicleTypeID,
		Plate: string(s.Plate), Description: s.Description,
		EntryAt:       s.EntryAt.UTC().Format(time.RFC3339),
		CoverageUntil: s.CoverageUntil.UTC().Format(time.RFC3339),
		Quantity:      s.QuantityContracted,
		Occupancy:     string(s.Occupancy), Financial: string(s.Financial), Incident: string(s.Incident),
	}
	if t, ok := types[s.VehicleTypeID]; ok {
		d.VehicleTypeName, d.IconKey = t.Name, t.IconKey
	}
	if s.ExitAt != nil {
		d.ExitAt = s.ExitAt.UTC().Format(time.RFC3339)
	}
	// Un snapshot ilegible no debe romper el listado: se degrada con elegancia.
	if snap, err := tariff.ParseSnapshot(s.TariffSnapshotJSON); err == nil {
		d.SchemeID, d.SchemeName = snap.SchemeID, snap.SchemeName
		d.HasCoverage = len(snap.Tiers) > 0 && snap.Tiers[0].Kind == tariff.TierBlock
	}
	return d
}
