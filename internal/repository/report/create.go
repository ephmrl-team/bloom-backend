package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ReportRepo) Create(ctx context.Context, report *domain.Report) (*domain.Report, error) {
	query := `
		INSERT INTO reports (
			reporter_id, reported_user_id, chat_id, message_id, reason, details
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, reporter_id, reported_user_id, chat_id, message_id, reason, details, status, created_at
	`

	var created domain.Report
	start := time.Now()
	err := r.db.QueryRowxContext(ctx, query,
		report.ReporterID,
		report.ReportedUserID,
		report.ChatID,
		report.MessageID,
		report.Reason,
		report.Details,
	).StructScan(&created)
	metrics.ObserveDB("report_create", time.Since(start), err)
	if err != nil {
		return nil, err
	}
	return &created, nil
}
