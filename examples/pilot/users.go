package main

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
)

type user struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func registerUsers(mux *http.ServeMux, users map[string]user) {
	registerResource(mux, "/users", users)

	save := func(w http.ResponseWriter, r *http.Request) {
		var u user
		if json.NewDecoder(r.Body).Decode(&u) != nil || len([]rune(u.Name)) < 3 || u.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		u.ID = r.PathValue("id")
		status := http.StatusOK
		if r.Method == http.MethodPost {
			u.ID = rand.Text()
			status = http.StatusCreated
		} else if _, ok := users[u.ID]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		for _, existing := range users {
			if existing.Email == u.Email && existing.ID != u.ID {
				w.WriteHeader(http.StatusConflict)
				return
			}
		}

		users[u.ID] = u
		respond(w, status, u)
	}

	mux.HandleFunc("POST /users", save)
	mux.HandleFunc("PUT /users/{id}", save)
}
