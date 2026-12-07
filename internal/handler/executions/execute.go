package executionhandler

import (
	"context"
	"time"

	errs "github.com/markgredasov/viewcode-platform/errors"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
	sandboxv1 "github.com/markgredasov/viewcode-sandbox/pkg/api/v1"
)

func (h *Handler) Execute(ctx context.Context, req *sandboxv1.ExecuteRequest) (*sandboxv1.ExecuteResponse, error) {
	if req == nil {
		return nil, errs.InvalidArgument("request is empty")
	}

	limits, err := execution.NewLimits(time.Duration(req.Limits.GetTimeLimitMs())*time.Millisecond, int64(req.Limits.GetMemoryLimitMb()))
	if err != nil {
		return nil, err
	}

	language, err := fromGrpcLanguage(req.GetLanguage())
	if err != nil {
		return nil, err
	}

	execReq, err := execution.NewRequest(language, req.GetSourceCode(),
		req.GetTestsCode(), req.GetExpectedTests(), limits)
	if err != nil {
		return nil, err
	}

	execution, err := h.service.Execute(ctx, execReq)
	if err != nil {
		return nil, err
	}

	return toResponse(execution)
}
