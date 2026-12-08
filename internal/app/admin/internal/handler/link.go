package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

var _ Handler = (*Link)(nil)

type Link struct{}

func NewLink() *Link {
	return &Link{}
}

func (l *Link) Path() string {
	return "/link"
}

func (l *Link) Router() chi.Router {
	r := chi.NewRouter()

	r.Get("/", l.getLinkList())
	r.Get("/{linkID}", l.getLink())
	r.Post("/", l.createLink())

	return r
}

// @TODO gorilla/schema + go-playground/validator/v10
func (l *Link) getLinkList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("linkList"))
	}
}

func (l *Link) getLink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		linkID := chi.URLParam(r, "linkID")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(linkID))
	}
}

func (l *Link) createLink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("createList"))
	}
}
