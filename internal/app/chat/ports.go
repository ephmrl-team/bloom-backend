package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ChatRepo interface {
	Create(chat *domain.RawChat) (*domain.Chat, error)
	UpdateChat(chat *domain.Chat) error
	GetByID(id int) (*domain.Chat, error)
	GetWithUsers(id, recipient int) (*domain.Chat, error)
	GetByUserID(userID int) ([]*domain.ChatWithLastMessage, error)
	Delete(id int) error
	DeleteForUser(chatID, userID int) (*domain.ChatDeletion, error)
}

type GroupMemberRepo interface {
	CreateMany(ctx context.Context, chatID int, invitedByID int, members []domain.GroupMember) error
	GetByGroupID(ctx context.Context, chatID int) ([]domain.GroupMember, error)
	GetByMemberAndChatID(ctx context.Context, memberID int, chatID int) (*domain.GroupMember, error)
	GetByMemberID(ctx context.Context, memberID int) ([]domain.GroupMember, error)
}

type MessageRepo interface {
	GetChatReadInfo(chatID, userID int) (*domain.ChatReadInfo, error)
	GetChatReadInfos(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error)
	GetByID(id, userID int) (*domain.Message, error)
	GetByIDs(ids []int, userID int) (map[int]*domain.Message, error)
}

type ChatMuteRepo interface {
	Upsert(chatID, userID int) (*domain.ChatMuteState, error)
	Delete(chatID, userID int) error
	GetChatMuteInfo(chatID, userID int) (*domain.ChatMuteInfo, error)
	GetMutedChatIDs(userID int, chatIDs []int) (map[int]bool, error)
	GetMutedUserIDs(chatID int, userIDs []int) ([]int, error)
}

type ChatPinRepo interface {
	Upsert(chatID, userID int) (*domain.ChatPinState, error)
	Delete(chatID, userID int) error
	GetChatPinInfo(chatID, userID int) (*domain.ChatPinInfo, error)
	GetPinnedChatIDs(userID int, chatIDs []int) (map[int]bool, error)
}

type BlockRepo interface {
	IsBlockedBetween(userA, userB int) (bool, error)
	GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error)
	GetBlockInfos(viewerID int, targetIDs []int) (map[int]*domain.UserBlockInfo, error)
	GetBlockedIDs(userA int, targetIDs []int) (map[int]bool, error)
}
