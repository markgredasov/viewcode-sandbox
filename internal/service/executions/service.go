package executionservice

import (
	"context"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
)

type Service struct {
	runnerPort runnerPort
}

type runnerPort interface {
	Run(ctx context.Context, req execution.Request) (execution.RawResults, error)
}

func New(runner runnerPort) *Service {
	return &Service{
		runnerPort: runner,
	}
}
