package execution

import (
	"fmt"
	"strings"
)

const maxReportedOutput = 4 * 1024

func Evaluate(req Request, raw RawResults) Response {
	if c := raw.Compile; c != nil && !stepSucceeded(c) {
		out := compileFailureOutput(c)
		return Response{Verdict: VerdictCompilationError, CompileOutput: &out}
	}

	run := raw.Run
	if run == nil {
		out := "no run result"
		return Response{Verdict: VerdictRuntimeError, RuntimeOutput: &out}
	}

	switch {
	case run.TimedOut:
		return Response{Verdict: VerdictTimeLimitExceeded}
	case run.OOMKilled:
		return Response{Verdict: VerdictMemoryLimitExceeded}
	case run.OutputTruncated:
		return Response{Verdict: VerdictOutputLimitExceeded}
	}

	parsed, ok := parseTestOutput(req.Language, run.StdOut)
	if !ok {
		out := "no test output parser for language"
		return Response{Verdict: VerdictRuntimeError, RuntimeOutput: &out}
	}

	var passed, failed int32
	for _, t := range parsed.Tests {
		switch t.Status {
		case TestStatusPassed:
			passed++
		case TestStatusFailed:
			failed++
		case TestStatusNotRun:
		}
	}

	total := int32(len(parsed.Tests)) //nolint:gosec // число тестов мало
	resp := Response{Passed: passed, Total: total, TestResults: parsed.Tests}

	switch {
	case !parsed.Finished,
		failed > 0 && parsed.Crashed,
		failed == 0 && run.ExitCode != 0:
		resp.Verdict = VerdictRuntimeError
		out := runtimeOutput(run.StdErr, parsed.CrashOutput)
		resp.RuntimeOutput = &out

	case total != req.ExpectedTests:
		resp.Verdict = VerdictRuntimeError
		out := fmt.Sprintf("unexpected number of tests: got %d, want %d", total, req.ExpectedTests)
		resp.RuntimeOutput = &out

	case passed != total:
		resp.Verdict = VerdictWrongAnswer

	default:
		resp.Verdict = VerdictAccepted
	}

	return resp
}

func stepSucceeded(s *StepResult) bool {
	return !s.TimedOut && !s.OOMKilled && s.ExitCode == 0
}

func compileFailureOutput(c *StepResult) string {
	switch {
	case c.TimedOut:
		return "compilation timed out"
	case c.OOMKilled:
		return "compilation ran out of memory"
	}

	out := strings.TrimSpace(c.StdErr)
	if out == "" {
		out = strings.TrimSpace(c.StdOut)
	}

	return head(out, maxReportedOutput)
}

func runtimeOutput(stderr, crash string) string {
	if s := strings.TrimSpace(stderr); s != "" {
		return tail(s, maxReportedOutput)
	}

	return tail(strings.TrimSpace(crash), maxReportedOutput)
}

func head(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return strings.ToValidUTF8(s[:n], "") + "\n...(truncated)"
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return "(truncated)...\n" + strings.ToValidUTF8(s[len(s)-n:], "")
}

type parsedTests struct {
	Tests       []TestResult
	Finished    bool
	Crashed     bool
	CrashOutput string
}

func parseTestOutput(lang Language, stdout string) (parsedTests, bool) {
	switch lang {
	case LanguageGo:
		return parseGoTestJSON(stdout), true
	default:
		return parsedTests{}, false
	}
}
