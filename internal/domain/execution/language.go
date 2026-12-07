package execution

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Language string

const (
	LanguageGo         = Language("go")
	LanguagePython     = Language("py")
	LanguageJava       = Language("java")
	LanguageCpp        = Language("cpp")
	LanguageJavaScript = Language("js")
	LanguageTypeScript = Language("ts")
	LanguageCSharp     = Language("csharp")
	LanguageKotlin     = Language("ko")
	LanguageSwift      = Language("sw")
	LanguageRust       = Language("rust")
)

func NewLanguage(s string) (Language, error) {
	lang := Language(s)
	if !lang.IsValid() {
		return "", fmt.Errorf("invalid language: %s: %w", s, errs.ErrInvalidArgument)
	}

	return lang, nil
}

func (l Language) IsValid() bool {
	switch l {
	case LanguageGo, LanguagePython, LanguageJava, LanguageCpp, LanguageJavaScript,
		LanguageTypeScript, LanguageCSharp, LanguageKotlin, LanguageSwift, LanguageRust:
		return true
	}
	return false
}

func (l Language) String() string {
	return string(l)
}
