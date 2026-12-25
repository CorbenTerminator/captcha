package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/CorbenTerminator/captcha/internal/challenge"
	"github.com/CorbenTerminator/captcha/internal/memory"
	"github.com/CorbenTerminator/captcha/internal/motion"
	"github.com/CorbenTerminator/captcha/internal/web"
)

// Capture generated answers inside the test without publishing them to clients.
type sequenceStore struct {
	*memory.Store
	answer string
}

func (s *sequenceStore) Put(id string, record challenge.Record) {
	s.answer = record.Answer
	s.Store.Put(id, record)
}

func TestAnimationEntryPoint(t *testing.T) {
	service := challenge.New(memory.New(), time.Minute)
	handler := web.NewHandler(motion.NewAttempts(service, motion.DefaultCooldown))

	request := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		return w
	}

	root := request("/")
	require.Equal(t, http.StatusFound, root.Code)
	require.Equal(t, "/sequence", root.Header().Get("Location"))

	page := request("/sequence")
	require.Equal(t, http.StatusOK, page.Code)
	require.Contains(t, page.Body.String(), `src="/static/sequence.js"`)

	js := request("/static/sequence.js")
	require.Equal(t, http.StatusOK, js.Code)
	require.Contains(t, js.Header().Get("Content-Type"), "javascript")
	require.NotEmpty(t, js.Body.Bytes())
}

func TestSequenceHTTPBudget(t *testing.T) {
	store := &sequenceStore{Store: memory.New()}
	service := challenge.New(store, time.Minute)
	handler := web.NewHandler(motion.NewAttempts(service, motion.DefaultCooldown))

	get := func(peer string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/sequence", nil)
		r.RemoteAddr = peer
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)

		return w
	}

	post := func(peer, id string, picks []string) *httptest.ResponseRecorder {
		form := url.Values{"id": {id}, "pick": picks}
		r := httptest.NewRequest(http.MethodPost, "/sequence/verify", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.RemoteAddr = peer
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)

		return w
	}

	const addr = "127.0.0.1:1234"

	idPattern := regexp.MustCompile(`data-id="([^"]+)"`)

	for i := range 3 {
		page := get(addr)
		require.Equal(t, http.StatusOK, page.Code)

		match := idPattern.FindStringSubmatch(page.Body.String())
		require.Len(t, match, 2, "missing challenge ID")
		id := match[1]

		picks := strings.Split(store.answer, ",")
		require.Len(t, picks, 3)
		picks[0], picks[1] = picks[1], picks[0]
		require.Equal(t, http.StatusBadRequest, post(addr, id, picks[:2]).Code)
		require.Equal(t, http.StatusGone, post("127.0.0.2:1234", id, picks).Code)

		w := post("127.0.0.1:5555", id, picks)
		if i < 2 {
			require.Equal(t, http.StatusOK, w.Code)

			var res map[string]any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
			require.Equal(t, map[string]any{"correct": false, "remaining": float64(2 - i)}, res)
			require.Equal(t, http.StatusGone, post(addr, id, picks).Code)
		} else {
			require.Equal(t, http.StatusTooManyRequests, w.Code)
			require.Equal(t, "60", w.Header().Get("Retry-After"))
		}
	}

	page := get(addr)
	require.Equal(t, http.StatusTooManyRequests, page.Code)
	require.NotContains(t, page.Body.String(), "data:image/png")
	require.Contains(t, page.Body.String(), "data-wait=")
	require.Equal(t, http.StatusOK, get("127.0.0.2:888").Code)
}
