package keys

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (k *KeysRepo) GetByUserID(user_id int, keys_type string) (*domain.EncryptedKeys, error) {
	var keys domain.EncryptedKeys

	query := `SELECT user_id, type, version, ciphertext, nonce, salt, signature FROM keys WHERE user_id = $1 AND type = $2`

	start := time.Now()

	err := k.db.Get(&keys, query, user_id, keys_type)

	duration := time.Since(start)

	metrics.ObserveDB("keys_get_by_user_id", duration, err)

	if err != nil {
		return nil, err
	}

	return &keys, nil
}
