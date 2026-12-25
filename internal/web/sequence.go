package web

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"log"
	"math"
	"net"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/CorbenTerminator/captcha/internal/motion"
)

//go:embed sequence.html
var sequenceHTML string

//go:embed static/sequence.js
var sequenceAssets embed.FS

var sequencePage = template.Must(template.New("sequence").Parse(sequenceHTML))

type sequenceChoice struct {
	ID    string
	Label string
	Icon  template.URL
}

type sequencePageData struct {
	ID        string
	Sheet     template.URL
	Choices   []sequenceChoice
	Remaining int
	Wait      int
}

type verifyResult struct {
	Correct   bool `json:"correct"`
	Remaining int  `json:"remaining"`
}

type sequenceHandler struct {
	attempts  *motion.Attempts
	choices   []sequenceChoice
	symbolIDs []string
}

func NewHandler(attempts *motion.Attempts) http.Handler {
	h := &sequenceHandler{attempts: attempts}
	for _, symbol := range motion.Symbols() {
		h.choices = append(h.choices, sequenceChoice{
			ID:    symbol.ID,
			Label: symbol.Label,
			Icon:  pngURL(symbol.Icon),
		})
		h.symbolIDs = append(h.symbolIDs, symbol.ID)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /{$}", http.RedirectHandler("/sequence", http.StatusFound))
	mux.Handle("GET /static/sequence.js", http.FileServerFS(sequenceAssets))
	mux.HandleFunc("GET /sequence", h.show)
	mux.HandleFunc("POST /sequence/verify", h.verify)

	return mux
}

func (h *sequenceHandler) show(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	id, indices, status := h.attempts.Issue(sequenceClient(r))
	data := sequencePageData{
		ID:        id,
		Choices:   h.choices,
		Remaining: status.Remaining,
	}

	if status.Wait > 0 {
		data.Wait = retryAfter(w, status.Wait)
		w.WriteHeader(http.StatusTooManyRequests)
	} else {
		sheet, err := motion.Render(indices)
		if err != nil {
			http.Error(w, "Не удалось создать ролик", http.StatusInternalServerError)

			return
		}

		data.Sheet = pngURL(sheet)
	}

	if err := sequencePage.Execute(w, data); err != nil {
		log.Printf("render sequence: %v", err)
	}
}

func (h *sequenceHandler) verify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректная форма", http.StatusBadRequest)

		return
	}

	picks := r.PostForm["pick"]
	if len(picks) != motion.SequenceLength {
		http.Error(w, "Выбери три символа", http.StatusBadRequest)

		return
	}

	for i, pick := range picks {
		if !slices.Contains(h.symbolIDs, pick) || slices.Contains(picks[:i], pick) {
			http.Error(w, "Выбери три разных символа", http.StatusBadRequest)

			return
		}
	}

	status, correct, valid := h.attempts.Submit(sequenceClient(r), r.PostForm.Get("id"), picks)
	if status.Wait > 0 {
		retryAfter(w, status.Wait)
		http.Error(w, "Попытки закончились", http.StatusTooManyRequests)

		return
	}

	if !valid {
		http.Error(w, "Попытка истекла или уже завершена", http.StatusGone)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	result := verifyResult{Correct: correct, Remaining: status.Remaining}
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("send sequence result: %v", err)
	}
}

func pngURL(data []byte) template.URL {
	// All callers supply PNGs generated or embedded by this application.
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(data))
}

// The demo has no accounts. Use the direct peer address for the sequence
// action, ignoring source ports and client-supplied forwarding headers.
func sequenceClient(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

func retryAfter(w http.ResponseWriter, wait time.Duration) int {
	seconds := int(math.Ceil(wait.Seconds()))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))

	return seconds
}
