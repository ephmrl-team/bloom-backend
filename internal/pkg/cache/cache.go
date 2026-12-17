package cache

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	prefix     = "bloom:"
	opTimeout  = 300 * time.Millisecond
	DefaultTTL = 5 * time.Minute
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

func (c *Client) Key(family, scope, name, version string) string {
	if scope == "" {
		return prefix + family + ":" + name + ":v" + version
	}
	return prefix + family + ":" + scope + ":" + name + ":v" + version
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
	for i, value := range values {
		if version, ok := value.(string); ok && version != "" {
			versions[unique[i]] = version
			continue
		}
		version, err := c.Version(ctx, family, unique[i])
		if err != nil {
			return nil, err
		}
		versions[unique[i]] = version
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
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decode(data []byte, dst any) error {
	return gob.NewDecoder(bytes.NewReader(data)).Decode(dst)
}

func Decode[T any](data []byte) (T, error) {
	var value T
	err := decode(data, &value)
	return value, err
}

func (c *Client) GetValue(ctx context.Context, key string, dst any) (bool, error) {
	if !c.enabled() {
		return false, nil
	}

	cctx, cancel := context.WithTimeout(background(ctx), opTimeout)
	defer cancel()

	data, err := c.rdb.Get(cctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		metrics.ObserveCache("get", nil)
		return false, nil
	}
	if err != nil {
		metrics.ObserveCache("get", err)
		return false, err
	}
	if err := decode(data, dst); err != nil {
		metrics.ObserveCache("get", err)
		return false, err
	}
	metrics.ObserveCache("get", nil)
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

func Remember[T any](ctx context.Context, c *Client, family, scope, name string, ttl time.Duration, loader func() (*T, error)) (*T, error) {
	if !c.enabled() {
		return loader()
	}

	ctx = background(ctx)
	version, err := c.Version(ctx, family, scope)
	if err != nil {
		return loader()
	}

	key := c.Key(family, scope, name, version)
	var cached T
	if hit, err := c.GetValue(ctx, key, &cached); err == nil && hit {
		normalizeSlice(&cached)
		return &cached, nil
	}

	value, err := c.do(key, func() (any, error) {
		var again T
		if hit, err := c.GetValue(ctx, key, &again); err == nil && hit {
			data, err := encode(&again)
			if err != nil {
				return nil, err
			}
			return data, nil
		}

		loaded, err := loader()
		if err != nil || loaded == nil {
			return nil, err
		}

		data, err := encode(loaded)
		if err != nil {
			return loaded, nil
		}
		if err := c.setRaw(ctx, key, data, ttl); err != nil {
			logger.LogError(err.Error(), "cache_set")
		}
		return data, nil
	})
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}

	data, ok := value.([]byte)
	if !ok {
		return loader()
	}
	var result T
	if err := decode(data, &result); err != nil {
		return loader()
	}
	normalizeSlice(&result)
	return &result, nil
}
