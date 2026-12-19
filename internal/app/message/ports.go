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
	GetChatMessagesAfter(chatID, userID, afterID, count int) ([]*domain.Message, error)
	GetChatLatestMessages(chatID, userID, count int) ([]*domain.Message, error)
	GetChatMessagesBefore(chatID, userID, beforeID, count int) ([]*domain.Message, error)
	GetByID(id, userID int) (*domain.Message, error)
	GetByIDRaw(id int) (*domain.Message, error)
	GetByIDs(ids []int, userID int) (map[int]*domain.Message, error)
	GetThreadInfo(chatID, userID int, rootIDs []int) (map[int]*domain.ThreadInfo, error)
	GetThreadMessagesBefore(chatID, rootID, userID, beforeID, count int) ([]*domain.Message, error)
	GetThreadMessagesAfter(chatID, rootID, userID, afterID, count int) ([]*domain.Message, error)
	GetThreadLatestMessages(chatID, rootID, userID, count int) ([]*domain.Message, error)
	HasThreadMessagesBefore(chatID, rootID, userID, beforeID int) (bool, error)
	HasThreadMessagesAfter(chatID, rootID, userID, afterID int) (bool, error)
	Delete(chatID, messageID, userID int, forEveryone bool) (*domain.MessageDeletion, bool, error)
	GetDeletionsAfter(chatID, userID, afterID, count int) ([]*domain.MessageDeletion, error)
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
