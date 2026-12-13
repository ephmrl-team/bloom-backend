package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ReportApp struct {
	reports ReportRepo
	users   UserRepo
}

func NewReportApp(reports ReportRepo, users UserRepo) *ReportApp {
	return &ReportApp{reports: reports, users: users}
}

type ReportRepo interface {
	Create(ctx context.Context, report *domain.Report) (*domain.Report, error)
	ExistsRecent(ctx context.Context, reporterID, reportedUserID int, since time.Time) (bool, error)
	CountUniqueReporters(ctx context.Context, reportedUserID int) (int, error)
}

type UserRepo interface {
	GetByPublicID(id string) (*domain.User, error)
}
