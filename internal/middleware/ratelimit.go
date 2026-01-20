package middleware

import (
	"encoding/json"
	"fuel-consumption-calculator/internal/model"
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	tokens     int
	lastRefill time.Time
}

type RateLimitMiddleware struct {
	clients    map[string]*rateLimiter
	mutex      sync.Mutex
	maxTokens  int
	refillRate time.Duration
}

func NewRateLimitMiddleware(maxTokens int, refillRate time.Duration) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		clients:    make(map[string]*rateLimiter),
		maxTokens:  maxTokens,
		refillRate: refillRate,
	}
}

func (rlm *RateLimitMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = forwarded
		}

		if !rlm.allowRequest(ip) {
			respondWithRateLimit(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (rlm *RateLimitMiddleware) allowRequest(ip string) bool {
	rlm.mutex.Lock()
	defer rlm.mutex.Unlock()

	rlm.cleanupExpiredEntries()

	limiter, exists := rlm.clients[ip]
	if !exists {
		limiter = &rateLimiter{
			tokens:     rlm.maxTokens,
			lastRefill: time.Now(),
		}
		rlm.clients[ip] = limiter
	}

	rlm.refillTokens(limiter)

	if limiter.tokens > 0 {
		limiter.tokens--
		return true
	}

	return false
}

func (rlm *RateLimitMiddleware) refillTokens(limiter *rateLimiter) {
	now := time.Now()
	elapsed := now.Sub(limiter.lastRefill)

	tokensToAdd := int(elapsed / rlm.refillRate)
	if tokensToAdd > 0 {
		limiter.tokens = min(limiter.tokens+tokensToAdd, rlm.maxTokens)
		limiter.lastRefill = now
	}
}

func (rlm *RateLimitMiddleware) cleanupExpiredEntries() {
	now := time.Now()
	for ip, limiter := range rlm.clients {
		if now.Sub(limiter.lastRefill) > 5*time.Minute {
			delete(rlm.clients, ip)
		}
	}
}

func respondWithRateLimit(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", "60")
	w.WriteHeader(http.StatusTooManyRequests)
	json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: "rate limit exceeded",
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
