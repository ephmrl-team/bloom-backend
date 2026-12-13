package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ReportRepo) CountUniqueReporters(ctx context.Context, reportedUserID int) (int, error) {
	query := `SELECT COUNT(DISTINCT reporter_id) FROM reports WHERE reported_user_id = $1`

	var count int
	start := time.Now()
	err := r.db.QueryRowxContext(ctx, query, reportedUserID).Scan(&count)
	metrics.ObserveDB("report_count_unique_reporters", time.Since(start), err)
	return count, err
}
