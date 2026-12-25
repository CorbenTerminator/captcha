// Package challenge manages issuance and one-time verification.
package challenge

import (
	"crypto/rand"
	"strings"
	"time"
)

type Record struct {
	Answer  string
	Expires time.Time
}

type Store interface {
	Put(id string, record Record)
	// Take retrieves and removes the record in one operation.
	Take(id string) (Record, bool)
}

type Service struct {
	store Store
	ttl   time.Duration
}

func New(store Store, ttl time.Duration) *Service {
	return &Service{store: store, ttl: ttl}
}

// RegisterFor binds a new single-use ID to a server-selected scope.
func (s *Service) RegisterFor(scope, answer string) string {
	id := rand.Text()
	s.store.Put(scope+"/"+id, Record{
		Answer:  answer,
		Expires: time.Now().Add(s.ttl),
	})

	return id
}

// ConsumeFor consumes an ID only in the scope that issued it.
func (s *Service) ConsumeFor(scope, id string) (Record, bool) {
	if strings.Contains(id, "/") {
		return Record{}, false
	}

	record, ok := s.store.Take(scope + "/" + id)
	if !ok || !time.Now().Before(record.Expires) {
		return Record{}, false
	}

	return record, true
}
