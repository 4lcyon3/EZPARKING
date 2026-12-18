package uiapi

import (
	"context"
	"time"

	appblacklist "github.com/4lcyon3/ezparking/internal/app/blacklist"
	"github.com/4lcyon3/ezparking/internal/domain/blacklist"
)

type BlacklistService struct{ svc *appblacklist.Service }

func NewBlacklistService(s *appblacklist.Service) *BlacklistService {
	return &BlacklistService{svc: s}
}

type BlacklistEntryDTO struct {
	ID        int64  `json:"id"`
	Plate     string `json:"plate"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"createdAt"`
	Active    bool   `json:"active"`
}

type BlacklistPageDTO struct {
	Items []BlacklistEntryDTO `json:"items"`
	Total int                 `json:"total"`
}

type BlacklistMutation struct {
	Plate    string `json:"plate"`
	Reason   string `json:"reason"`
	Operator string `json:"operator"`
}

func toDTO(e *blacklist.Entry) BlacklistEntryDTO {
	return BlacklistEntryDTO{
		ID: e.ID, Plate: e.Plate, Reason: e.Reason,
		CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339), Active: e.Active,
	}
}

func (s *BlacklistService) List(active bool, query string, limit, offset int) (BlacklistPageDTO, error) {
	if limit <= 0 {
		limit = 50
	}
	page, err := s.svc.List(context.Background(), active, query, limit, offset)
	if err != nil {
		return BlacklistPageDTO{}, err
	}
	out := BlacklistPageDTO{Items: make([]BlacklistEntryDTO, 0, len(page.Items)), Total: page.Total}
	for i := range page.Items {
		out.Items = append(out.Items, toDTO(&page.Items[i]))
	}
	return out, nil
}

func (s *BlacklistService) Get(plate string) (BlacklistEntryDTO, error) {
	e, err := s.svc.Get(context.Background(), plate)
	if err != nil {
		return BlacklistEntryDTO{}, err
	}
	return toDTO(e), nil
}

func (s *BlacklistService) Add(r BlacklistMutation) error {
	return s.svc.Add(context.Background(), r.Plate, r.Reason, r.Operator)
}

func (s *BlacklistService) Update(r BlacklistMutation) error {
	return s.svc.Update(context.Background(), r.Plate, r.Reason, r.Operator)
}

func (s *BlacklistService) Remove(plate, operator string) error {
	return s.svc.Remove(context.Background(), plate, operator)
}
