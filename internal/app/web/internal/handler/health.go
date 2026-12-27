package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

var _ Handler = (*Health)(nil)

type Health struct{}

func NewHealth() *Health {
	return &Health{}
}

func (h *Health) Path() string {
	return "/health"
}

func (h *Health) Router() chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return r
}
