package execution

import (
	"fmt"
	"time"
	"unicode/utf8"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Request struct {
	Language      Language
	SourceCode    string
	TestsCode     string
	ExpectedTests int32
	Limits        Limits
}

type Limits struct {
	TimeLimit time.Duration
	MemoryMB  int64
}

func NewLimits(timeLimit time.Duration, memoryLimitMB int64) (Limits, error) {
	if timeLimit <= 0 || memoryLimitMB <= 0 {
		return Limits{}, errs.Validation("limits must be positive")
	}

	return Limits{TimeLimit: timeLimit, MemoryMB: memoryLimitMB}, nil
}

func NewRequest(lang Language, sourceCode, testsCode string, expectedTests int32, limits Limits) (Request, error) {
	sourceCodeLen := utf8.RuneCountInString(sourceCode)
	if sourceCodeLen > MaxSourceCodeLength || sourceCodeLen < MinSourceCodeLength {
		return Request{}, errs.Validation(fmt.Sprintf("source code len is invalid: %d", sourceCodeLen))
	}

	testsCodeLen := utf8.RuneCountInString(testsCode)
	if testsCodeLen > MaxTestsCodeLength || testsCodeLen < MinTestsCodeLength {
		return Request{}, errs.Validation(fmt.Sprintf("tests code len is invalid: %d", testsCodeLen))
	}

	if expectedTests < MinExpectedTests {
		return Request{}, errs.Validation(fmt.Sprintf("expected tests num is invalid: %d", expectedTests))
	}

	if limits.TimeLimit <= 0 || limits.MemoryMB <= 0 {
		return Request{}, errs.Validation("limits must be positive")
	}

	return Request{
		Language:      lang,
		SourceCode:    sourceCode,
		TestsCode:     testsCode,
		ExpectedTests: expectedTests,
		Limits:        limits,
	}, nil
}
