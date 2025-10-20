package v1

import (
	v1 "github.com/fire9900/docs/proto/v1"
	"github.com/fire9900/go-auth/internal/usecase"
	"github.com/fire9900/go-auth/pkg/logger"
	"github.com/go-playground/validator/v10"
	pbgrpc "google.golang.org/grpc"
)

// NewTranslationRoutes -.
func NewTranslationRoutes(app *pbgrpc.Server, u usecase.User, l logger.Interface) {
	r := &V1{u: u, l: l, v: validator.New(validator.WithRequiredStructEnabled())}

	{
		v1.RegisterUserServer(app, r)
	}
}
