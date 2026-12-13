package chat

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatsByUserID(user_id int) ([]*domain.ChatWithLastMessage, error) {
	chats, err := c.chats.GetByUserID(user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chats")
	}

	if len(chats) == 0 {
		return nil, domain.NotFound("chats not found")
	}

	for chat := range chats {
		muteInfo, err := c.mutes.GetChatMuteInfo(chats[chat].ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
		} else if muteInfo != nil {
			chats[chat].IsMuted = muteInfo.IsMuted
		}

		pinInfo, err := c.pins.GetChatPinInfo(chats[chat].ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
		} else if pinInfo != nil {
			chats[chat].IsPinned = pinInfo.IsPinned
		}

		if chats[chat].Type != "private" {
			continue
		}

		readInfo, err := c.messages.GetChatReadInfo(chats[chat].ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			continue
		}

		chats[chat].UnreadCount = readInfo.UnreadCount

		for member := range chats[chat].Members {
			if chats[chat].Members[member].ID == user_id {
				continue
			}

			peerID := chats[chat].Members[member].ID
			blockInfo, err := c.blocks.GetBlockInfo(user_id, peerID)
			if err != nil {
				logger.LogError(err.Error(), "chat-app")
			} else if blockInfo != nil {
				chats[chat].IsBlockedByMe = blockInfo.BlockedByMe
				chats[chat].IsBlockedByPeer = blockInfo.BlockedByPeer
			}

			peerReadInfo, err := c.messages.GetChatReadInfo(chats[chat].ID, peerID)
			if err != nil {
				logger.LogError(err.Error(), "chat-app")
				break
			}

			chats[chat].PeerLastReadMessageID = peerReadInfo.LastReadMessageID
			chats[chat].PeerLastReadAt = peerReadInfo.LastReadAt
			break
		}

		if readInfo.LastReadMessageID != nil {
			lastReadMessage, err := c.messages.GetByID(*readInfo.LastReadMessageID)
			if err != nil {
				logger.LogError(err.Error(), "chat-app")
				continue
			}
			chats[chat].LastReadMessage = lastReadMessage
		}
	}

	return chats, nil
}
