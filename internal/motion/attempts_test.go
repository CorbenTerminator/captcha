package motion

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/CorbenTerminator/captcha/internal/challenge"
	"github.com/CorbenTerminator/captcha/internal/memory"
)

func picksFor(indices [SequenceLength]int) []string {
	picks := make([]string, len(indices))
	for position, index := range indices {
		picks[position] = symbols[index].ID
	}

	return picks
}

func TestBudgetAcrossOutstandingClips(t *testing.T) {
	service := challenge.New(memory.New(), time.Minute)
	attempts := NewAttempts(service, time.Minute)
	now := time.Now()
	attempts.now = func() time.Time { return now }

	beforeCooldown, _, _ := attempts.Issue("client")

	var previous []string

	for i := range 3 {
		id, indices, status := attempts.Issue("client")
		answer := picksFor(indices)

		require.Equal(t, 3-i, status.Remaining)

		if i > 0 {
			require.NotElementsMatch(t, previous, answer, "retry should change the set of symbols")
		}

		previous = answer

		wrong := []string{answer[1], answer[0], answer[2]}
		// Concurrent retries must charge exactly once.
		valid := make(chan bool, 2)

		for range 2 {
			go func() {
				_, _, ok := attempts.Submit("client", id, wrong)
				valid <- ok
			}()
		}

		require.ElementsMatch(t, []bool{true, false}, []bool{<-valid, <-valid})
	}

	id, _, status := attempts.Issue("client")
	require.Empty(t, id)
	require.Equal(t, time.Minute, status.Wait)

	now = now.Add(59 * time.Second)
	_, _, status = attempts.Issue("client")
	require.Equal(t, time.Second, status.Wait, "pause changed on refresh")

	now = now.Add(time.Second)
	_, _, ok := attempts.Submit("client", beforeCooldown, nil)
	require.False(t, ok, "pre-pause clip accepted")

	id, indices, status := attempts.Issue("client")
	require.NotEmpty(t, id)
	require.Equal(t, Status{Remaining: 3}, status)

	other, _, _ := attempts.Issue("client")
	_, correct, ok := attempts.Submit("client", id, picksFor(indices))
	require.True(t, ok)
	require.True(t, correct)

	_, _, ok = attempts.Submit("client", other, nil)
	require.False(t, ok, "stale clip accepted after success")
}
