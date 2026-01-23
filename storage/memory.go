package storage

import (
	"sync"

	"github.com/user/rate-limiter/limiter"
	"github.com/user/rate-limiter/luaconfig"
)

type MemoryStore struct {
	buckets    map[string]*limiter.TokenBucket
	mu         sync.Mutex
	luaConfig  *luaconfig.LuaConfig
	defaultCap int
	defaultRate int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		buckets:    make(map[string]*limiter.TokenBucket),
		defaultCap: 3,
		defaultRate: 0,
	}
}

func NewMemoryStoreWithLua(config *luaconfig.LuaConfig) *MemoryStore {
	return &MemoryStore{
		buckets:    make(map[string]*limiter.TokenBucket),
		luaConfig:  config,
		defaultCap: 3,
		defaultRate: 0,
	}
}

func (s *MemoryStore) GetBucket(key string) *limiter.TokenBucket {
	s.mu.Lock()
	defer s.mu.Unlock()

	if bucket, exists := s.buckets[key]; exists {
		return bucket
	}

	// Get limits from Lua config if available
	capacity := s.defaultCap
	rate := s.defaultRate

	if s.luaConfig != nil {
		cap, r, err := s.luaConfig.GetLimits(key)
		if err == nil {
			capacity = cap
			rate = r
		}
	}

	bucket := limiter.NewTokenBucket(capacity, rate)
	s.buckets[key] = bucket
	return bucket
}
