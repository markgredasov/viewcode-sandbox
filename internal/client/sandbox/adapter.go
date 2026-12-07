package sandboxclient

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-platform/logger"
	"github.com/moby/moby/client"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
)

const workDirPattern = "run-*"

type Adapter struct {
	cfg    Config
	docker *client.Client
}

func New(ctx context.Context, cfg Config) (*Adapter, error) {
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("sandbox settings: %w", err)
	}

	if err := os.MkdirAll(cfg.WorkRoot, 0o755); err != nil { //nolint:gosec // права разрещены
		return nil, fmt.Errorf("create work root: %w", err)
	}

	docker, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	if _, err := docker.Ping(pingCtx, client.PingOptions{}); err != nil {
		return nil, fmt.Errorf("ping docker client: %w", err)
	}

	return &Adapter{
		docker: docker,
		cfg:    cfg,
	}, nil
}

func (a *Adapter) Run(ctx context.Context, req execution.Request) (execution.RawResults, error) {
	langCfg, ok := a.cfg.Languages[req.Language.String()]
	if !ok {
		return execution.RawResults{}, errs.NotImplemented(fmt.Sprintf("language %s is not configured", req.Language.String()))
	}

	buildFiles, ok := layouts[req.Language]
	if !ok {
		return execution.RawResults{}, errs.NotImplemented(fmt.Sprintf("language %s is not supported yet", req.Language.String()))
	}

	workDir, err := os.MkdirTemp(a.cfg.WorkRoot, workDirPattern)
	if err != nil {
		return execution.RawResults{}, errs.Internal("create work dir", err)
	}

	defer func() {
		if rmErr := os.RemoveAll(workDir); err != nil {
			logger.From(ctx).Error("remove work dir", logger.Err(rmErr))
		}
	}()

	if err := writeFiles(workDir, buildFiles(req)); err != nil {
		return execution.RawResults{}, err
	}

	var raw execution.RawResults
	if len(langCfg.CompileCmd) > 0 {
		compile, cErr := a.runStep(ctx, stepSpec{
			Image:           langCfg.Image,
			Cmd:             langCfg.CompileCmd,
			Env:             langCfg.Env,
			WorkDir:         workDir,
			WritableWorkDir: true,
			Timeout:         a.cfg.CompileTimeout,
			MemoryMB:        a.cfg.CompileMemoryMB,
		})
		if cErr != nil {
			return execution.RawResults{}, fmt.Errorf("compile step: %w", cErr)
		}

		raw.Compile = &compile

		if compile.TimedOut || compile.OOMKilled || compile.ExitCode != 0 {
			return raw, nil
		}
	}

	run, rErr := a.runStep(ctx, stepSpec{
		Image:    langCfg.Image,
		Cmd:      langCfg.RunCmd,
		Env:      langCfg.Env,
		WorkDir:  workDir,
		Timeout:  a.cfg.timeLimit(req.Limits.TimeLimit),
		MemoryMB: a.cfg.memoryMB(req.Limits.MemoryMB),
	})
	if rErr != nil {
		return execution.RawResults{}, fmt.Errorf("run step: %w", rErr)
	}

	raw.Run = &run

	return raw, nil
}

func writeFiles(dir string, files map[string]string) error {
	if err := os.Chmod(dir, 0o777); err != nil { //nolint:gosec // изолированный временный каталог
		return errs.Internal("chmod work dir", err)
	}

	for name, content := range files {
		path := filepath.Join(dir, name)

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil { //nolint:gosec // должен читаться из контейнера
			return errs.Internal(fmt.Sprintf("write %s", name), err)
		}
	}

	return nil
}

func (a *Adapter) Close(_ context.Context) error {
	return a.docker.Close()
}
