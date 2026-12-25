package challenge_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/CorbenTerminator/captcha/internal/challenge"
	"github.com/CorbenTerminator/captcha/internal/memory"
)

func TestOnlyOneConsumerGetsAnswer(t *testing.T) {
	service := challenge.New(memory.New(), time.Minute)
	id := service.RegisterFor("session", "answer")

	_, ok := service.ConsumeFor("other-session", id)
	require.False(t, ok, "foreign scope consumed challenge")

	results := make(chan bool, 2)

	for range 2 {
		go func() {
			record, ok := service.ConsumeFor("session", id)
			results <- ok && record.Answer == "answer"
		}()
	}

	require.ElementsMatch(t, []bool{true, false}, []bool{<-results, <-results})
}

func TestExpiredChallenge(t *testing.T) {
	service := challenge.New(memory.New(), -time.Second)
	id := service.RegisterFor("session", "answer")

	_, ok := service.ConsumeFor("session", id)
	require.False(t, ok, "accepted expired challenge")
}
