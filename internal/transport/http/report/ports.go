package report

import "context"

type ReportApp interface {
	CreateReport(
		ctx context.Context,
		reporterID int,
		reportedPublicID string,
		reason string,
		details *string,
	) error
}
