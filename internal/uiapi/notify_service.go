package uiapi

import (
	"context"
	"time"

	appnotify "github.com/4lcyon3/ezparking/internal/app/notify"
)

type NotifyService struct{ svc *appnotify.Service }

func NewNotifyService(s *appnotify.Service) *NotifyService { return &NotifyService{svc: s} }

type AlertDTO struct {
	Key       string `json:"key"`
	Code      string `json:"code"`
	Label     string `json:"label"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	Reference string `json:"reference"`
	StayID    int64  `json:"stayId"`
	At        string `json:"at"`
}

func (s *NotifyService) Pending() ([]AlertDTO, error) {
	alerts, err := s.svc.Pending(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]AlertDTO, 0, len(alerts))
	for _, a := range alerts {
		out = append(out, AlertDTO{
			Key: a.Key, Code: a.Code, Label: a.Label, Severity: string(a.Severity),
			Message: a.Message, Reference: a.Reference, StayID: a.StayID,
			At: a.At.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}
