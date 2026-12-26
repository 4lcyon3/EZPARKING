package uiapi

import (
	"context"
	"strings"

	appoperator "github.com/4lcyon3/ezparking/internal/app/operator"
)

type OperatorService struct{ svc *appoperator.Service }

func NewOperatorService(s *appoperator.Service) *OperatorService {
	return &OperatorService{svc: s}
}

func init() {
	errorCodes[appoperator.ErrNameInvalid] = "OPERATOR_NAME_INVALID"
}

func (s *OperatorService) Name() (string, error) {
	return s.svc.Name(context.Background())
}

func (s *OperatorService) SetName(name, actor string) (string, error) {
	return s.svc.SetName(context.Background(), name, actor)
}

var operatorSource func() string

func SetOperatorSource(f func() string) { operatorSource = f }

func resolveOperator(given string) string {
	given = strings.TrimSpace(given)
	if operatorSource != nil {
		if name := strings.TrimSpace(operatorSource()); name != "" {
			return name
		}
	}
	if given == "" {
		return appoperator.Fallback
	}
	return given
}
