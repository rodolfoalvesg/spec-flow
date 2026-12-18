package main

import (
	"encoding/json"
	"net/http"
)

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func registerResource[T any](mux *http.ServeMux, path string, items map[string]T) {
	mux.HandleFunc("GET "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		item, ok := items[r.PathValue("id")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		respond(w, http.StatusOK, item)
	})

	mux.HandleFunc("DELETE "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, ok := items[id]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		delete(items, id)
		w.WriteHeader(http.StatusNoContent)
	})
}
