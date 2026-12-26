package ports

import (
	"context"
	"time"
)

type OperatorRepository interface {
	Name(ctx context.Context) (string, error)
	SetName(ctx context.Context, name string, at time.Time) error
}
