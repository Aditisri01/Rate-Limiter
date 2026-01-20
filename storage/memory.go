package storage

import (
	"sync"

	"github.com/user/rate-limiter/limiter"
)

type MemoryStore struct {
	buckets map[string]*limiter.TokenBucket
	mu      sync.Mutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		buckets: make(map[string]*limiter.TokenBucket),
	}
}

func (s *MemoryStore) GetBucket(key string) *limiter.TokenBucket {
	s.mu.Lock()
	defer s.mu.Unlock()

	if bucket, exists := s.buckets[key]; exists {
		return bucket
	}

	bucket := limiter.NewTokenBucket(3, 0)
	s.buckets[key] = bucket
	return bucket
}
