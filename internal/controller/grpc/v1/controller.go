package v1

import (
	"github.com/go-playground/validator/v10"
	v1 "go-auth/docs/proto/v1"
	"go-auth/internal/usecase"
	"go-auth/pkg/logger"
)

// V1 -.
type V1 struct {
	v1.TranslationServer

	u usecase.User
	l logger.Interface
	v *validator.Validate
}
