package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/CorbenTerminator/captcha/internal/challenge"
	"github.com/CorbenTerminator/captcha/internal/memory"
	"github.com/CorbenTerminator/captcha/internal/motion"
	"github.com/CorbenTerminator/captcha/internal/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:3000", "HTTP listen address")
	cooldown := flag.Duration("sequence-cooldown", motion.DefaultCooldown, "pause after three incorrect motion sequences")

	flag.Parse()

	if *cooldown <= 0 {
		log.Fatal("-sequence-cooldown must be positive")
	}

	service := challenge.New(memory.New(), 5*time.Minute)
	attempts := motion.NewAttempts(service, *cooldown)
	server := http.Server{
		Addr:         *addr,
		Handler:      web.NewHandler(attempts),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Serving CAPTCHA demo on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}
