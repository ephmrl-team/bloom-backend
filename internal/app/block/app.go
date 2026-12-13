package block

import "github.com/ephmrl-team/bloom-backend/internal/domain"

type BlockApp struct {
	users  UserRepo
	blocks BlockRepo
}

func NewBlockApp(users UserRepo, blocks BlockRepo) *BlockApp {
	return &BlockApp{users: users, blocks: blocks}
}

type UserRepo interface {
	GetByPublicID(id string) (*domain.User, error)
}

type BlockRepo interface {
	Upsert(blockerID, blockedID int) error
	Delete(blockerID, blockedID int) error
	IsBlockedBetween(userA, userB int) (bool, error)
	GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error)
	GetBlockedUsers(blockerID int) ([]domain.User, error)
}
