package auth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func (a *AuthApp) RecoveryKeyRotate(userID, currentSessionID int, req *domain.RecoveryKeyRotationRequest) ([]int, error) {
	if req == nil {
		return nil, domain.InvalidRequest("invalid request")
	}

	if req.Challenge == "" || req.OldAuthLookupID == "" || req.NewAuthLookupID == "" {
		return nil, domain.InvalidData("missing required rotation fields")
	}

	if len(req.OldAuthLookupID) < 16 || len(req.OldAuthLookupID) > 22 ||
		len(req.NewAuthLookupID) < 16 || len(req.NewAuthLookupID) > 22 {
		return nil, domain.InvalidData("invalid auth lookup ID")
	}

	if req.OldAuthLookupID == req.NewAuthLookupID {
		return nil, domain.InvalidData("new auth lookup ID must differ from old auth lookup ID")
	}

	key := req.EncryptedMasterKey
	if len(key.Version) == 0 || len(key.Ciphertext) == 0 || len(key.Nonce) == 0 || len(key.Salt) == 0 || len(key.Signature) == 0 {
		return nil, domain.InvalidData("missing required encrypted master key fields")
	}

	if err := crypto.ValidateVersionBytes(key.Version); err != nil {
		return nil, domain.InvalidData("unsupported protocol version")
	}

	if len(key.Ciphertext) > 10000 {
		return nil, domain.InvalidData("ciphertext too large")
	}

	if len(key.Nonce) != crypto.NonceSize {
		return nil, domain.InvalidData("invalid nonce")
	}

	if len(key.Salt) != crypto.SaltSize {
		return nil, domain.InvalidData("invalid salt")
	}

	if len(key.Signature) != crypto.SignatureSize {
		return nil, domain.InvalidData("invalid signature length")
	}

	if len(req.Proof) != crypto.SignatureSize {
		return nil, domain.InvalidData("invalid proof length")
	}

	user, err := a.users.GetByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user is not found")
		}
		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to get user")
	}
	if user == nil {
		return nil, domain.NotFound("user is not found")
	}
	if user.BannedAt != nil {
		return nil, domain.Forbidden("account is banned")
	}

	if user.AuthLookupID != req.OldAuthLookupID {
		return nil, domain.InvalidData("auth lookup ID mismatch")
	}

	ctx := context.Background()

	storedChallenge, err := a.rdb.GetDel(ctx, "auth:recovery_rotate:"+user.PublicID).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, domain.Expired("recovery key rotation expired or already used")
		}
		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to get rotation challenge")
	}

	if subtle.ConstantTimeCompare([]byte(storedChallenge), []byte(req.Challenge)) != 1 {
		return nil, domain.InvalidData("invalid rotation challenge")
	}

	publicKeys, err := crypto.DecodePublicKeys(user.MlKemPublicKey, user.EcdhPublicKey, user.EdPublicKey)
	if err != nil {
		return nil, domain.InvalidData("invalid user public key")
	}

	isValid, err := crypto.VerifyEncryptedMasterKeySignature(publicKeys, &key)
	if err != nil {
		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to verify signature")
	}
	if !isValid {
		return nil, domain.InvalidData("invalid signature")
	}

	isValid, err = crypto.VerifyRecoveryKeyRotationProof(
		publicKeys,
		&key,
		storedChallenge,
		req.OldAuthLookupID,
		req.NewAuthLookupID,
		req.Proof,
	)
	if err != nil {
		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to verify rotation proof")
	}
	if !isValid {
		return nil, domain.InvalidData("invalid rotation proof")
	}

	existingUser, err := a.users.GetByAuthLookupID(req.NewAuthLookupID)
	if err == nil && existingUser != nil {
		return nil, domain.AlreadyExists("user with this auth lookup id is already exists")
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to check auth lookup id")
	}

	encryptedKey := &domain.EncryptedKeys{
		UserID: user.ID,
		Type:   "master",
		EncryptedKey: domain.EncryptedKey{
			Version:    crypto.EncodeBase64(key.Version),
			Ciphertext: crypto.EncodeBase64(key.Ciphertext),
			Nonce:      crypto.EncodeBase64(key.Nonce),
			Salt:       crypto.EncodeBase64(key.Salt),
			Signature:  crypto.EncodeBase64(key.Signature),
		},
	}

	deletedSessionIDs, err := a.users.RotateRecoveryKey(
		ctx,
		user.ID,
		currentSessionID,
		req.OldAuthLookupID,
		req.NewAuthLookupID,
		encryptedKey,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.InvalidData("recovery key rotation is no longer valid")
		}

		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			if pqErr.Constraint == "users_auth_lookup_id_key" {
				return nil, domain.AlreadyExists("user with this auth lookup id is already exists")
			}
			logger.LogError(err.Error(), "auth-app")
			return nil, domain.Failed("failed to rotate recovery key")
		}

		logger.LogError(err.Error(), "auth-app")
		return nil, domain.Failed("failed to rotate recovery key")
	}

	if err := a.rdb.Del(ctx, "auth:challenge:"+user.PublicID, "auth:recovery_rotate:"+user.PublicID).Err(); err != nil {
		logger.LogError(err.Error(), "auth-app")
	}

	return deletedSessionIDs, nil
}
