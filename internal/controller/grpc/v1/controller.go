package v1

import (
	v1 "github.com/fire9900/go-auth/docs/proto/v1"
	"github.com/fire9900/go-auth/internal/usecase"
	"github.com/fire9900/go-auth/pkg/logger"
	"github.com/go-playground/validator/v10"
)

// V1 -.
type V1 struct {
	v1.TranslationServer

	u usecase.User
	l logger.Interface
	v *validator.Validate
}
