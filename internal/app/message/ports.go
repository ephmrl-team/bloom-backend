package message

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type MessageRepo interface {
	Create(message *domain.Message) (*domain.Message, bool, error)
	MarkChatRead(chatID, userID, lastReadMessageID int, readAt time.Time) (*domain.ChatReadState, error)
	GetChatReadInfo(chatID, userID int) (*domain.ChatReadInfo, error)
	FilterMessageIDsByChat(chatID, userID int, ids []int) ([]int, error)
	GetChatLastReadMessage(chatID, userID int) (*domain.Message, error)
	GetChatMessagesAfter(chatID, afterID, count int) ([]*domain.Message, error)
	GetChatLatestMessages(chatID, count int) ([]*domain.Message, error)
	GetChatMessagesBefore(chatID, beforeID, count int) ([]*domain.Message, error)
	GetByID(id int) (*domain.Message, error)
	GetByIDs(ids []int) (map[int]*domain.Message, error)
	GetThreadInfo(chatID int, rootIDs []int) (map[int]*domain.ThreadInfo, error)
	GetThreadMessagesBefore(chatID, rootID, beforeID, count int) ([]*domain.Message, error)
	GetThreadMessagesAfter(chatID, rootID, afterID, count int) ([]*domain.Message, error)
	GetThreadLatestMessages(chatID, rootID, count int) ([]*domain.Message, error)
	HasThreadMessagesBefore(chatID, rootID, beforeID int) (bool, error)
	HasThreadMessagesAfter(chatID, rootID, afterID int) (bool, error)
}

type GroupMemberRepo interface {
	GetByMemberAndChatID(ctx context.Context, memberID int, chatID int) (*domain.GroupMember, error)
}

type ChatApp interface {
	GetChatByID(ctx context.Context, user_id int, id int) (*domain.Chat, error)
	GetOtherMember(chat *domain.Chat, memberID int) *domain.User
}

type BlockRepo interface {
	IsBlockedBetween(userA, userB int) (bool, error)
}
