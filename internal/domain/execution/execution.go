package execution

const (
	MaxSourceCodeLength = 1_000
	MinSourceCodeLength = 0

	MaxTestsCodeLength = 10_000
	MinTestsCodeLength = 0

	MinExpectedTests = 1
)

type Response struct {
	Verdict       Verdict
	Passed        int32
	Total         int32
	TestResults   []TestResult
	CompileOutput *string
	RuntimeOutput *string
}

type Execution struct {
	Request
	Response
	RawResults
}
