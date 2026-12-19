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

	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	resetsAt := dayStart.Add(24 * time.Hour)

	totalRemaining := m.cfg.TotalLimit - snap.TotalUsed - snap.TotalReserved
	if totalRemaining < 0 {
		totalRemaining = 0
	}

	dailyRemaining := m.cfg.DailyLimit - snap.DailyUsed - snap.DailyReserved
	if dailyRemaining < 0 {
		dailyRemaining = 0
	}

	return &domain.MediaQuota{
		Daily: domain.MediaQuotaPeriod{
			Limit:     m.cfg.DailyLimit,
			Used:      snap.DailyUsed,
			Reserved:  snap.DailyReserved,
			Remaining: dailyRemaining,
			Day:       dayStart.Format("2006-01-02"),
			ResetsAt:  &resetsAt,
		},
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
