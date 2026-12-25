package ports

import (
	"context"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/installation"
)

type OnboardingRepository interface {
	MarkDone(ctx context.Context, at time.Time) error

	HasActivity(ctx context.Context) (bool, error)

	SaveProfile(ctx context.Context, p installation.Profile) error

	ArchiveOtherTypes(ctx context.Context, keepID int64) ([]int64, error)
}
