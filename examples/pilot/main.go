package main

import (
	"crypto/subtle"

	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	token := os.Getenv("PILOT_TOKEN")
	if token == "" {
		log.Fatal("defina PILOT_TOKEN com um valor descartável")
	}

	server := http.Server{
		Addr:         "127.0.0.1:8080",
		Handler:      api(token),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	log.Print("Piloto em http://", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func api(token string) http.Handler {
	mux := http.NewServeMux()
	users := map[string]user{}
	payments := map[string]payment{}

	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		respond(w, http.StatusOK, map[string]string{"role": "tester"})
	})

	registerUsers(mux, users)
	registerPayments(mux, payments)

	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		mu.Lock()
		defer mu.Unlock()

		mux.ServeHTTP(w, r)
	})
}
