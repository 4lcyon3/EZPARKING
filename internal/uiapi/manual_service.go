package uiapi

import (
	"context"

	appmanual "github.com/4lcyon3/ezparking/internal/app/manual"
)

type ManualService struct{ svc *appmanual.Service }

func NewManualService(s *appmanual.Service) *ManualService { return &ManualService{svc: s} }

type ManualResultDTO struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	Format   string `json:"format"`
}

func (s *ManualService) Create(format, operator string) (ManualResultDTO, error) {
	res, err := s.svc.Create(context.Background(), format, resolveOperator(operator))
	if err != nil {
		return ManualResultDTO{}, err
	}
	return ManualResultDTO{Path: res.Path, Filename: res.Filename, Format: res.Format}, nil
}

func (s *ManualService) Open(path string) error {
	return s.svc.Open(context.Background(), path)
}
