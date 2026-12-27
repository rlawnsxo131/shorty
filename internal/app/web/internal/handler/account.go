package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// @TODO
// • POST /account (회원가입 - 예외적으로 비로그인 허용)
// • GET /account (내 정보 조회)
// • PATCH /account (내 정보 수정)
// • DELETE /account (회원 탈퇴)

var _ Handler = (*Account)(nil)

type Account struct{}

func NewAccount() *Account {
	return &Account{}
}

func (a *Account) Path() string {
	return "/account"
}

func (a *Account) Router() chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("account"))
	})

	return r
}
