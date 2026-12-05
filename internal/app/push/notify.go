package push

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (p *PushApp) NotifyNewMessage(ctx context.Context, recipientIDs []int, chatID int, senderName string, onlineSessions map[int]bool) error {
	if p.sender == nil || len(recipientIDs) == 0 {
		return nil
	}

	devices, err := p.devices.GetByUserIDs(recipientIDs)
	if err != nil {
		logger.LogError(err.Error(), "push-app")
		return domain.Failed("failed to get push devices")
	}

	if len(devices) == 0 {
		return nil
	}

	payload, err := buildMessagePayload(chatID, senderName)
	if err != nil {
		logger.LogError(err.Error(), "push-app")
		return domain.Failed("failed to build push payload")
	}

	collapseID := fmt.Sprintf("chat-%d", chatID)

	for _, device := range devices {
		if device.SessionID != nil && onlineSessions[*device.SessionID] {
			continue
		}

		if err := p.sender.Send(ctx, device, payload, collapseID); err != nil {
			logger.LogError(err.Error(), "push-app")
			if p.sender.IsUnregistered(err) {
				if deleteErr := p.devices.DeleteByToken(device.Token); deleteErr != nil {
					logger.LogError(deleteErr.Error(), "push-app")
				}
			}
		}
	}

	return nil
}
