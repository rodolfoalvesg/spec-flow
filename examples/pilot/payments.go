package main

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
)

type payment struct {
	ID    string `json:"id"`
	Cents int    `json:"cents"`
	key   string
}

func registerPayments(mux *http.ServeMux, payments map[string]payment) {
	registerResource(mux, "/payments", payments)

	mux.HandleFunc("POST /payments", func(w http.ResponseWriter, r *http.Request) {
		var p payment
		p.key = r.Header.Get("Idempotency-Key")
		if p.key == "" || json.NewDecoder(r.Body).Decode(&p) != nil || p.Cents <= 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}

		for _, previous := range payments {
			if previous.key != p.key {
				continue
			}

			if previous.Cents != p.Cents {
				w.WriteHeader(http.StatusConflict)
				return
			}

			respond(w, http.StatusOK, previous)
			return
		}

		p.ID = rand.Text()
		payments[p.ID] = p
		respond(w, http.StatusCreated, p)
	})
}
