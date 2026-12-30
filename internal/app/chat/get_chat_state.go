package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatState(ctx context.Context, user_id, chatID int) (*domain.ChatState, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	muteInfo, err := c.mutes.GetChatMuteInfo(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chat mute info")
	}

	pinInfo, err := c.pins.GetChatPinInfo(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chat pin info")
	}

	other := c.GetOtherMember(chat, user_id)
	readChatIDs := []int{chat.ID}
	readUserIDs := []int{user_id}
	if other != nil {
		readChatIDs = append(readChatIDs, chat.ID)
		readUserIDs = append(readUserIDs, other.ID)
	}

	readInfos, err := c.messages.GetChatReadStates(readChatIDs, readUserIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chat read info")
	}

	sharedWallpaper, err := c.wallpapers.GetSharedWallpaper(chat.ID)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get shared wallpaper")
	}
	localWallpaper, err := c.wallpapers.GetLocalWallpaper(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get local wallpaper")
	}

	state := &domain.ChatState{
		Chat:            chat,
		Mute:            muteInfo,
		Pin:             pinInfo,
		ReadInfo:        readInfos[[2]int{chat.ID, user_id}],
		SharedWallpaper: sharedWallpaper,
		LocalWallpaper:  localWallpaper,
	}

	if other != nil {
		state.PeerReadInfo = readInfos[[2]int{chat.ID, other.ID}]
		if blockInfo, err := c.blocks.GetBlockInfo(user_id, other.ID); err == nil {
			state.BlockInfo = blockInfo
		}
	}

	return state, nil
}
