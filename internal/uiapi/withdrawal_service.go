package uiapi

import (
	"context"
	"time"

	appwithdrawal "github.com/4lcyon3/ezparking/internal/app/withdrawal"
)

type WithdrawalService struct{ svc *appwithdrawal.Service }

func NewWithdrawalService(s *appwithdrawal.Service) *WithdrawalService {
	return &WithdrawalService{svc: s}
}

type WithdrawalReasonDTO struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type WithdrawalRequest struct {
	StayID      int64  `json:"stayId"`
	Reason      string `json:"reason"`
	Description string `json:"description"`
	Operator    string `json:"operator"`
}

type WithdrawalResultDTO struct {
	WithdrawalID       int64  `json:"withdrawalId"`
	StayID             int64  `json:"stayId"`
	Ticket             string `json:"ticket"`
	Reason             string `json:"reason"`
	EstimatedLossMinor int64  `json:"estimatedLossMinor"`
	Currency           string `json:"currency"`
	At                 string `json:"at"`
}

func (s *WithdrawalService) Reasons() []WithdrawalReasonDTO {
	src := appwithdrawal.Reasons()
	out := make([]WithdrawalReasonDTO, 0, len(src))
	for _, r := range src {
		out = append(out, WithdrawalReasonDTO{Code: r.Code, Label: r.Label})
	}
	return out
}

func (s *WithdrawalService) Register(r WithdrawalRequest) (WithdrawalResultDTO, error) {
	res, err := s.svc.Register(context.Background(), appwithdrawal.RegisterInput{
		StayID: r.StayID, Reason: r.Reason, Description: r.Description, Operator: r.Operator,
	})
	if err != nil {
		return WithdrawalResultDTO{}, err
	}
	return WithdrawalResultDTO{
		WithdrawalID: res.WithdrawalID, StayID: res.StayID, Ticket: res.Ticket, Reason: res.Reason,
		EstimatedLossMinor: res.EstimatedLossMinor, Currency: string(res.Currency),
		At: res.At.UTC().Format(time.RFC3339),
	}, nil
}

func (s *WithdrawalService) Revert(stayID int64, reason, operator string) error {
	return s.svc.Revert(context.Background(), stayID, reason, operator)
}
