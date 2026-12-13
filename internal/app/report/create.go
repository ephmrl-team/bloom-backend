package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (a *ReportApp) CreateReport(
	ctx context.Context,
	reporterID int,
	reportedPublicID string,
	reason string,
	details *string,
) error {
	if !domain.IsValidReportReason(reason) {
		return domain.InvalidData("invalid report reason")
	}
	if details != nil && len(*details) > 1000 {
		return domain.InvalidData("details too long")
	}

	reportedUser, err := a.users.GetByPublicID(reportedPublicID)
	if err != nil {
		return domain.NotFound("user not found")
	}
	if reportedUser.ID == reporterID {
		return domain.InvalidRequest("cannot report yourself")
	}

	exists, err := a.reports.ExistsRecent(ctx, reporterID, reportedUser.ID, time.Now().Add(-24*time.Hour))
	if err != nil {
		return domain.Failed("failed to check recent reports")
	}
	if exists {
		return domain.AlreadyExists("report already submitted recently")
	}

	_, err = a.reports.Create(ctx, &domain.Report{
		ReporterID:     reporterID,
		ReportedUserID: reportedUser.ID,
		Reason:         reason,
		Details:        details,
	})
	if err != nil {
		return domain.Failed("failed to create report")
	}
	return nil
}
