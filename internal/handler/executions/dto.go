package executionhandler

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
	sandboxv1 "github.com/markgredasov/viewcode-sandbox/pkg/api/v1"
)

var verdictToGRPC map[execution.Verdict]sandboxv1.Verdict = map[execution.Verdict]sandboxv1.Verdict{
	execution.VerdictAccepted:          sandboxv1.Verdict_VERDICT_ACCEPTED,
	execution.VerdictWrongAnswer:       sandboxv1.Verdict_VERDICT_WRONG_ANSWER,
	execution.VerdictCompilationError:  sandboxv1.Verdict_VERDICT_COMPILATION_ERROR,
	execution.VerdictRuntimeError:      sandboxv1.Verdict_VERDICT_RUNTIME_ERROR,
	execution.VerdictTimeLimitExceeded: sandboxv1.Verdict_VERDICT_TIME_LIMIT_EXCEEDED,
}

var testStatusToGRPC map[execution.TestStatus]sandboxv1.TestStatus = map[execution.TestStatus]sandboxv1.TestStatus{
	execution.TestStatusPassed: sandboxv1.TestStatus_TEST_STATUS_PASSED,
	execution.TestStatusFailed: sandboxv1.TestStatus_TEST_STATUS_FAILED,
	execution.TestStatusNotRun: sandboxv1.TestStatus_TEST_STATUS_NOT_RUN,
}

var languageFromGRPC map[sandboxv1.Language]execution.Language = map[sandboxv1.Language]execution.Language{
	sandboxv1.Language_LANGUAGE_GO: execution.LanguageGo,
}

func toResponse(e execution.Execution) (*sandboxv1.ExecuteResponse, error) {
	verdict, err := toGrpcVerdict(e.Verdict)
	if err != nil {
		return nil, err
	}

	testResults, err := toGrpcTestResults(e.TestResults)
	if err != nil {
		return nil, err
	}

	compileOutput := ""
	if e.CompileOutput != nil {
		compileOutput = *e.CompileOutput
	}

	runtimeOutput := ""
	if e.RuntimeOutput != nil {
		runtimeOutput = *e.RuntimeOutput
	}

	return &sandboxv1.ExecuteResponse{
		Verdict:       verdict,
		Passed:        e.Passed,
		Total:         e.ExpectedTests,
		Tests:         testResults,
		CompileOutput: compileOutput,
		RuntimeOutput: runtimeOutput,
	}, nil
}

func toGrpcVerdict(v execution.Verdict) (sandboxv1.Verdict, error) {
	verdict, ok := verdictToGRPC[v]
	if !ok {
		return -1, errs.InvalidArgument(fmt.Sprintf("no grpc verdict for domain: %s", v.String()))
	}
	return verdict, nil
}

func toGrpcTestResults(trs []execution.TestResult) ([]*sandboxv1.TestResult, error) {
	results := make([]*sandboxv1.TestResult, 0, len(trs))
	for _, tr := range trs {
		status, ok := testStatusToGRPC[tr.Status]
		if !ok {
			return nil, errs.InvalidArgument(fmt.Sprintf("no grpc test status for domain: %s", tr.Status))
		}

		result := &sandboxv1.TestResult{
			Index:  tr.Index,
			Status: status,
		}

		results = append(results, result)
	}
	return results, nil
}

func fromGrpcLanguage(l sandboxv1.Language) (execution.Language, error) {
	language, ok := languageFromGRPC[l]
	if !ok {
		return "", errs.InvalidArgument(fmt.Sprintf("cannot cast language to domain: %s", l.String()))
	}

	return language, nil
}
