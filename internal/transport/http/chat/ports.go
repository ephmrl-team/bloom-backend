package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ChatApp interface {
	CreatePrivateChat(user_id, recipient int, handshake domain.Handshake) (*domain.Chat, error)
	GetChatByID(ctx context.Context, user_id int, id int) (*domain.Chat, error)
	GetChatState(ctx context.Context, user_id, chatID int) (*domain.ChatState, error)
	GetChatsByUserID(user_id int) ([]*domain.ChatWithLastMessage, error)
	GetChatWithUsers(user_id, recipient int) (*domain.Chat, error)
	GetOtherMember(chat *domain.Chat, memberID int) *domain.User
	MuteChat(ctx context.Context, user_id, chatID int) (*domain.ChatMuteState, error)
	UnmuteChat(ctx context.Context, user_id, chatID int) error
	PinChat(ctx context.Context, user_id, chatID int) (*domain.ChatPinState, error)
	UnpinChat(ctx context.Context, user_id, chatID int) error
	DeleteChat(ctx context.Context, user_id, chatID int, forEveryone bool) (*domain.ChatDeletion, *domain.Chat, []int, error)
	SetChatWallpaper(ctx context.Context, userID, chatID int, scope, payload string, uploadID int64) (*domain.ChatWallpaperEvent, []int, error)
	DeleteChatWallpaper(ctx context.Context, userID, chatID int, scope string) (*domain.ChatWallpaperEvent, []int, error)
	IsBlockedBetween(userA, userB int) (bool, error)
	GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error)
	GetBlockedUserIDs(userA int, userIDs []int) (map[int]bool, error)
}

type MessageApp interface {
	GetChatMessagesAfter(ctx context.Context, user_id, chatID, afterID, count int) ([]*domain.MessageWithReply, error)
	GetChatMessagesBefore(ctx context.Context, user_id, chatID, beforeID, count int) ([]*domain.MessageWithReply, error)
	GetThreadMessagesBefore(ctx context.Context, user_id, chatID, messageID, beforeID, count int) (*domain.ThreadMessages, error)
	GetThreadMessagesAfter(ctx context.Context, user_id, chatID, messageID, afterID, count int) (*domain.ThreadMessages, error)
	GetChatLastReadMessage(ctx context.Context, user_id, chatID int) (*domain.Message, error)
	GetMessageDeletions(ctx context.Context, userID, chatID, afterID, count int) (*domain.MessageDeletions, error)
}

type PresenceApp interface {
	GetLastSeen(userID int) (*time.Time, error)
	GetLastSeenMany(userIDs []int) (map[int]*time.Time, error)
}

type UserApp interface {
	GetUserByPublicID(id string) (*domain.User, error)
}
