package grpc

import (
	v1 "github.com/fire9900/go-auth/internal/controller/grpc/v1"
	"github.com/fire9900/go-auth/internal/usecase"
	"github.com/fire9900/go-auth/pkg/logger"

	pbgrpc "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewRouter -.
func NewRouter(app *pbgrpc.Server, u usecase.User, l logger.Interface) {
	{
		v1.NewTranslationRoutes(app, u, l)
	}

	reflection.Register(app)
}
