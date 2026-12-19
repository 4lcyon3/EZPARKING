package uiapi

import (
	"context"
	"time"

	appreport "github.com/4lcyon3/ezparking/internal/app/report"
	dreport "github.com/4lcyon3/ezparking/internal/domain/report"
)

type ReportService struct{ svc *appreport.Service }

func NewReportService(s *appreport.Service) *ReportService { return &ReportService{svc: s} }

type ReportFilter struct {
	RangeCode     string `json:"rangeCode"`
	From          string `json:"from"`
	To            string `json:"to"`
	Kind          string `json:"kind"`
	MethodID      int64  `json:"methodId"`
	CategoryID    int64  `json:"categoryId"`
	Query         string `json:"query"`
	IncludeVoided bool   `json:"includeVoided"`
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
}

type BalanceDTO struct {
	GrossMinor     int64  `json:"grossMinor"`
	ReversalsMinor int64  `json:"reversalsMinor"`
	NetMinor       int64  `json:"netMinor"`
	PenaltiesMinor int64  `json:"penaltiesMinor"`
	ExpensesMinor  int64  `json:"expensesMinor"`
	ProfitMinor    int64  `json:"profitMinor"`
	ChargesCount   int    `json:"chargesCount"`
	ReversalsCount int    `json:"reversalsCount"`
	ExpensesCount  int    `json:"expensesCount"`
	Currency       string `json:"currency"`
	MinorDigits    int    `json:"minorDigits"`
	From           string `json:"from"`
	To             string `json:"to"`
}

type MovementDTO struct {
	At          string `json:"at"`
	Kind        string `json:"kind"`
	Reference   string `json:"reference"`
	Detail      string `json:"detail"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
	Operator    string `json:"operator"`
	Voided      bool   `json:"voided"`
}

type MovementPageDTO struct {
	Items []MovementDTO `json:"items"`
	Total int           `json:"total"`
}

type ExportResultDTO struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	Rows     int    `json:"rows"`
}

func (s *ReportService) resolve(ctx context.Context, r ReportFilter) (dreport.Filter, error) {
	from, to, err := s.svc.ResolveRange(ctx, r.RangeCode, r.From, r.To)
	if err != nil {
		return dreport.Filter{}, err
	}
	return dreport.Filter{
		From: from, To: to, Kind: dreport.Kind(r.Kind),
		MethodID: r.MethodID, CategoryID: r.CategoryID, Query: r.Query,
		IncludeVoided: r.IncludeVoided, Limit: r.Limit, Offset: r.Offset,
	}, nil
}

func (s *ReportService) Balance(r ReportFilter) (BalanceDTO, error) {
	ctx := context.Background()
	f, err := s.resolve(ctx, r)
	if err != nil {
		return BalanceDTO{}, err
	}
	b, err := s.svc.Balance(ctx, f.From, f.To)
	if err != nil {
		return BalanceDTO{}, err
	}
	return BalanceDTO{
		GrossMinor: b.GrossMinor, ReversalsMinor: b.ReversalsMinor, NetMinor: b.NetMinor(),
		PenaltiesMinor: b.PenaltiesMinor, ExpensesMinor: b.ExpensesMinor, ProfitMinor: b.ProfitMinor(),
		ChargesCount: b.ChargesCount, ReversalsCount: b.ReversalsCount, ExpensesCount: b.ExpensesCount,
		Currency: b.Currency, MinorDigits: b.Digits,
		From: b.From.UTC().Format(time.RFC3339), To: b.To.UTC().Format(time.RFC3339),
	}, nil
}

func (s *ReportService) Movements(r ReportFilter) (MovementPageDTO, error) {
	ctx := context.Background()
	f, err := s.resolve(ctx, r)
	if err != nil {
		return MovementPageDTO{}, err
	}
	page, err := s.svc.Movements(ctx, f)
	if err != nil {
		return MovementPageDTO{}, err
	}
	out := MovementPageDTO{Items: make([]MovementDTO, 0, len(page.Items)), Total: page.Total}
	for _, m := range page.Items {
		out.Items = append(out.Items, MovementDTO{
			At: m.At.UTC().Format(time.RFC3339), Kind: string(m.Kind),
			Reference: m.Reference, Detail: m.Detail, AmountMinor: m.AmountMinor,
			Currency: m.Currency, Operator: m.Operator, Voided: m.Voided,
		})
	}
	return out, nil
}

func (s *ReportService) Export(r ReportFilter, format string) (ExportResultDTO, error) {
	ctx := context.Background()
	f, err := s.resolve(ctx, r)
	if err != nil {
		return ExportResultDTO{}, err
	}
	res, err := s.svc.Export(ctx, f, dreport.Format(format))
	if err != nil {
		return ExportResultDTO{}, err
	}
	return ExportResultDTO{Path: res.Path, Filename: res.Filename, Rows: res.Rows}, nil
}

func (s *ReportService) OpenExport(path string) error {
	return s.svc.OpenExport(context.Background(), path)
}
