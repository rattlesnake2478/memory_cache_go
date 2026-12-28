package mapengine

import (
	"maps"
	"sync"
	"time"

	"github.com/rattlesnake2478/memory_cache_go/internal/glob"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

type entry struct {
	expiresAt time.Time
	value     []byte
}

type MapEngine struct {
	data  map[string]entry
	mu    sync.RWMutex
	clock storage.Clock
}

// Option configures a MapEngine during construction.
type Option func(*MapEngine)

// WithClock sets the time source used for expiration checks. A nil clock is
// ignored, leaving the default system clock in place.
func WithClock(clock storage.Clock) Option {
	return func(e *MapEngine) {
		if clock != nil {
			e.clock = clock
		}
	}
}

func expired(e entry, now time.Time) bool {
	return !e.expiresAt.IsZero() && now.After(e.expiresAt)
}

func copyBytes(src []byte) []byte {
	copied := make([]byte, len(src))
	copy(copied, src)
	return copied
}

func New(opts ...Option) *MapEngine {
	e := &MapEngine{data: make(map[string]entry), clock: storage.SystemClock{}}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	return e
}

func (e *MapEngine) Get(key []byte) (value []byte, ok bool) {
	e.mu.RLock()
	val, ok := e.data[string(key)]
	e.mu.RUnlock()
	if !ok {
		return nil, false
	}

	// Fast path - no ttl specified
	if val.expiresAt.IsZero() {
		return copyBytes(val.value), true
	}

	// Slow path - check expiry
	now := e.clock.Now()
	if expired(val, now) {
		e.mu.Lock()
		val, ok := e.data[string(key)]
		if ok && expired(val, now) {
			delete(e.data, string(key))
		}
		e.mu.Unlock()
		return nil, false
	}
	return copyBytes(val.value), true
}

func (e *MapEngine) Set(key []byte, value []byte) {
	cValue := make([]byte, len(value))
	copy(cValue, value)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.data[string(key)] = entry{value: cValue}
}

func (e *MapEngine) Del(keys ...[]byte) (deleted int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	before := len(e.data)
	for _, key := range keys {
		delete(e.data, string(key))
	}

	return before - len(e.data)
}

func (e *MapEngine) Expire(key []byte, ttl time.Duration) (ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	value, ok := e.data[string(key)]
	if !ok {
		return ok
	}

	if ttl <= 0 {
		delete(e.data, string(key))
		return true
	}

	now := e.clock.Now()
	if expired(value, now) {
		delete(e.data, string(key))
		return true
	}

	value.expiresAt = now.Add(ttl)
	e.data[string(key)] = value

	return true
}

func (e *MapEngine) Exists(keys ...[]byte) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	count := 0
	now := e.clock.Now()
	for _, key := range keys {
		value, ok := e.data[string(key)]
		if !ok {
			continue
		}
		if expired(value, now) {
			delete(e.data, string(key))
			continue
		}
		count++
	}
	return count
}

func (e *MapEngine) Persist(key []byte) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	value, ok := e.data[string(key)]
	if !ok {
		return false
	}
	if expired(value, e.clock.Now()) {
		delete(e.data, string(key))
		return false
	}
	if value.expiresAt.IsZero() {
		return false
	}

	value.expiresAt = time.Time{}
	e.data[string(key)] = value

	return true
}

func (e *MapEngine) Ttl(key []byte) (remaining time.Duration, state storage.ExpiryState) {
	e.mu.Lock()
	defer e.mu.Unlock()

	value, ok := e.data[string(key)]
	if !ok {
		return time.Duration(0), storage.ExpiryMissing
	}

	if value.expiresAt.IsZero() {
		return time.Duration(0), storage.ExpiryPersistent
	}

	now := e.clock.Now()
	if expired(value, now) {
		delete(e.data, string(key))
		return time.Duration(0), storage.ExpiryMissing
	}
	duration := value.expiresAt.Sub(now)
	return duration, storage.ExpiryExpiring
}

func (e *MapEngine) Keys(pattern []byte) [][]byte {
	e.mu.Lock()
	defer e.mu.Unlock()

	result := make([][]byte, 0)
	now := e.clock.Now()
	patternS := string(pattern)
	for key, value := range maps.All(e.data) {
		if expired(value, now) {
			delete(e.data, key)
			continue
		}
		if !glob.Match(patternS, key) {
			continue
		}
		result = append(result, []byte(key))
	}
	return result
}

func (e *MapEngine) Len() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.data)
}
