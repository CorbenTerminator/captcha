// Package memory stores pending challenges for a single demo process.
package memory

import (
	"sync"
	"time"

	"github.com/CorbenTerminator/captcha/internal/challenge"
)

type Store struct {
	mu      sync.Mutex
	records map[string]challenge.Record
}

func New() *Store {
	return &Store{records: make(map[string]challenge.Record)}
}

func (s *Store) Put(id string, record challenge.Record) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, existing := range s.records {
		if !now.Before(existing.Expires) {
			delete(s.records, key)
		}
	}

	s.records[id] = record
}

func (s *Store) Take(id string) (challenge.Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.records[id]
	delete(s.records, id)

	return record, ok
}
