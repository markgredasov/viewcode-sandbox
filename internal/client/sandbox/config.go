package sandboxclient

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/kelseyhightower/envconfig"
	"gopkg.in/yaml.v3"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
)

type LanguageSettings struct {
	Image      string   `yaml:"image"`
	Env        []string `yaml:"envs"`
	CompileCmd []string `yaml:"compile_cmds"`
	RunCmd     []string `yaml:"run_cmds"`
}

type Config struct {
	WorkRoot string `envconfig:"WORK_ROOT"`

	MaxConcurrent int `envconfig:"MAX_CONCURRENT" default:"4"`

	CompileTimeout  time.Duration `envconfig:"COMPILE_TIMEOUT"`
	CompileMemoryMB int64         `envconfig:"COMPILE_MEMORY_MB"`

	DefaultTimeLimit time.Duration `envconfig:"DEFAULT_TIME_LIMIT"`
	MaxTimeLimit     time.Duration `envconfig:"MAX_TIME_LIMIT"`
	DefaultMemoryMB  int64         `envconfig:"DEFAULT_MEMORY_MB"`
	MaxMemoryMB      int64         `envconfig:"MAX_MEMORY_MB"`

	MaxOutputBytes int64 `envconfig:"MAX_OUTPUT_BYTES"`
	PidsLimit      int64 `envconfig:"PIDS_LIMIT"`
	NanoCPUs       int64 `envconfig:"NANO_CPUS"`

	LanguagesConfigFilepath string                      `envconfig:"LANGUAGES_CONFIG_FILEPATH"`
	Languages               map[string]LanguageSettings `envconfig:"-" ignored:"true"`
}

func NewConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("SANDBOX", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}

	languages, err := cfg.loadLanguages()
	if err != nil {
		return Config{}, fmt.Errorf("load languages config: %w", err)
	}

	cfg.Languages = languages

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("validate sandbox config: %w", err)
	}

	return cfg, nil
}

func (c Config) loadLanguages() (map[string]LanguageSettings, error) {
	raw, err := os.ReadFile(c.LanguagesConfigFilepath)
	if err != nil {
		return nil, fmt.Errorf("languages config read: %w", err)
	}

	var file struct {
		Languages map[string]LanguageSettings `yaml:"languages"`
	}

	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)

	if err = dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse language file %s: %w", c.LanguagesConfigFilepath, err)
	}

	return file.Languages, nil
}

func (c Config) validate() error {
	switch {
	case c.WorkRoot == "":
		return fmt.Errorf("work root is empty")
	case c.MaxConcurrent <= 0:
		return fmt.Errorf("max concurrent must be positive")
	case c.MaxOutputBytes <= 0:
		return fmt.Errorf("max output bytes must be positive")
	case c.PidsLimit <= 0:
		return fmt.Errorf("pids limit must be positive")
	case c.CompileTimeout <= 0 || c.MaxTimeLimit <= 0 || c.DefaultTimeLimit <= 0:
		return fmt.Errorf("timeouts must be positive")
	case c.CompileMemoryMB <= 0 || c.MaxMemoryMB <= 0 || c.DefaultMemoryMB <= 0:
		return fmt.Errorf("memory limits must be positive")
	case len(c.Languages) == 0:
		return fmt.Errorf("no languages configured")
	}

	for name, l := range c.Languages {
		if l.Image == "" {
			return fmt.Errorf("language %q: image is empty", name)
		}

		if len(l.RunCmd) == 0 {
			return fmt.Errorf("language %q: run_cmd is empty", name)
		}

		if _, err := execution.NewLanguage(name); err != nil {
			return fmt.Errorf("new language domain: %w", err)
		}
	}

	return nil
}

func (c Config) timeLimit(requested time.Duration) time.Duration {
	if requested <= 0 {
		requested = c.DefaultTimeLimit
	}

	return min(requested, c.MaxTimeLimit)
}

func (c Config) memoryMB(requested int64) int64 {
	if requested <= 0 {
		requested = c.DefaultMemoryMB
	}

	return min(requested, c.MaxMemoryMB)
}
