package cache

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/vmihailenco/msgpack/v5"
)

const (
	prefix     = "bloom:"
	opTimeout  = 300 * time.Millisecond
	DefaultTTL = 5 * time.Minute
)

var (
	rememberScript = redis.NewScript(`
local v = redis.call('GET', KEYS[1])
if not v then
  v = ARGV[1]
  redis.call('SET', KEYS[1], v)
end
local value = redis.call('GET', ARGV[2] .. v)
if not value then
  return {v, false}
end
return {v, value}
`)
	versionsScript = redis.NewScript(`
local result = {}
for i, key in ipairs(KEYS) do
  local v = redis.call('GET', key)
  if not v then
    v = ARGV[i]
    redis.call('SET', key, v)
  end
  result[i] = v
end
return result
`)
)

type Client struct {
	rdb       *redis.Client
	mu        sync.Mutex
	inflight  map[string]*call
	pendingMu sync.Mutex
	pending   map[string]struct{}
	wake      chan struct{}
}

type call struct {
	done chan struct{}
	val  any
	err  error
}

func New(rdb *redis.Client) *Client {
	c := &Client{
		rdb:      rdb,
		inflight: make(map[string]*call),
		pending:  make(map[string]struct{}),
		wake:     make(chan struct{}, 1),
	}
	if rdb != nil {
		go c.retryPendingBumps()
	}
	return c
}

func (c *Client) scheduleBumps(keys []string) {
	if len(keys) == 0 {
		return
	}
	c.pendingMu.Lock()
	for _, key := range keys {
		c.pending[key] = struct{}{}
	}
	c.pendingMu.Unlock()

	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *Client) takePending() []string {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	if len(c.pending) == 0 {
		return nil
	}
	keys := make([]string, 0, len(c.pending))
	for key := range c.pending {
		keys = append(keys, key)
	}
	c.pending = make(map[string]struct{})
	return keys
}

func (c *Client) retryPendingBumps() {
	for range c.wake {
		for {
			keys := c.takePending()
			if len(keys) == 0 {
				break
			}

			cctx, cancel := context.WithTimeout(context.Background(), opTimeout)
			pipe := c.rdb.Pipeline()
			for _, key := range keys {
				pipe.Set(cctx, key, uuid.NewString(), 0)
			}
			_, err := pipe.Exec(cctx)
			cancel()
			if err != nil {
				metrics.ObserveCache("bump_retry", err)
				c.scheduleBumps(keys)
				time.Sleep(time.Second)
				continue
			}
			metrics.ObserveCache("bump_retry", nil)
		}
	}
}

func (c *Client) enabled() bool {
	return c != nil && c.rdb != nil
}

func background(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func detached(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return context.WithoutCancel(ctx)
}

func (c *Client) versionKey(family, scope string) string {
	if scope == "" {
		return prefix + "ver:" + family
	}
	return prefix + "ver:" + family + ":" + scope
}

func (c *Client) keyBase(family, scope, name string) string {
	if scope == "" {
		return prefix + family + ":" + name + ":v"
	}
	return prefix + family + ":" + scope + ":" + name + ":v"
}

func (c *Client) Key(family, scope, name, version string) string {
	return c.keyBase(family, scope, name) + version
}

func (c *Client) Version(ctx context.Context, family, scope string) (string, error) {
	if !c.enabled() {
		return "", errors.New("cache disabled")
	}

	ctx = background(ctx)
	key := c.versionKey(family, scope)

	cctx, cancel := context.WithTimeout(ctx, opTimeout)
	version, err := c.rdb.Get(cctx, key).Result()
	cancel()
	if err == nil {
		return version, nil
	}
	if !errors.Is(err, redis.Nil) {
		return "", err
	}

	fresh := uuid.NewString()
	cctx, cancel = context.WithTimeout(ctx, opTimeout)
	created, err := c.rdb.SetNX(cctx, key, fresh, 0).Result()
	cancel()
	if err != nil {
		return "", err
	}
	if created {
		return fresh, nil
	}

	cctx, cancel = context.WithTimeout(ctx, opTimeout)
	defer cancel()
	version, err = c.rdb.Get(cctx, key).Result()
	if err != nil {
		return "", err
	}
	return version, nil
}

func redisString(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case []byte:
		return string(v), true
	default:
		return "", false
	}
}

