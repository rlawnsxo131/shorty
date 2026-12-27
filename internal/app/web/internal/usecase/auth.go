package usecase

type AuthUsecase struct{}

func NewAuth() *AuthUsecase {
	return &AuthUsecase{}
}
