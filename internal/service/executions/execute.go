package executionservice

import (
	"context"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
)

func (s *Service) Execute(ctx context.Context, req execution.Request) (execution.Execution, error) {
	raw, err := s.runnerPort.Run(ctx, req)
	if err != nil {
		return execution.Execution{}, err
	}

	resp := execution.Evaluate(req, raw)

	return execution.Execution{
		Request:    req,
		RawResults: raw,
		Response:   resp,
	}, nil
}
