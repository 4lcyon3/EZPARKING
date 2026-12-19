package uiapi

import (
	"context"
	"time"

	appexpense "github.com/4lcyon3/ezparking/internal/app/expense"
	dexpense "github.com/4lcyon3/ezparking/internal/domain/expense"
)

type ExpenseService struct{ svc *appexpense.Service }

func NewExpenseService(s *appexpense.Service) *ExpenseService { return &ExpenseService{svc: s} }

type ExpenseCategoryDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ExpenseDTO struct {
	ID           int64  `json:"id"`
	Concept      string `json:"concept"`
	CategoryID   int64  `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	AmountMinor  int64  `json:"amountMinor"`
	Currency     string `json:"currency"`
	At           string `json:"at"`
	Notes        string `json:"notes"`
	Operator     string `json:"operator"`
	Voided       bool   `json:"voided"`
	VoidReason   string `json:"voidReason"`
}

type ExpensePageDTO struct {
	Items       []ExpenseDTO `json:"items"`
	Total       int          `json:"total"`
	SumMinor    int64        `json:"sumMinor"`
	Currency    string       `json:"currency"`
	MinorDigits int          `json:"minorDigits"`
}

type ExpenseRequest struct {
	Concept     string `json:"concept"`
	CategoryID  int64  `json:"categoryId"`
	AmountMinor int64  `json:"amountMinor"`
	Notes       string `json:"notes"`
	Operator    string `json:"operator"`
}

type ExpenseListRequest struct {
	Query         string `json:"query"`
	CategoryID    int64  `json:"categoryId"`
	From          string `json:"from"`
	To            string `json:"to"`
	IncludeVoided bool   `json:"includeVoided"`
	Limit         int    `json:"limit"`
	Offset        int    `json:"offset"`
}

type ExpenseVoidRequest struct {
	ID       int64  `json:"id"`
	Reason   string `json:"reason"`
	Operator string `json:"operator"`
	PIN      string `json:"pin"`
}

func (s *ExpenseService) Categories() ([]ExpenseCategoryDTO, error) {
	cats, err := s.svc.Categories(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]ExpenseCategoryDTO, 0, len(cats))
	for _, c := range cats {
		out = append(out, ExpenseCategoryDTO{ID: c.ID, Name: c.Name})
	}
	return out, nil
}

func (s *ExpenseService) Register(r ExpenseRequest) (ExpenseDTO, error) {
	e, err := s.svc.Register(context.Background(), appexpense.RegisterInput{
		Concept: r.Concept, CategoryID: r.CategoryID, AmountMinor: r.AmountMinor,
		Notes: r.Notes, Operator: r.Operator,
	})
	if err != nil {
		return ExpenseDTO{}, err
	}
	return toExpenseDTO(e), nil
}

func (s *ExpenseService) Void(r ExpenseVoidRequest) error {
	return s.svc.Void(context.Background(), r.ID, r.Reason, r.Operator, r.PIN)
}

func (s *ExpenseService) List(r ExpenseListRequest) (ExpensePageDTO, error) {
	ctx := context.Background()
	f := dexpense.Filter{
		Query: r.Query, CategoryID: r.CategoryID,
		IncludeVoided: r.IncludeVoided, Limit: r.Limit, Offset: r.Offset,
	}
	if r.From != "" {
		t, err := time.Parse(time.RFC3339, r.From)
		if err != nil {
			return ExpensePageDTO{}, err
		}
		f.From = &t
	}
	if r.To != "" {
		t, err := time.Parse(time.RFC3339, r.To)
		if err != nil {
			return ExpensePageDTO{}, err
		}
		f.To = &t
	}
	page, err := s.svc.List(ctx, f)
	if err != nil {
		return ExpensePageDTO{}, err
	}
	out := ExpensePageDTO{
		Items:       make([]ExpenseDTO, 0, len(page.Items)),
		Total:       page.Total,
		SumMinor:    int64(page.SumMinor),
		Currency:    page.Currency,
		MinorDigits: page.Digits,
	}
	for i := range page.Items {
		out.Items = append(out.Items, toExpenseDTO(&page.Items[i]))
	}
	return out, nil
}

func (s *ExpenseService) PINRequired() (bool, error) {
	return s.svc.PINRequired(context.Background())
}

func toExpenseDTO(e *dexpense.Expense) ExpenseDTO {
	return ExpenseDTO{
		ID: e.ID, Concept: e.Concept, CategoryID: e.CategoryID, CategoryName: e.CategoryName,
		AmountMinor: int64(e.AmountMinor), Currency: string(e.Currency),
		At: e.At.UTC().Format(time.RFC3339), Notes: e.Notes, Operator: e.Operator,
		Voided: e.Voided, VoidReason: e.VoidReason,
	}
}
