// Package blacklist expone la administración de placas restringidas.
// El caso de uso de ingreso consume el puerto Lookup directamente:
// esta capa se ocupa únicamente de las operaciones del administrador.
package blacklist

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/4lcyon3/ezparking/internal/domain"
	dblacklist "github.com/4lcyon3/ezparking/internal/domain/blacklist"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/vehicle"
)

type Service struct {
	Repo  ports.BlacklistRepository
	Audit ports.AuditWriter
	Clock ports.Clock
}

func New(repo ports.BlacklistRepository, audit ports.AuditWriter, clock ports.Clock) *Service {
	return &Service{Repo: repo, Audit: audit, Clock: clock}
}

type Page struct {
	Items []dblacklist.Entry
	Total int
}

func (s *Service) List(ctx context.Context, active bool, query string, limit, offset int) (Page, error) {
	items, total, err := s.Repo.List(ctx, active, query, limit, offset)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Total: total}, nil
}

func (s *Service) Get(ctx context.Context, plate string) (*dblacklist.Entry, error) {
	return s.Repo.Get(ctx, vehicle.Normalize(plate))
}

func (s *Service) Add(ctx context.Context, plate, reason, operator string) error {
	p := vehicle.Normalize(plate)
	r := strings.TrimSpace(reason)
	op := strings.TrimSpace(operator)
	if err := s.Repo.Add(ctx, p, r, s.Clock.Now().UTC()); err != nil {
		return err
	}
	return s.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.Clock.Now().UTC(), Operator: op, Operation: "LISTA_NEGRA_AGREGAR",
		Entity: "blacklist", AfterJSON: encode(map[string]any{"placa": string(p), "motivo": r}),
		Description: "Agregada a lista negra " + string(p),
	})
}

func (s *Service) Remove(ctx context.Context, plate, operator string) error {
	p := vehicle.Normalize(plate)
	op := strings.TrimSpace(operator)
	if err := s.Repo.Remove(ctx, p); err != nil {
		return err
	}
	return s.Audit.Write(ctx, ports.AuditEntry{
		Timestamp: s.Clock.Now().UTC(), Operator: op, Operation: "LISTA_NEGRA_RETIRAR",
		Entity: "blacklist", BeforeJSON: encode(map[string]any{"placa": string(p)}),
		Description: "Retirada de lista negra " + string(p),
	})
}

func (s *Service) Update(ctx context.Context, plate, reason, operator string) error {
	return s.Add(ctx, plate, reason, operator)
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

var _ = domain.ErrBlacklistInvalid
