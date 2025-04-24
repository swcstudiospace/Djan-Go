package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type RateLimitConfig struct {
	Rate            rate.Limit
	Burst           int
	ExpirationTime  time.Duration
	LimitByIP       bool
	LimitByUser     bool
	LimitByEndpoint bool
	UserKeyFunc     func(*gin.Context) string
	KeyPrefix       string
	ErrorFunc       func(*gin.Context, error)
	SkipFunc        func(*gin.Context) bool
	Store           RateLimitStore
}

type RateLimitStore interface {
	GetLimiter(key string, config *RateLimitConfig) (*rate.Limiter, bool)
	CleanupExpired()
}

func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		Rate:            rate.Limit(1),
		Burst:           5,
		ExpirationTime:  time.Hour,
		LimitByIP:       true,
		LimitByUser:     false,
		LimitByEndpoint: true,
		KeyPrefix:       "ratelimit:",
		Store:           NewMemoryStore(),
	}
}

func RateLimitMiddleware(config *RateLimitConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultRateLimitConfig()
	}

	if config.UserKeyFunc == nil {
		config.UserKeyFunc = func(c *gin.Context) string {
			userInterface, exists := c.Get("user")
			if !exists {
				return ""
			}
			return fmt.Sprintf("%v", userInterface)
		}
	}

	if config.ErrorFunc == nil {
		config.ErrorFunc = func(c *gin.Context, err error) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": err.Error(),
			})
			c.Abort()
		}
	}

	if config.SkipFunc == nil {
		config.SkipFunc = func(c *gin.Context) bool {
			return false
		}
	}

	if config.Store == nil {
		config.Store = NewMemoryStore()
	}

	return func(c *gin.Context) {
		if config.SkipFunc(c) {
			c.Next()
			return
		}

		key := config.KeyPrefix
		if config.LimitByIP {
			key += "ip:" + c.ClientIP() + ":"
		}
		if config.LimitByUser {
			key += "user:" + config.UserKeyFunc(c) + ":"
		}
		if config.LimitByEndpoint {
			key += "endpoint:" + c.Request.Method + ":" + c.Request.URL.Path
		}

		limiter, _ := config.Store.GetLimiter(key, config)

		if !limiter.Allow() {
			config.ErrorFunc(c, fmt.Errorf("rate limit exceeded"))
			return
		}

		c.Next()
	}
}

type MemoryStore struct {
	limiters map[string]*rateLimiterEntry
	mu       sync.Mutex
}

type rateLimiterEntry struct {
	limiter       *rate.Limiter
	lastSeen      time.Time
	expirationTime time.Duration
}

func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{
		limiters: make(map[string]*rateLimiterEntry),
	}

	go func() {
		for {
			time.Sleep(time.Minute)
			store.CleanupExpired()
		}
	}()

	return store
}

func (s *MemoryStore) GetLimiter(key string, config *RateLimitConfig) (*rate.Limiter, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, exists := s.limiters[key]
	if !exists {
		limiter := rate.NewLimiter(config.Rate, config.Burst)
		s.limiters[key] = &rateLimiterEntry{
			limiter:       limiter,
			lastSeen:      time.Now(),
			expirationTime: config.ExpirationTime,
		}
		return limiter, false
	}

	entry.lastSeen = time.Now()
	return entry.limiter, true
}

func (s *MemoryStore) CleanupExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, entry := range s.limiters {
		if now.Sub(entry.lastSeen) > entry.expirationTime {
			delete(s.limiters, key)
		}
	}
}

type RedisStore struct {
}

func NewRedisStore() *RedisStore {
	return &RedisStore{}
}

func (s *RedisStore) GetLimiter(key string, config *RateLimitConfig) (*rate.Limiter, bool) {
	limiter := rate.NewLimiter(config.Rate, config.Burst)
	return limiter, false
}

func (s *RedisStore) CleanupExpired() {
}

func RateLimitByIP(rate rate.Limit, burst int) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.Rate = rate
	config.Burst = burst
	config.LimitByIP = true
	config.LimitByUser = false
	config.LimitByEndpoint = false
	return RateLimitMiddleware(config)
}

func RateLimitByUser(rate rate.Limit, burst int, userKeyFunc func(*gin.Context) string) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.Rate = rate
	config.Burst = burst
	config.LimitByIP = false
	config.LimitByUser = true
	config.LimitByEndpoint = false
	config.UserKeyFunc = userKeyFunc
	return RateLimitMiddleware(config)
}

func RateLimitByEndpoint(rate rate.Limit, burst int) gin.HandlerFunc {
	config := DefaultRateLimitConfig()
	config.Rate = rate
	config.Burst = burst
	config.LimitByIP = false
	config.LimitByUser = false
	config.LimitByEndpoint = true
	return RateLimitMiddleware(config)
}
