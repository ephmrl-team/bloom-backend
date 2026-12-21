package middleware

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

type rateLimitWindow struct {
	mutex    sync.Mutex
	requests []time.Time
}

type AdaptiveRateLimiter struct {
	windows  sync.Map
	limitsMu sync.RWMutex
	limits   map[string]int
	window   time.Duration
}

func NewAdaptiveRateLimiter(window time.Duration) *AdaptiveRateLimiter {
	return &AdaptiveRateLimiter{
		limits: map[string]int{
			"auth":      5,
			"report":    5,
			"api":       60,
			"websocket": 100,
		},
		window: window,
	}
}

func (arl *AdaptiveRateLimiter) RateLimit() fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientIP := c.IP()
		path := c.Path()

		requestType := arl.getRequestType(path)
		limit := arl.getLimit(requestType)

		key := clientIP + ":" + requestType

		value, _ := arl.windows.LoadOrStore(key, &rateLimitWindow{})
		entry := value.(*rateLimitWindow)

		entry.mutex.Lock()
		defer entry.mutex.Unlock()

		now := time.Now()
		windowStart := now.Add(-arl.window)

		validRequests := entry.requests[:0]
		for _, reqTime := range entry.requests {
			if reqTime.After(windowStart) {
				validRequests = append(validRequests, reqTime)
			}
		}

		if len(validRequests) >= limit {
			entry.requests = validRequests
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "rate_limit_exceeded",
				"message":     "Too many requests, please try again later",
				"retry_after": arl.window.Seconds(),
			})
		}

		validRequests = append(validRequests, now)
		entry.requests = validRequests

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", limit-len(validRequests)))
		c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", now.Add(arl.window).Unix()))

		return c.Next()
	}
}

func (arl *AdaptiveRateLimiter) getRequestType(path string) string {
	if strings.HasPrefix(path, "/auth/") {
		return "auth"
	}
	if strings.HasPrefix(path, "/ws") {
		return "websocket"
	}
	if strings.HasPrefix(path, "/report") {
		return "report"
	}
	return "api"
}

func (arl *AdaptiveRateLimiter) getLimit(requestType string) int {
	arl.limitsMu.RLock()
	defer arl.limitsMu.RUnlock()
	return arl.limits[requestType]
}

func (arl *AdaptiveRateLimiter) SetLimit(requestType string, limit int) {
	arl.limitsMu.Lock()
	defer arl.limitsMu.Unlock()
	arl.limits[requestType] = limit
}

func (arl *AdaptiveRateLimiter) Cleanup() {
	now := time.Now()
	windowStart := now.Add(-arl.window)

	arl.windows.Range(func(key, value any) bool {
		entry := value.(*rateLimitWindow)

		entry.mutex.Lock()
		validRequests := entry.requests[:0]
		for _, reqTime := range entry.requests {
			if reqTime.After(windowStart) {
				validRequests = append(validRequests, reqTime)
			}
		}
		entry.requests = validRequests
		empty := len(validRequests) == 0
		entry.mutex.Unlock()

		if empty {
			arl.windows.CompareAndDelete(key, entry)
		}

		return true
	})
}
