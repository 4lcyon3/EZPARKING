package uiapi

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
	"github.com/4lcyon3/ezparking/internal/domain/settings"
)

type BillingService struct{ svc *billing.Service }

func NewBillingService(s *billing.Service) *BillingService { return &BillingService{svc: s} }

type PenaltyDTO struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AmountMinor int64  `json:"amountMinor"`
}

type MethodDTO struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	IconKey string `json:"iconKey"`
}

type BillingCatalogDTO struct {
	Penalties   []PenaltyDTO `json:"penalties"`
	Methods     []MethodDTO  `json:"methods"`
	ExitMode    string       `json:"exitMode"`
	Currency    string       `json:"currency"`
	MinorDigits int          `json:"minorDigits"`
}

type SegmentDTO struct {
	Order       int    `json:"order"`
	Kind        string `json:"kind"`
	From        string `json:"from"`
	To          string `json:"to"`
	Units       int    `json:"units"`
	UnitMinutes int    `json:"unitMinutes"`
	AmountMinor int64  `json:"amountMinor"`
	Note        string `json:"note"`
}

type QuoteDTO struct {
	StayID        int64        `json:"stayId"`
	Ticket        string       `json:"ticket"`
	Plate         string       `json:"plate"`
	VehicleTypeID int64        `json:"vehicleTypeId"`
	EntryAt       string       `json:"entryAt"`
	CutoffAt      string       `json:"cutoffAt"`
	StaySeconds   int64        `json:"staySeconds"`
	Currency      string       `json:"currency"`
	TariffMinor   int64        `json:"tariffMinor"`
	SchemeName    string       `json:"schemeName"`
	Segments      []SegmentDTO `json:"segments"`
	HasCoverage   bool         `json:"hasCoverage"`
	CoverageUntil string       `json:"coverageUntil"`
	Exceeded      bool         `json:"exceeded"`
}

type ChargeRequest struct {
	StayID         int64   `json:"stayId"`
	PenaltyIDs     []int64 `json:"penaltyIds"`
	MethodID       int64   `json:"methodId"`
	Reference      string  `json:"reference"`
	Operator       string  `json:"operator"`
	IdempotencyKey string  `json:"idempotencyKey"`
}

type PenaltyLineDTO struct {
	Name        string `json:"name"`
	AmountMinor int64  `json:"amountMinor"`
}

type ReceiptDTO struct {
	PaymentID      int64            `json:"paymentId"`
	StayID         int64            `json:"stayId"`
	Ticket         string           `json:"ticket"`
	TariffMinor    int64            `json:"tariffMinor"`
	PenaltiesMinor int64            `json:"penaltiesMinor"`
	TotalMinor     int64            `json:"totalMinor"`
	Currency       string           `json:"currency"`
	MethodName     string           `json:"methodName"`
	PaidAt         string           `json:"paidAt"`
	ExitRegistered bool             `json:"exitRegistered"`
	Lines          []PenaltyLineDTO `json:"lines"`
}

func (s *BillingService) Catalog() (BillingCatalogDTO, error) {
	c, err := s.svc.Catalog(context.Background())
	if err != nil {
		return BillingCatalogDTO{}, err
	}
	out := BillingCatalogDTO{
		Penalties: make([]PenaltyDTO, 0, len(c.Penalties)),
		Methods:   make([]MethodDTO, 0, len(c.Methods)),
		ExitMode:  string(c.ExitMode), Currency: string(c.Currency), MinorDigits: c.Digits,
	}
	for _, p := range c.Penalties {
		out.Penalties = append(out.Penalties, PenaltyDTO{ID: p.ID, Name: p.Name, Description: p.Description, AmountMinor: int64(p.AmountMinor)})
	}
	for _, m := range c.Methods {
		out.Methods = append(out.Methods, MethodDTO{ID: m.ID, Name: m.Name, IconKey: m.IconKey})
	}
	return out, nil
}

func (s *BillingService) Quote(stayID int64) (QuoteDTO, error) {
	q, err := s.svc.Quote(context.Background(), stayID)
	if err != nil {
		return QuoteDTO{}, err
	}
	out := QuoteDTO{
		StayID: q.StayID, Ticket: q.Ticket, Plate: q.Plate, VehicleTypeID: q.VehicleTypeID,
		EntryAt: q.EntryAt.UTC().Format(time.RFC3339), CutoffAt: q.CutoffAt.UTC().Format(time.RFC3339),
		StaySeconds: int64(q.Stay.Seconds()), Currency: string(q.Currency),
		TariffMinor: q.TariffMinor, SchemeName: q.SchemeName,
		Segments:    make([]SegmentDTO, 0, len(q.Segments)),
		HasCoverage: q.HasCoverage, Exceeded: q.Exceeded,
	}
	if q.HasCoverage {
		out.CoverageUntil = q.CoverageUntil.UTC().Format(time.RFC3339)
	}
	for _, sg := range q.Segments {
		out.Segments = append(out.Segments, SegmentDTO{
			Order: sg.Order, Kind: string(sg.Kind),
			From: sg.From.UTC().Format(time.RFC3339), To: sg.To.UTC().Format(time.RFC3339),
			Units: sg.Units, UnitMinutes: sg.UnitMinutes, AmountMinor: sg.AmountMinor, Note: sg.Note,
		})
	}
	return out, nil
}

func (s *BillingService) Charge(r ChargeRequest) (ReceiptDTO, error) {
	rec, err := s.svc.Charge(context.Background(), billing.ChargeInput{
		StayID: r.StayID, PenaltyIDs: r.PenaltyIDs, MethodID: r.MethodID,
		Reference: r.Reference, Operator: r.Operator, IdempotencyKey: r.IdempotencyKey,
	})
	if err != nil {
		return ReceiptDTO{}, err
	}
	out := ReceiptDTO{
		PaymentID: rec.PaymentID, StayID: rec.StayID, Ticket: rec.Ticket,
		TariffMinor: rec.TariffMinor, PenaltiesMinor: rec.PenaltiesMinor, TotalMinor: rec.TotalMinor,
		Currency: string(rec.Currency), MethodName: rec.MethodName,
		PaidAt: rec.PaidAt.UTC().Format(time.RFC3339), ExitRegistered: rec.ExitRegistered,
		Lines: make([]PenaltyLineDTO, 0, len(rec.Lines)),
	}
	for _, l := range rec.Lines {
		out.Lines = append(out.Lines, PenaltyLineDTO{Name: l.NameSnapshot, AmountMinor: int64(l.AmountMinor)})
	}
	return out, nil
}

func (s *BillingService) RegisterExit(stayID int64, operator string) error {
	return s.svc.RegisterExit(context.Background(), stayID, operator)
}

func (s *BillingService) SetExitMode(mode string) error {
	return s.svc.SetExitMode(context.Background(), settings.ParseExitMode(mode))
}
