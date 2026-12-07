// Package memory stores a bounded, chronological window of conversation turns.
package memory

import (
	"github.com/chadcoulter/vre-multi/core/contract"
	"sync"
)

type Store struct {
	mu             sync.RWMutex
	buf            []contract.Message
	next, capacity int
}

// New creates a store bounded by number of messages. Nonpositive disables it.
func New(capacity int) *Store { return &Store{capacity: capacity} }
func (s *Store) Add(m contract.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.capacity <= 0 {
		return
	}
	if len(s.buf) < s.capacity {
		s.buf = append(s.buf, m)
		return
	}
	s.buf[s.next] = m
	s.next = (s.next + 1) % s.capacity
}

// History returns an independent snapshot, oldest first.
func (s *Store) History() []contract.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]contract.Message, 0, len(s.buf))
	out = append(out, s.buf[s.next:]...)
	return append(out, s.buf[:s.next]...)
}
