package execution

import (
	"fmt"
	"time"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

const (
	MinTestResultIndex = 1
)

type TestStatus string

const (
	TestStatusPassed TestStatus = "passed"
	TestStatusFailed TestStatus = "failed"
	TestStatusNotRun TestStatus = "not run"
)

func NewTestStatus(s string) (TestStatus, error) {
	ts := TestStatus(s)
	if !ts.Valid() {
		return NilTestStatus(), errs.Validation(fmt.Sprintf("invalid test status: %s", s))
	}
	return ts, nil
}

func (ts TestStatus) Valid() bool {
	switch ts {
	case TestStatusPassed, TestStatusFailed, TestStatusNotRun:
		return true
	default:
	}
	return false
}

func NilTestStatus() TestStatus {
	return ""
}

type TestResult struct {
	Index  int32
	Status TestStatus
}

func NewTestResult(index int32, status TestStatus) (TestResult, error) {
	if index < MinTestResultIndex {
		return TestResult{}, errs.Validation(fmt.Sprintf("test result index: %d", index))
	}

	return TestResult{Index: index, Status: status}, nil
}

type StepResult struct {
	StdOut          string
	StdErr          string
	ExitCode        int64
	Duration        time.Duration
	TimedOut        bool
	OOMKilled       bool
	OutputTruncated bool
}

type RawResults struct {
	Compile *StepResult
	Run     *StepResult
}
