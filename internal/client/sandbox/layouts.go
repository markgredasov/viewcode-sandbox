package sandboxclient

import "github.com/markgredasov/viewcode-sandbox/internal/domain/execution"

type layout func(req execution.Request) map[string]string

var layouts = map[execution.Language]layout{
	execution.LanguageGo: func(req execution.Request) map[string]string {
		return map[string]string{
			"main.go":      req.SourceCode,
			"main_test.go": req.TestsCode,
			"go.mod":       "module sandbox\n\ngo 1.26\n",
		}
	},
}
