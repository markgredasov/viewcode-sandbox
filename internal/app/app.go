package app

import (
	"context"
	"fmt"
	"time"

	"github.com/markgredasov/viewcode-platform/logger"
	"github.com/markgredasov/viewcode-platform/server/grpc/interceptor"
	grpcserver "github.com/markgredasov/viewcode-platform/server/grpc/server"
	"google.golang.org/grpc"

	"github.com/markgredasov/viewcode-sandbox/internal/app/closer"
	sandboxv1 "github.com/markgredasov/viewcode-sandbox/pkg/api/v1"
)

type App struct {
	diContainer *diContainer
	server      *grpcserver.Server
}

func New(log *logger.Logger) (*App, error) {
	a := &App{
		diContainer: newDIContainer(log),
	}

	if err := a.diContainer.Warmup(); err != nil {
		return nil, fmt.Errorf("warmup: %w", err)
	}

	if err := a.initServer(); err != nil {
		return nil, fmt.Errorf("init deps: %w", err)
	}

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	log := a.diContainer.Logger()

	defer func() {
		closerCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		if err := closer.CloseAll(closerCtx, log); err != nil {
			log.Error("close deps", logger.Err(err))
		}
	}()

	ctx = logger.InCtx(ctx, log)

	if err := a.server.Run(ctx); err != nil {
		return err
	}

	return nil
}

func (a *App) initServer() error {
	cfg, err := grpcserver.NewConfig()
	if err != nil {
		return fmt.Errorf("grpc server config: %w", err)
	}

	opts := interceptor.Chain(
		interceptor.RequestID(),
		interceptor.Logging(a.diContainer.Logger()),
		interceptor.ErrorMapping(),
		interceptor.Recovery(),
	)

	opts = append(opts, grpc.ChainUnaryInterceptor(interceptor.Validate()))

	server := grpcserver.New(cfg, a.diContainer.Logger(), opts...)

	handler, err := a.diContainer.ExecutionsHandler()
	if err != nil {
		return fmt.Errorf("get handler: %w", err)
	}

	sandboxv1.RegisterExecutionServiceServer(server.Registrar(), handler)

	a.server = server

	return nil
}
