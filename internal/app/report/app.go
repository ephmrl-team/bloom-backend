package report

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ReportApp struct {
	reports  ReportRepo
	users    UserRepo
	chats    ChatApp
	messages MessageRepo
}

func NewReportApp(reports ReportRepo, users UserRepo, chats ChatApp, messages MessageRepo) *ReportApp {
	return &ReportApp{reports: reports, users: users, chats: chats, messages: messages}
}

type ReportRepo interface {
	Create(ctx context.Context, report *domain.Report) (*domain.Report, error)
	ExistsRecent(ctx context.Context, reporterID, reportedUserID int, since time.Time) (bool, error)
	CountUniqueReporters(ctx context.Context, reportedUserID int) (int, error)
}

type UserRepo interface {
	GetByPublicID(id string) (*domain.User, error)
}

type ChatApp interface {
	GetChatByID(ctx context.Context, userID int, id int) (*domain.Chat, error)
}

type MessageRepo interface {
	GetByID(id int) (*domain.Message, error)
}
