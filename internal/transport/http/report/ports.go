package report

import "context"

type ReportApp interface {
	CreateReport(
		ctx context.Context,
		reporterID int,
		reportedPublicID string,
		chatID, messageID *int,
		reason string,
		details *string,
	) error
}
