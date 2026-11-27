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
}

type GroupMemberRepo interface {
	GetByMemberAndChatID(ctx context.Context, memberID int, chatID int) (*domain.GroupMember, error)
}

type ChatApp interface {
	GetChatByID(ctx context.Context, user_id int, id int) (*domain.Chat, error)
}