func (c *Client) Versions(ctx context.Context, family string, scopes []string) (map[string]string, error) {
	if !c.enabled() {
		return nil, errors.New("cache disabled")
	}
	if len(scopes) == 0 {
		return map[string]string{}, nil
	}

	unique := make([]string, 0, len(scopes))
	seen := make(map[string]bool, len(scopes))
	for _, scope := range scopes {
		if !seen[scope] {
			seen[scope] = true
			unique = append(unique, scope)
		}
	}

	keys := make([]string, len(unique))
	for i, scope := range unique {
		keys[i] = c.versionKey(family, scope)
	}

	ctx = background(ctx)
	cctx, cancel := context.WithTimeout(ctx, opTimeout)
	values, err := c.rdb.MGet(cctx, keys...).Result()
	cancel()
	if err != nil {
		metrics.ObserveCache("mget_versions", err)
		return nil, err
	}
	metrics.ObserveCache("mget_versions", nil)

	versions := make(map[string]string, len(unique))
	missingScopes := make([]string, 0)
	missingKeys := make([]string, 0)
	missingVersions := make([]interface{}, 0)
	for i, value := range values {
		if version, ok := redisString(value); ok && version != "" {
			versions[unique[i]] = version
			continue
		}
		missingScopes = append(missingScopes, unique[i])
		missingKeys = append(missingKeys, keys[i])
		missingVersions = append(missingVersions, uuid.NewString())
	}

	if len(missingKeys) > 0 {
		cctx, cancel := context.WithTimeout(ctx, opTimeout)
		created, err := versionsScript.Run(cctx, c.rdb, missingKeys, missingVersions...).Result()
		cancel()
		if err != nil {
			metrics.ObserveCache("create_versions", err)
			return nil, err
		}
		metrics.ObserveCache("create_versions", nil)

		createdValues, ok := created.([]interface{})
		if !ok || len(createdValues) != len(missingScopes) {
			return nil, errors.New("unexpected redis script response")
		}
		for i, value := range createdValues {
			version, ok := redisString(value)
			if !ok || version == "" {
				return nil, errors.New("empty cache version")
			}
			versions[missingScopes[i]] = version
		}
	}

	return versions, nil
}

func (c *Client) Bump(ctx context.Context, family, scope string) {
	if !c.enabled() {
		return
	}

	key := c.versionKey(family, scope)
	cctx, cancel := context.WithTimeout(detached(ctx), opTimeout)
	defer cancel()

	if err := c.rdb.Set(cctx, key, uuid.NewString(), 0).Err(); err != nil {
		metrics.ObserveCache("bump", err)
		logger.LogError(err.Error(), "cache_bump")
		c.scheduleBumps([]string{key})
		return
	}
	metrics.ObserveCache("bump", nil)
}

func (c *Client) BumpMany(ctx context.Context, family string, scopes []string) {
	if !c.enabled() || len(scopes) == 0 {
		return
	}

	unique := make([]string, 0, len(scopes))
	seen := make(map[string]bool, len(scopes))
	for _, scope := range scopes {
		if !seen[scope] {
			seen[scope] = true
			unique = append(unique, scope)
		}
	}

	cctx, cancel := context.WithTimeout(detached(ctx), opTimeout)
	defer cancel()

	keys := make([]string, len(unique))
	pipe := c.rdb.Pipeline()
	for i, scope := range unique {
		keys[i] = c.versionKey(family, scope)
		pipe.Set(cctx, keys[i], uuid.NewString(), 0)
	}
	if _, err := pipe.Exec(cctx); err != nil {
		metrics.ObserveCache("bump_many", err)
		logger.LogError(err.Error(), "cache_bump_many")
		c.scheduleBumps(keys)
		return
	}
	metrics.ObserveCache("bump_many", nil)
}

func encode(value any) ([]byte, error) {
	return msgpack.Marshal(value)
}

func decode(data []byte, dst any) error {
	return msgpack.Unmarshal(data, dst)
}

func Decode[T any](data []byte) (T, error) {
	var value T
	err := decode(data, &value)
	return value, err
}

func (c *Client) getRaw(ctx context.Context, key string) ([]byte, bool, error) {
	if !c.enabled() {
		return nil, false, nil
	}

	cctx, cancel := context.WithTimeout(background(ctx), opTimeout)
	defer cancel()

	data, err := c.rdb.Get(cctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		metrics.ObserveCache("get", nil)
		return nil, false, nil
	}
	if err != nil {
		metrics.ObserveCache("get", err)
		return nil, false, err
	}
	metrics.ObserveCache("get", nil)
	return data, true, nil
}

func (c *Client) GetValue(ctx context.Context, key string, dst any) (bool, error) {
	data, hit, err := c.getRaw(ctx, key)
	if err != nil || !hit {
		return false, err
	}
	if err := decode(data, dst); err != nil {
		metrics.ObserveCache("get", err)
		return false, err
	}
	return true, nil
}

func (c *Client) setRaw(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	if !c.enabled() {
		return nil
	}

	cctx, cancel := context.WithTimeout(background(ctx), opTimeout)
	defer cancel()

	err := c.rdb.Set(cctx, key, data, ttl).Err()
	metrics.ObserveCache("set", err)
	return err
}

func (c *Client) SetValue(ctx context.Context, key string, value any, ttl time.Duration) error {
	if !c.enabled() {
		return nil
	}

	data, err := encode(value)
	if err != nil {
		return err
	}
	return c.setRaw(ctx, key, data, ttl)
}

