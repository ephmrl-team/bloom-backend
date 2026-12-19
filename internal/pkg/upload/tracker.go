package upload

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrTooManyPending  = errors.New("too many pending uploads")
	ErrTooManyRequests = errors.New("too many upload requests")
	ErrDailyLimit      = errors.New("daily upload limit reached")
)

type Limits struct {
	MaxPending   int
	MaxPerWindow int
	Window       time.Duration
	MaxPerDay    int
	DayWindow    time.Duration
	TTL          time.Duration
}

type Pending struct {
	UserID      int
	ContentType string
	ExpiresAt   time.Time
}

type Tracker struct {
	mu       sync.Mutex
	pending  map[string]Pending
	requests map[int][]time.Time
	limits   Limits
}

func NewTracker(limits Limits) *Tracker {
	return &Tracker{
		pending:  make(map[string]Pending),
		requests: make(map[int][]time.Time),
		limits:   limits,
	}
}

func (t *Tracker) CanPresign(userID int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	t.cleanup(now)

	pending := 0
	for _, item := range t.pending {
		if item.UserID == userID {
			pending++
		}
	}
	if pending >= t.limits.MaxPending {
		return ErrTooManyPending
	}

	requests := t.requests[userID]
	windowCount := 0
	dayCount := 0
	windowStart := now.Add(-t.limits.Window)
	dayStart := now.Add(-t.limits.DayWindow)

	for _, request := range requests {
		if request.After(dayStart) {
			dayCount++
		}
		if request.After(windowStart) {
			windowCount++
		}
	}

	if windowCount >= t.limits.MaxPerWindow {
		return ErrTooManyRequests
	}
	if dayCount >= t.limits.MaxPerDay {
		return ErrDailyLimit
	}

	t.requests[userID] = append(requests, now)

	return nil
}

func (t *Tracker) Add(key string, userID int, contentType string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.pending[key] = Pending{
		UserID:      userID,
		ContentType: contentType,
		ExpiresAt:   time.Now().Add(t.limits.TTL),
	}
}

func (t *Tracker) Get(userID int, key string) (Pending, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	item, ok := t.pending[key]
	if !ok {
		return Pending{}, false
	}

	if time.Now().After(item.ExpiresAt) {
		delete(t.pending, key)

		return Pending{}, false
	}

	if item.UserID != userID {
		return Pending{}, false
	}

	return item, true
}

func (t *Tracker) Remove(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.pending, key)
}

func (t *Tracker) cleanup(now time.Time) {
	for key, item := range t.pending {
		if now.After(item.ExpiresAt) {
			delete(t.pending, key)
		}
	}

	windowStart := now.Add(-t.limits.DayWindow)

	for userID, requests := range t.requests {
		valid := make([]time.Time, 0, len(requests))
		for _, request := range requests {
			if request.After(windowStart) {
				valid = append(valid, request)
			}
		}

		if len(valid) == 0 {
			delete(t.requests, userID)
		} else {
			t.requests[userID] = valid
		}
	}
}
