package uiapi

import (
	"context"

	"github.com/4lcyon3/ezparking/internal/domain/catalog"
)

type CatalogRowDTO struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	IconKey       string `json:"iconKey"`
	RequiresPlate bool   `json:"requiresPlate"`
	Description   string `json:"description"`
	AmountMinor   int64  `json:"amountMinor"`
	Active        bool   `json:"active"`
	Archived      bool   `json:"archived"`
	UsageCount    int    `json:"usageCount"`
	InsideCount   int    `json:"insideCount"`
}

type RemovalInfoDTO struct {
	Active         bool `json:"active"`
	UsageCount     int  `json:"usageCount"`
	InsideCount    int  `json:"insideCount"`
	MustDeactivate bool `json:"mustDeactivate"`
	Blocked        bool `json:"blocked"`
	WillDelete     bool `json:"willDelete"`
	WillArchive    bool `json:"willArchive"`
}

func (s *ConfigService) Catalog(kind string) ([]CatalogRowDTO, error) {
	rows, err := s.svc.Catalog(context.Background(), catalog.Kind(kind))
	if err != nil {
		return nil, err
	}
	out := make([]CatalogRowDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, CatalogRowDTO{
			ID: r.ID, Name: r.Name, IconKey: r.IconKey, RequiresPlate: r.RequiresPlate,
			Description: r.Description, AmountMinor: r.AmountMinor,
			Active: r.Active, Archived: r.Archived,
			UsageCount: r.UsageCount, InsideCount: r.InsideCount,
		})
	}
	return out, nil
}

func (s *ConfigService) SaveCatalog(kind string, r CatalogRowDTO, operator string) error {
	return s.svc.SaveCatalog(context.Background(), catalog.Kind(kind), catalog.Row{
		ID: r.ID, Name: r.Name, IconKey: r.IconKey, RequiresPlate: r.RequiresPlate,
		Description: r.Description, AmountMinor: r.AmountMinor, Active: r.Active,
	}, operator)
}

func (s *ConfigService) SetCatalogActive(kind string, id int64, active bool, operator string) error {
	return s.svc.SetCatalogActive(context.Background(), catalog.Kind(kind), id, active, operator)
}

func (s *ConfigService) RemovalInfo(kind string, id int64) (RemovalInfoDTO, error) {
	i, err := s.svc.RemovalInfo(context.Background(), catalog.Kind(kind), id)
	if err != nil {
		return RemovalInfoDTO{}, err
	}
	return RemovalInfoDTO{
		Active: i.Active, UsageCount: i.UsageCount, InsideCount: i.InsideCount,
		MustDeactivate: i.MustDeactivate, Blocked: i.Blocked,
		WillDelete: i.WillDelete, WillArchive: i.WillArchive,
	}, nil
}

func (s *ConfigService) RemoveCatalog(kind string, id int64, operator string) (RemovalInfoDTO, error) {
	i, err := s.svc.Remove(context.Background(), catalog.Kind(kind), id, operator)
	if err != nil {
		return RemovalInfoDTO{}, err
	}
	return RemovalInfoDTO{
		Active: i.Active, UsageCount: i.UsageCount, InsideCount: i.InsideCount,
		MustDeactivate: i.MustDeactivate, Blocked: i.Blocked,
		WillDelete: i.WillDelete, WillArchive: i.WillArchive,
	}, nil
}

func (s *ConfigService) RestoreCatalog(kind string, id int64, operator string) error {
	return s.svc.RestoreCatalog(context.Background(), catalog.Kind(kind), id, operator)
}
