// Package app configures and runs application.
package app

import (
	"fmt"
	"github.com/fire9900/go-auth/config"
	"github.com/fire9900/go-auth/internal/controller/grpc"
	"github.com/fire9900/go-auth/internal/repo/persistent"
	"github.com/fire9900/go-auth/internal/usecase/user"
	"github.com/fire9900/go-auth/pkg/grpcserver"
	"github.com/fire9900/go-auth/pkg/logger"
	"github.com/fire9900/go-auth/pkg/postgres"
	"os"
	"os/signal"
	"syscall"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) { //nolint: gocyclo,cyclop,funlen,gocritic,nolintlint
	l := logger.New(cfg.Log.Level)

	// Repository
	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	// Use-Case
	userUseCase := user.New(
		persistent.New(pg),
	)

	// gRPC Server
	grpcServer := grpcserver.New(l, grpcserver.Port(cfg.GRPC.Port))
	grpc.NewRouter(grpcServer.App, userUseCase, l)

	// Start servers
	grpcServer.Start()

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
	case err = <-grpcServer.Notify():
		l.Error(fmt.Errorf("app - Run - grpcServer.Notify: %w", err))
	}

	// Shutdown
	err = grpcServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - grpcServer.Shutdown: %w", err))
	}
}
