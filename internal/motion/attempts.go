package motion

import (
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"github.com/CorbenTerminator/captcha/internal/challenge"
)

const (
	maxAttempts     = 3
	budgetLifetime  = 24 * time.Hour
	DefaultCooldown = time.Minute
)

type Status struct {
	Remaining int
	Wait      time.Duration
}

type window struct {
	scope         string
	failures      int
	cooldownUntil time.Time
	expires       time.Time
	previous      [SequenceLength]string
}

// Attempts shares a budget across all outstanding clips for a protected action.
type Attempts struct {
	mu        sync.Mutex
	windows   map[string]*window
	nextSweep time.Time
	service   *challenge.Service
	cooldown  time.Duration
	now       func() time.Time
}

func NewAttempts(service *challenge.Service, cooldown time.Duration) *Attempts {
	if cooldown <= 0 {
		panic("motion: cooldown must be positive")
	}

	return &Attempts{
		service:  service,
		cooldown: cooldown,
		windows:  make(map[string]*window),
		now:      time.Now,
	}
}

// current is called under the lock for both issuing and verifying clips.
func (a *Attempts) current(key string, now time.Time) *window {
	if !now.Before(a.nextSweep) {
		for k, w := range a.windows {
			if !now.Before(w.expires) {
				delete(a.windows, k)
			}
		}

		a.nextSweep = now.Add(time.Hour)
	}

	w := a.windows[key]
	if w == nil || !now.Before(w.expires) {
		return nil
	}

	if !w.cooldownUntil.IsZero() && !now.Before(w.cooldownUntil) {
		w.failures = 0
		w.cooldownUntil = time.Time{}
	}

	return w
}

func (w *window) status(now time.Time) Status {
	return Status{
		Remaining: maxAttempts - w.failures,
		Wait:      max(0, w.cooldownUntil.Sub(now)),
	}
}

func (a *Attempts) Issue(key string) (string, [SequenceLength]int, Status) {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := a.now()

	w := a.current(key, now)
	if w == nil {
		w = &window{scope: rand.Text()}
		a.windows[key] = w
	}

	status := w.status(now)
	if status.Wait > 0 {
		return "", [SequenceLength]int{}, status
	}

	w.expires = now.Add(budgetLifetime)
	indices := chooseSymbols(w.previous)

	var answer [SequenceLength]string
	for position, index := range indices {
		answer[position] = symbols[index].ID
	}

	id := a.service.RegisterFor(w.scope, strings.Join(answer[:], ","))

	return id, indices, status
}

// Submit serializes one-time consumption with charging the shared budget.
// A stale ID has no effect; a completed series invalidates its outstanding IDs.
func (a *Attempts) Submit(key, id string, picks []string) (status Status, correct, valid bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := a.now()

	w := a.current(key, now)
	if w == nil {
		return Status{}, false, false
	}

	if w.cooldownUntil.After(now) {
		return w.status(now), false, false
	}

	record, ok := a.service.ConsumeFor(w.scope, id)
	if !ok {
		return w.status(now), false, false
	}

	if strings.Join(picks, ",") == record.Answer {
		delete(a.windows, key)

		return Status{Remaining: maxAttempts}, true, true
	}

	copy(w.previous[:], strings.Split(record.Answer, ","))

	w.failures++
	if w.failures == maxAttempts {
		w.cooldownUntil = now.Add(a.cooldown)
		w.scope = rand.Text()
	}

	w.expires = now.Add(budgetLifetime)
	if w.cooldownUntil.After(w.expires) {
		w.expires = w.cooldownUntil
	}

	return w.status(now), false, true
}
