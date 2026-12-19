package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ChatApp interface {
	GetOtherMember(chat *domain.Chat, memberID int) *domain.User
	GetGroupMembers(ctx context.Context, groupID int) ([]domain.GroupMember, error)
	GetMutedUserIDs(chatID int, userIDs []int) ([]int, error)
}

type MessageApp interface {
	Send(ctx context.Context, user_id int, message *domain.SocketMessage) (*domain.MessageWithReply, *domain.Chat, bool, error)
	GetMessageByID(ctx context.Context, user_id, id int) (*domain.MessageWithReply, error)
	UpdateMessagesSeenStatus(ctx context.Context, userID, chatID int, messageIDs []int) ([]int, *domain.ChatReadState, *domain.Chat, error)
	DeleteMessage(ctx context.Context, userID, messageID int, forEveryone bool) (*domain.MessageDeletion, bool, *domain.Chat, error)
}

type PushApp interface {
	NotifyNewMessage(ctx context.Context, recipientIDs []int, chatID int, senderName string) error
}
