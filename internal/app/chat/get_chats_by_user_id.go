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

	chatIDs := make([]int, len(chats))
	for i, chat := range chats {
		chatIDs[i] = chat.ID
	}

	mutedChatIDs, err := c.mutes.GetMutedChatIDs(user_id, chatIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
	} else {
		for _, chat := range chats {
			chat.IsMuted = mutedChatIDs[chat.ID]
		}
	}

	pinnedChatIDs, err := c.pins.GetPinnedChatIDs(user_id, chatIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
	} else {
		for _, chat := range chats {
			chat.IsPinned = pinnedChatIDs[chat.ID]
		}
	}

	sharedWallpapers, err := c.wallpapers.GetSharedWallpapers(chatIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
	} else {
		for _, chat := range chats {
			chat.SharedWallpaper = sharedWallpapers[chat.ID]
		}
	}

	localWallpapers, err := c.wallpapers.GetLocalWallpapers(user_id, chatIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
	} else {
		for _, chat := range chats {
			chat.LocalWallpaper = localWallpapers[chat.ID]
		}
	}

	type privateChat struct {
		chat   *domain.ChatWithLastMessage
		peerID int
	}

	privateChats := make([]privateChat, 0)
	peerSet := make(map[int]bool)

	for _, chat := range chats {
		if chat.Type != "private" {
			continue
		}

		peerID := 0
		for _, member := range chat.Members {
			if member.ID != user_id {
				peerID = member.ID
				break
			}
		}

		privateChats = append(privateChats, privateChat{chat: chat, peerID: peerID})
		if peerID != 0 {
			peerSet[peerID] = true
		}
	}

	if len(peerSet) > 0 {
		peerIDs := make([]int, 0, len(peerSet))
		for id := range peerSet {
			peerIDs = append(peerIDs, id)
		}

		blockInfos, err := c.blocks.GetBlockInfos(user_id, peerIDs)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
		} else {
			for _, item := range privateChats {
				if item.peerID == 0 {
					continue
				}
				if blockInfo, ok := blockInfos[item.peerID]; ok && blockInfo != nil {
					item.chat.IsBlockedByMe = blockInfo.BlockedByMe
					item.chat.IsBlockedByPeer = blockInfo.BlockedByPeer
				}
			}
		}
	}

	selfChatIDs := make([]int, 0, len(privateChats))
	selfUserIDs := make([]int, 0, len(privateChats))
	peerChatIDs := make([]int, 0, len(privateChats))
	peerUserIDs := make([]int, 0, len(privateChats))
	for _, item := range privateChats {
		selfChatIDs = append(selfChatIDs, item.chat.ID)
		selfUserIDs = append(selfUserIDs, user_id)
		if item.peerID != 0 {
			peerChatIDs = append(peerChatIDs, item.chat.ID)
			peerUserIDs = append(peerUserIDs, item.peerID)
		}
	}

	readInfos := map[[2]int]*domain.ChatReadInfo{}
	if len(selfChatIDs) > 0 {
		readInfos, err = c.messages.GetChatReadInfos(selfChatIDs, selfUserIDs)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			readInfos = map[[2]int]*domain.ChatReadInfo{}
		}
	}

	peerReadInfos := map[[2]int]*domain.ChatReadInfo{}
	if len(peerChatIDs) > 0 {
		peerReadInfos, err = c.messages.GetChatReadStates(peerChatIDs, peerUserIDs)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			peerReadInfos = map[[2]int]*domain.ChatReadInfo{}
		}
	}

	lastReadIDs := make([]int, 0)
	seenLastRead := make(map[int]bool)
	for _, item := range privateChats {
		if readInfo, ok := readInfos[[2]int{item.chat.ID, user_id}]; ok && readInfo != nil {
			item.chat.UnreadCount = readInfo.UnreadCount
			if readInfo.LastReadMessageID != nil && !seenLastRead[*readInfo.LastReadMessageID] {
				seenLastRead[*readInfo.LastReadMessageID] = true
				lastReadIDs = append(lastReadIDs, *readInfo.LastReadMessageID)
			}
		}

		if item.peerID != 0 {
			if peerReadInfo, ok := peerReadInfos[[2]int{item.chat.ID, item.peerID}]; ok && peerReadInfo != nil {
				item.chat.PeerLastReadMessageID = peerReadInfo.LastReadMessageID
				item.chat.PeerLastReadAt = peerReadInfo.LastReadAt
			}
		}
	}

	if len(lastReadIDs) > 0 {
		lastReadMessages, err := c.messages.GetByIDs(lastReadIDs, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
		} else {
			for _, item := range privateChats {
				readInfo, ok := readInfos[[2]int{item.chat.ID, user_id}]
				if !ok || readInfo == nil || readInfo.LastReadMessageID == nil {
					continue
				}
				if message, ok := lastReadMessages[*readInfo.LastReadMessageID]; ok {
					item.chat.LastReadMessage = message
				}
			}
		}
	}

	return chats, nil
}
