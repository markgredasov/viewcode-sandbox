package executionhandler

import (
	"context"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
	sandboxv1 "github.com/markgredasov/viewcode-sandbox/pkg/api/v1"
)

type Handler struct {
	sandboxv1.UnimplementedExecutionServiceServer
	service service
}

type service interface {
	Execute(ctx context.Context, req execution.Request) (execution.Execution, error)
}

func New(s service) *Handler {
	return &Handler{service: s}
}
