package uiapi

import (
	"context"
	"time"

	appmetrics "github.com/4lcyon3/ezparking/internal/app/metrics"
	dmetrics "github.com/4lcyon3/ezparking/internal/domain/metrics"
)

type DashboardService struct{ svc *appmetrics.Service }

func NewDashboardService(s *appmetrics.Service) *DashboardService {
	return &DashboardService{svc: s}
}

type PointDTO struct {
	Label    string `json:"label"`
	NetMinor int64  `json:"netMinor"`
	Charges  int    `json:"charges"`
}

type SummaryDTO struct {
	InsideNow      int    `json:"insideNow"`
	Exited         int    `json:"exited"`
	Thefts         int    `json:"thefts"`
	GrossMinor     int64  `json:"grossMinor"`
	ReversalsMinor int64  `json:"reversalsMinor"`
	NetMinor       int64  `json:"netMinor"`
	PenaltiesMinor int64  `json:"penaltiesMinor"`
	ChargesCount   int    `json:"chargesCount"`
	Currency       string `json:"currency"`
	MinorDigits    int    `json:"minorDigits"`
	From           string `json:"from"`
	To             string `json:"to"`
	RangeCode      string `json:"rangeCode"`
}

type OverviewDTO struct {
	Summary SummaryDTO `json:"summary"`
	Series  []PointDTO `json:"series"`
}

func (s *DashboardService) Overview(rangeCode string) (OverviewDTO, error) {
	ov, err := s.svc.Overview(context.Background(), dmetrics.RangeCode(rangeCode))
	if err != nil {
		return OverviewDTO{}, err
	}
	out := OverviewDTO{
		Summary: SummaryDTO{
			InsideNow: ov.Summary.InsideNow, Exited: ov.Summary.Exited, Thefts: ov.Summary.Thefts,
			GrossMinor: ov.Summary.Money.GrossMinor, ReversalsMinor: ov.Summary.Money.ReversalsMinor,
			NetMinor: ov.Summary.Money.NetMinor(), PenaltiesMinor: ov.Summary.Money.PenaltiesMinor,
			ChargesCount: ov.Summary.Money.ChargesCount,
			Currency:     ov.Summary.Currency, MinorDigits: ov.Summary.Digits,
			From:      ov.Summary.From.UTC().Format(time.RFC3339),
			To:        ov.Summary.To.UTC().Format(time.RFC3339),
			RangeCode: string(ov.Summary.RangeCode),
		},
		Series: make([]PointDTO, 0, len(ov.Series)),
	}
	for _, p := range ov.Series {
		out.Series = append(out.Series, PointDTO{Label: p.Label, NetMinor: p.NetMinor, Charges: p.Charges})
	}
	return out, nil
}
