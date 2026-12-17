package keys

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (k *KeysRepo) GetByUserID(user_id int, keys_type string) (*domain.EncryptedKeys, error) {
	name := "user:" + strconv.Itoa(user_id) + ":type:" + keys_type
	return cache.Remember(nil, k.cache, "keys", "", name, cache.DefaultTTL, func() (*domain.EncryptedKeys, error) {
		var keys domain.EncryptedKeys

		query := `SELECT user_id, type, version, ciphertext, nonce, salt, signature FROM keys WHERE user_id = $1 AND type = $2`

		start := time.Now()
		err := k.db.Get(&keys, query, user_id, keys_type)
		metrics.ObserveDB("keys_get_by_user_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &keys, nil
	})
}
