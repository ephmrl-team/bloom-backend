package activity

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

const (
	keyPrefix = "bloom:activity:"
	dayLayout = "2006-01-02"

	mauWindowDays = 30
	keyTTL        = 35 * 24 * time.Hour

	eventBufferSize = 4096
	flushBatchSize  = 256
	flushInterval   = 200 * time.Millisecond
	collectInterval = 15 * time.Second
	redisOpTimeout  = time.Second
)

type metricKind string

const (
	kindActiveUsers    metricKind = "active_users"
	kindMessageSenders metricKind = "message_senders"
	kindActiveChats    metricKind = "active_chats"
)

var trackedKinds = []metricKind{
	kindActiveUsers,
	kindMessageSenders,
	kindActiveChats,
}

type event struct {
	kind metricKind
	id   string
}

type Tracker struct {
	rdb *redis.Client
	now func() time.Time

	events chan event
	stop   chan struct{}
	once   sync.Once
}

func NewTracker(rdb *redis.Client) *Tracker {
	t := &Tracker{
		rdb:    rdb,
		now:    time.Now,
		events: make(chan event, eventBufferSize),
		stop:   make(chan struct{}),
	}
	if rdb != nil {
		go t.runWriter()
		go t.runCollector()
	}
	return t
}

func (t *Tracker) Close() {
	if t == nil {
		return
	}
	t.once.Do(func() {
		close(t.stop)
	})
}

func (t *Tracker) TrackUserActivity(userID int) {
	t.enqueue(kindActiveUsers, strconv.Itoa(userID))
}

func (t *Tracker) TrackMessage(chatID, userID int) {
	metrics.MessagesSentTotal.Inc()
	t.enqueue(kindActiveUsers, strconv.Itoa(userID))
	t.enqueue(kindMessageSenders, strconv.Itoa(userID))
	t.enqueue(kindActiveChats, strconv.Itoa(chatID))
}

func (t *Tracker) enqueue(kind metricKind, id string) {
	if t == nil || t.rdb == nil || id == "" || id == "0" {
		return
	}

	select {
	case t.events <- event{kind: kind, id: id}:
	case <-t.stop:
	default:
	}
}

func (t *Tracker) runWriter() {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]event, 0, flushBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		t.flush(batch)
		batch = batch[:0]
	}

	for {
		select {
		case ev := <-t.events:
			batch = append(batch, ev)
			if len(batch) >= flushBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-t.stop:
			for {
				select {
				case ev := <-t.events:
					batch = append(batch, ev)
					if len(batch) >= flushBatchSize {
						flush()
					}
				default:
					flush()
					return
				}
			}
		}
	}
}

func (t *Tracker) flush(events []event) {
	day := t.now().UTC().Format(dayLayout)
	grouped := make(map[string][]interface{})
	for _, ev := range events {
		key := dayKey(ev.kind, day)
		grouped[key] = append(grouped[key], ev.id)
	}

	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	pipe := t.rdb.Pipeline()
	for key, ids := range grouped {
		pipe.PFAdd(ctx, key, ids...)
		pipe.Expire(ctx, key, keyTTL)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		logger.LogError(err.Error(), "activity")
	}
}

func (t *Tracker) runCollector() {
	t.collect()

	ticker := time.NewTicker(collectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			t.collect()
		case <-t.stop:
			return
		}
	}
}

func (t *Tracker) collect() {
	now := t.now().UTC()
	today := now.Format(dayLayout)

	ctx, cancel := context.WithTimeout(context.Background(), redisOpTimeout)
	defer cancel()

	pipe := t.rdb.Pipeline()

	dailyCmds := make(map[metricKind]*redis.IntCmd, len(trackedKinds))
	monthlyCmds := make(map[metricKind]*redis.IntCmd, len(trackedKinds))

	for _, kind := range trackedKinds {
		monthKeys := make([]string, 0, mauWindowDays)
		for i := 0; i < mauWindowDays; i++ {
			monthKeys = append(monthKeys, dayKey(kind, now.AddDate(0, 0, -i).Format(dayLayout)))
		}

		dailyCmds[kind] = pipe.PFCount(ctx, dayKey(kind, today))
		monthlyCmds[kind] = pipe.PFCount(ctx, monthKeys...)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		logger.LogError(err.Error(), "activity")
		return
	}

	applyGauge(metrics.ActiveUsersDaily, dailyCmds[kindActiveUsers])
	applyGauge(metrics.ActiveUsersMonthly, monthlyCmds[kindActiveUsers])

	applyGauge(metrics.MessageSendersDaily, dailyCmds[kindMessageSenders])
	applyGauge(metrics.MessageSendersMonthly, monthlyCmds[kindMessageSenders])

	applyGauge(metrics.ActiveChatsDaily, dailyCmds[kindActiveChats])
	applyGauge(metrics.ActiveChatsMonthly, monthlyCmds[kindActiveChats])
}

func applyGauge(gauge prometheus.Gauge, cmd *redis.IntCmd) {
	if gauge == nil || cmd == nil {
		return
	}
	value, err := cmd.Result()
	if err != nil {
		return
	}
	gauge.Set(float64(value))
}

func dayKey(kind metricKind, day string) string {
	return keyPrefix + string(kind) + ":" + day
}
