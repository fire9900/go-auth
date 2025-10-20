package v1

import (
	v1 "github.com/evrone/go-clean-template/docs/proto/v1"
	"github.com/go-playground/validator/v10"
	"go-auth/internal/usecase"
	"go-auth/pkg/logger"
	pbgrpc "google.golang.org/grpc"
)

// NewTranslationRoutes -.
func NewTranslationRoutes(app *pbgrpc.Server, u usecase.User, l logger.Interface) {
	r := &V1{u: u, l: l, v: validator.New(validator.WithRequiredStructEnabled())}

	{
		v1.RegisterTranslationServer(app, r)
	}
}
