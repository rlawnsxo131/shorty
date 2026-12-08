package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

var _ Handler = (*Auth)(nil)

type Auth struct{}

func NewAuth() *Auth {
	return &Auth{}
}

func (a *Auth) Path() string {
	return "/auth"
}

func (a *Auth) Router() chi.Router {
	r := chi.NewRouter()

	r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		// w.WriteHeader(http.StatusOK)
		w.WriteHeader(http.StatusUnauthorized)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"me": "john"}`))
	})
	r.Post("/login", a.login())
	r.Post("/logout", a.logout())

	return r
}

func (a *Auth) login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("login"))
	}
}

func (a *Auth) logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("logout"))
	}
}
