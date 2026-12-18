package uiapi

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/app/billing"
)

type VoidPreviewDTO struct {
	ChargeID    int64    `json:"chargeId"`
	StayID      int64    `json:"stayId"`
	Ticket      string   `json:"ticket"`
	Plate       string   `json:"plate"`
	TotalMinor  int64    `json:"totalMinor"`
	Currency    string   `json:"currency"`
	MinorDigits int      `json:"minorDigits"`
	MethodName  string   `json:"methodName"`
	PaidAt      string   `json:"paidAt"`
	Occupancy   string   `json:"occupancy"`
	Immediate   bool     `json:"immediate"`
	PINRequired bool     `json:"pinRequired"`
	Reasons     []string `json:"reasons"`
}

type VoidRequest struct {
	StayID      int64  `json:"stayId"`
	Reason      string `json:"reason"`
	Description string `json:"description"`
	Operator    string `json:"operator"`
	PIN         string `json:"pin"`
}

type VoidResultDTO struct {
	StayID      int64  `json:"stayId"`
	Ticket      string `json:"ticket"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
	Immediate   bool   `json:"immediate"`
}

func (s *BillingService) VoidPreview(stayID int64, operator string) (VoidPreviewDTO, error) {
	p, err := s.svc.VoidPreview(context.Background(), stayID, operator)
	if err != nil {
		return VoidPreviewDTO{}, err
	}
	return VoidPreviewDTO{
		ChargeID: p.ChargeID, StayID: p.StayID, Ticket: p.Ticket, Plate: p.Plate,
		TotalMinor: p.TotalMinor, Currency: string(p.Currency), MinorDigits: p.Digits,
		MethodName: p.MethodName, PaidAt: p.PaidAt.UTC().Format(time.RFC3339),
		Occupancy: p.Occupancy, Immediate: p.Immediate, PINRequired: p.PINRequired,
		Reasons: p.Reasons,
	}, nil
}

func (s *BillingService) Void(r VoidRequest) (VoidResultDTO, error) {
	res, err := s.svc.Void(context.Background(), billing.VoidInput{
		StayID: r.StayID, Reason: r.Reason, Description: r.Description,
		Operator: r.Operator, PIN: r.PIN,
	})
	if err != nil {
		return VoidResultDTO{}, err
	}
	return VoidResultDTO{
		StayID: res.StayID, Ticket: res.Ticket, AmountMinor: res.AmountMinor,
		Currency: string(res.Currency), Immediate: res.Immediate,
	}, nil
}

func (s *BillingService) SetAdminPIN(pin string) error {
	return s.svc.SetAdminPIN(context.Background(), pin)
}
