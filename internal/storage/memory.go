package storage

import (
	"context"
	"sync"
	"time"
)

type entry struct {
	count   int64
	expires time.Time
}

type Memory struct {
	mu     sync.Mutex
	counts map[string]entry
	blocks map[string]time.Time
}

func NewMemory() *Memory {
	return &Memory{counts: map[string]entry{}, blocks: map[string]time.Time{}}
}

func (m *Memory) Incr(_ context.Context, key string, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.counts[key]
	if !ok || time.Now().After(e.expires) {
		e = entry{expires: time.Now().Add(window)}
	}
	e.count++
	m.counts[key] = e
	return e.count, nil
}

func (m *Memory) IsBlocked(_ context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	until, ok := m.blocks[key]
	return ok && time.Now().Before(until), nil
}

func (m *Memory) Block(_ context.Context, key string, d time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blocks[key] = time.Now().Add(d)
	return nil
}
