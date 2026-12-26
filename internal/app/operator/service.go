package operator

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

var ErrNameInvalid = errors.New("el nombre del operador debe tener entre 2 y 40 caracteres")

const (
	MinNameLen = 2
	MaxNameLen = 40
	Fallback   = "operador"
)

type Deps struct {
	Repo  ports.OperatorRepository
	Audit ports.AuditWriter
	Clock ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

func (s *Service) Name(ctx context.Context) (string, error) {
	n, err := s.d.Repo.Name(ctx)
	if err != nil {
		return "", err
	}
	n = strings.TrimSpace(n)
	if n == "" {
		return Fallback, nil
	}
	return n, nil
}

func (s *Service) SetName(ctx context.Context, name, actor string) (string, error) {
	clean := strings.TrimSpace(name)
	if len(clean) < MinNameLen || len(clean) > MaxNameLen {
		return "", ErrNameInvalid
	}
	clean = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, clean)
	if len(clean) < MinNameLen {
		return "", ErrNameInvalid
	}

	now := s.now()
	before, err := s.d.Repo.Name(ctx)
	if err != nil {
		return "", err
	}
	if err := s.d.Repo.SetName(ctx, clean, now); err != nil {
		return "", err
	}
	if s.d.Audit != nil {
		if err := s.d.Audit.Write(ctx, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(actor), Operation: "CONFIG_OPERADOR",
			Entity: "operator_settings", EntityID: 1,
			BeforeJSON:  encode(map[string]any{"nombre": before}),
			AfterJSON:   encode(map[string]any{"nombre": clean}),
			Description: "Nombre del operador actualizado: " + clean,
		}); err != nil {
			return "", err
		}
	}
	return clean, nil
}

func (s *Service) now() time.Time {
	if s.d.Clock == nil {
		return time.Now().UTC()
	}
	return s.d.Clock.Now().UTC()
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
