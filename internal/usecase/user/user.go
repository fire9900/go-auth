package user

import "github.com/fire9900/go-auth/internal/repo"

// UseCase -.
type UseCase struct {
	repo repo.UserRepo
}

func New(repo repo.UserRepo) *UseCase {
	return &UseCase{repo: repo}
}