func (c *Client) GetMany(ctx context.Context, keys []string) ([][]byte, []bool, error) {
	if len(keys) == 0 {
		return nil, nil, nil
	}
	if !c.enabled() {
		return nil, nil, errors.New("cache disabled")
	}

	cctx, cancel := context.WithTimeout(background(ctx), opTimeout)
	defer cancel()

	values, err := c.rdb.MGet(cctx, keys...).Result()
	if err != nil {
		metrics.ObserveCache("mget", err)
		return nil, nil, err
	}
	metrics.ObserveCache("mget", nil)

	raw := make([][]byte, len(keys))
	hits := make([]bool, len(keys))
	for i, value := range values {
		switch v := value.(type) {
		case string:
			raw[i] = []byte(v)
			hits[i] = true
		case []byte:
			raw[i] = v
			hits[i] = true
		}
	}

	return raw, hits, nil
}

func (c *Client) SetMany(ctx context.Context, items map[string]any, ttl time.Duration) error {
	if !c.enabled() || len(items) == 0 {
		return nil
	}

	cctx, cancel := context.WithTimeout(background(ctx), opTimeout)
	defer cancel()

	pipe := c.rdb.Pipeline()
	for key, value := range items {
		data, err := encode(value)
		if err != nil {
			continue
		}
		pipe.Set(cctx, key, data, ttl)
	}
	_, err := pipe.Exec(cctx)
	metrics.ObserveCache("set_many", err)
	return err
}

func (c *Client) do(key string, fn func() (any, error)) (val any, err error) {
	c.mu.Lock()
	if existing, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-existing.done
		return existing.val, existing.err
	}
	current := &call{done: make(chan struct{})}
	c.inflight[key] = current
	c.mu.Unlock()

	defer func() {
		if recovered := recover(); recovered != nil {
			current.err = fmt.Errorf("cache loader panic: %v", recovered)
		}
		close(current.done)
		c.mu.Lock()
		delete(c.inflight, key)
		c.mu.Unlock()
		val, err = current.val, current.err
	}()

	current.val, current.err = fn()
	return current.val, current.err
}

func normalizeSlice[T any](value *T) {
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	elem := rv.Elem()
	if elem.Kind() == reflect.Slice && elem.IsNil() {
		elem.Set(reflect.MakeSlice(elem.Type(), 0, 0))
	}
}

func (c *Client) rememberGet(ctx context.Context, family, scope, name string) (string, []byte, bool, error) {
	cctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	result, err := rememberScript.Run(
		cctx,
		c.rdb,
		[]string{c.versionKey(family, scope)},
		uuid.NewString(),
		c.keyBase(family, scope, name),
	).Result()
	if err != nil {
		return "", nil, false, err
	}

	values, ok := result.([]interface{})
	if !ok || len(values) < 2 {
		return "", nil, false, errors.New("unexpected redis script response")
	}
	version, ok := redisString(values[0])
	if !ok || version == "" {
		return "", nil, false, errors.New("empty cache version")
	}
	if values[1] == nil {
		return version, nil, false, nil
	}
	raw, ok := values[1].(string)
	if ok {
		return version, []byte(raw), true, nil
	}
	rawBytes, ok := values[1].([]byte)
	if !ok {
		return version, nil, false, nil
	}
	return version, rawBytes, true, nil
}

func Remember[T any](ctx context.Context, c *Client, family, scope, name string, ttl time.Duration, loader func() (*T, error)) (*T, error) {
	if !c.enabled() {
		return loader()
	}

	ctx = background(ctx)
	version, raw, hit, err := c.rememberGet(ctx, family, scope, name)
	if err != nil {
		metrics.ObserveCache("remember", err)
		return loader()
	}
	metrics.ObserveCache("remember", nil)

	key := c.Key(family, scope, name, version)
	if hit {
		var cached T
		if err := decode(raw, &cached); err == nil {
			normalizeSlice(&cached)
			return &cached, nil
		}
	}

	value, err := c.do(key, func() (any, error) {
		if data, hit, err := c.getRaw(ctx, key); err == nil && hit {
			var again T
			if err := decode(data, &again); err == nil {
				normalizeSlice(&again)
				return &again, nil
			}
		}

		loaded, err := loader()
		if err != nil || loaded == nil {
			return nil, err
		}
		normalizeSlice(loaded)

		data, err := encode(loaded)
		if err != nil {
			return loaded, nil
		}
		if err := c.setRaw(ctx, key, data, ttl); err != nil {
			logger.LogError(err.Error(), "cache_set")
		}
		return loaded, nil
	})
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}

	result, ok := value.(*T)
	if !ok || result == nil {
		return nil, nil
	}
	normalizeSlice(result)
	return result, nil
}
