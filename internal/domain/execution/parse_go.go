package execution

import (
	"bufio"
	"encoding/json"
	"strings"
)

const maxTestOutput = 4 * 1024

type goTestEvent struct {
	Action string `json:"Action"`
	Test   string `json:"Test,omitempty"`
	Output string `json:"Output,omitempty"`
}

func parseGoTestJSON(stdout string) parsedTests {
	var (
		res   parsedTests
		index = make(map[string]int)
		crash strings.Builder
	)

	sc := bufio.NewScanner(strings.NewReader(stdout))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for sc.Scan() {
		var ev goTestEvent
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			continue
		}

		if ev.Action == "output" {
			if !res.Crashed && isCrashLine(ev.Output) {
				res.Crashed = true
			}

			if res.Crashed && crash.Len() < maxTestOutput {
				crash.WriteString(ev.Output)
			}
		}

		if ev.Test == "" {
			if ev.Action == "pass" || ev.Action == "fail" {
				res.Finished = true
			}
			continue
		}

		if strings.Contains(ev.Test, "/") {
			continue
		}

		i, ok := index[ev.Test]
		if !ok {
			res.Tests = append(res.Tests, TestResult{
				Index:  int32(len(res.Tests) + 1), //nolint:gosec // число тестов мало
				Status: TestStatusNotRun,
			})
			i = len(res.Tests) - 1
			index[ev.Test] = i
		}

		t := &res.Tests[i]

		switch ev.Action {
		case "pass":
			t.Status = TestStatusPassed
		case "fail":
			t.Status = TestStatusFailed
		case "skip":
			t.Status = TestStatusNotRun
		}
	}

	res.CrashOutput = crash.String()

	return res
}

func isCrashLine(s string) bool {
	return strings.HasPrefix(s, "panic:") || strings.HasPrefix(s, "fatal error:")
}
