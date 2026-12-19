package media

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (m *MediaApp) Quota(ctx context.Context, userID int) (*domain.MediaQuota, error) {
	now := time.Now().UTC()

	snap, err := m.repo.GetQuota(ctx, userID, now)
	if err != nil {
		return nil, domain.Failed("failed to get quota")
	}

	totalRemaining := m.cfg.TotalLimit - snap.TotalUsed - snap.TotalReserved
	if totalRemaining < 0 {
		totalRemaining = 0
	}

	return &domain.MediaQuota{
		Total: domain.MediaQuotaPeriod{
			Limit:     m.cfg.TotalLimit,
			Used:      snap.TotalUsed,
			Reserved:  snap.TotalReserved,
			Remaining: totalRemaining,
		},
		Pending:     snap.Pending,
		MaxFileSize: m.cfg.MaxFileSize,
		MaxBlobSize: m.cfg.MaxBlobSize,
		MaxPending:  m.cfg.MaxPending,
	}, nil
}
