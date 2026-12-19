package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ChatApp interface {
	CreatePrivateChat(user_id, recipient int, handshake domain.Handshake) (*domain.Chat, error)
	CreateGroupChat(ctx context.Context, title string, members []domain.GroupMember, invitedByID int) (*domain.Chat, error)
	GetChatByID(ctx context.Context, user_id int, id int) (*domain.Chat, error)
	GetGroupMember(ctx context.Context, memberID, groupID int) (*domain.GroupMember, error)
	GetChatsByUserID(user_id int) ([]*domain.ChatWithLastMessage, error)
	GetChatWithUsers(user_id, recipient int) (*domain.Chat, error)
	GetGroupMembers(ctx context.Context, groupID int) ([]domain.GroupMember, error)
	GetMemberGroups(ctx context.Context, memberID int) ([]domain.GroupMember, error)
	InviteUsersToGroup(ctx context.Context, chatID, invitedByID int, members []domain.GroupMember) error
	GetOtherMember(chat *domain.Chat, memberID int) *domain.User
	MuteChat(ctx context.Context, user_id, chatID int) (*domain.ChatMuteState, error)
	UnmuteChat(ctx context.Context, user_id, chatID int) error
	GetChatMuteInfo(ctx context.Context, user_id, chatID int) (*domain.ChatMuteInfo, error)
	PinChat(ctx context.Context, user_id, chatID int) (*domain.ChatPinState, error)
	UnpinChat(ctx context.Context, user_id, chatID int) error
	GetChatPinInfo(ctx context.Context, user_id, chatID int) (*domain.ChatPinInfo, error)
	DeleteChat(ctx context.Context, user_id, chatID int, forEveryone bool) (*domain.ChatDeletion, *domain.Chat, []int, error)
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
	GetChatReadInfo(ctx context.Context, userID, chatID int) (*domain.ChatReadInfo, error)
	GetMessageDeletions(ctx context.Context, userID, chatID, afterID, count int) (*domain.MessageDeletions, error)
}

type PresenceApp interface {
	GetLastSeen(userID int) (*time.Time, error)
	GetLastSeenMany(userIDs []int) (map[int]*time.Time, error)
}

type UserApp interface {
	GetUserByID(id int) (*domain.User, error)
	GetUsersByIDs(ids []int) ([]domain.User, error)
	GetUserByPublicID(id string) (*domain.User, error)
	GetUsersByPublicIDs(ids []string) ([]domain.User, error)
}
