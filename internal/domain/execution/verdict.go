package execution

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Verdict string

const (
	VerdictAccepted            Verdict = "accepted"
	VerdictWrongAnswer         Verdict = "wrong answer"
	VerdictCompilationError    Verdict = "compilation error"
	VerdictRuntimeError        Verdict = "runtime error"
	VerdictTimeLimitExceeded   Verdict = "time limit exceeded"
	VerdictMemoryLimitExceeded Verdict = "memory limit exceeded"
	VerdictOutputLimitExceeded Verdict = "output limit exceeded"
)

func NewVerdict(s string) (Verdict, error) {
	v := Verdict(s)
	if !v.IsValid() {
		return NilVerdict(), errs.Validation(fmt.Sprintf("invalid verdict: %s", s))
	}

	return v, nil
}

func (v Verdict) IsValid() bool {
	switch v {
	case VerdictAccepted, VerdictWrongAnswer, VerdictCompilationError, VerdictRuntimeError, VerdictTimeLimitExceeded:
		return true
	default:
	}
	return false
}

func (v Verdict) String() string {
	return string(v)
}

func NilVerdict() Verdict {
	return ""
}
