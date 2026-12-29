package favorite

import (
	"context"
	"encoding/base64"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto/validations"
	"github.com/google/uuid"
)

func (a *FavoriteApp) Create(ctx context.Context, userID int, favorite *domain.Favorite) (*domain.Favorite, error) {
	if favorite == nil {
		return nil, domain.InvalidRequest("invalid request")
	}
	if _, err := uuid.Parse(favorite.ID); err != nil {
		return nil, domain.InvalidData("invalid favorite id")
	}
	if favorite.SourceMessageID <= 0 || favorite.SourceChatID <= 0 {
		return nil, domain.InvalidData("invalid source")
	}
	if favorite.Version != domain.FavoriteVersion {
		return nil, domain.InvalidData("unsupported favorite version")
	}
	if favorite.MessageCiphertext == "" || len(favorite.MessageCiphertext) > base64.StdEncoding.EncodedLen(domain.MaxFavoriteCiphertextSize) {
		return nil, domain.InvalidData("invalid message ciphertext length")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(favorite.MessageCiphertext)
	if err != nil {
		return nil, domain.InvalidData("invalid message ciphertext")
	}
	if len(ciphertext) < crypto.FavoriteTagSize || len(ciphertext) > domain.MaxFavoriteCiphertextSize {
		return nil, domain.InvalidData("invalid message ciphertext length")
	}
	if err := validations.ValidateCryptoLength(favorite.MessageNonce, crypto.NonceSize); err != nil {
		return nil, domain.InvalidData("invalid message nonce")
	}
	if err := validations.ValidateCryptoLength(favorite.MessageSalt, crypto.SaltSize); err != nil {
		return nil, domain.InvalidData("invalid message salt")
	}
	if err := validations.ValidateCryptoLength(favorite.MessageKeyCiphertext, crypto.FavoriteKeyCiphertextSize); err != nil {
		return nil, domain.InvalidData("invalid message key ciphertext")
	}
	if err := validations.ValidateCryptoLength(favorite.MessageKeyNonce, crypto.NonceSize); err != nil {
		return nil, domain.InvalidData("invalid message key nonce")
	}

	favorite.UserID = userID
	created, err := a.favorites.Create(ctx, favorite)
	if err != nil {
		return nil, domain.Failed("failed to create favorite")
	}
	if created != nil {
		return created, nil
	}

	existing, err := a.favorites.GetExisting(ctx, userID, favorite.ID, favorite.SourceMessageID)
	if err != nil {
		return nil, domain.Failed("failed to load favorite")
	}
	if existing == nil {
		return nil, domain.AlreadyExists("favorite already exists")
	}
	return existing, nil
}
