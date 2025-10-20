package user

import "go-auth/internal/repo"

// UseCase -.
type UseCase struct {
	repo repo.UserRepo
}

func New(repo repo.UserRepo) *UseCase {
	return &UseCase{repo: repo}
}
