package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ReportRepo) ExistsRecent(ctx context.Context, reporterID, reportedUserID int, since time.Time) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM reports
			WHERE reporter_id = $1
			  AND reported_user_id = $2
			  AND created_at >= $3
		)
	`

	var exists bool
	start := time.Now()
	err := r.db.QueryRowxContext(ctx, query, reporterID, reportedUserID, since).Scan(&exists)
	metrics.ObserveDB("report_exists_recent", time.Since(start), err)
	return exists, err
}
