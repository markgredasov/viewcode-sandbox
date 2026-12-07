package sandboxclient

import (
	"bytes"
	"context"
	"fmt"
	"time"

	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-platform/logger"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"

	"github.com/markgredasov/viewcode-sandbox/internal/domain/execution"
)

const (
	workMount    = "/work"
	sandboxUser  = "65534:65534"
	sandboxLabel = "viewcode.sandbox"
	cleanupLimit = 15 * time.Second
)

type stepSpec struct {
	Image           string
	Cmd             []string
	Env             []string
	WorkDir         string
	WritableWorkDir bool
	Timeout         time.Duration
	MemoryMB        int64
}

func (a *Adapter) runStep(ctx context.Context, spec stepSpec) (execution.StepResult, error) {
	id, err := a.createContainer(ctx, spec)
	if err != nil {
		return execution.StepResult{}, errs.Internal("create container", err)
	}
	defer a.removeContainer(ctx, id)

	started := time.Now()

	if _, err = a.docker.ContainerStart(ctx, id, client.ContainerStartOptions{}); err != nil {
		return execution.StepResult{}, fmt.Errorf("start container: %w", err)
	}

	exitCode, timedOut, err := a.waitContainer(ctx, id, spec.Timeout)
	if err != nil {
		return execution.StepResult{}, err
	}

	duration := time.Since(started)

	oomKilled, err := a.wasOOMKilled(ctx, id)
	if err != nil {
		return execution.StepResult{}, err
	}

	stdout, stderr, truncated, err := a.readLogs(ctx, id)
	if err != nil {
		return execution.StepResult{}, err
	}

	return execution.StepResult{
		StdOut:          stdout,
		StdErr:          stderr,
		ExitCode:        exitCode,
		Duration:        duration,
		TimedOut:        timedOut,
		OOMKilled:       oomKilled,
		OutputTruncated: truncated,
	}, nil
}

func (a *Adapter) createContainer(ctx context.Context, spec stepSpec) (string, error) {
	memory := spec.MemoryMB * 1024 * 1024
	pids := a.cfg.PidsLimit

	resp, err := a.docker.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image:           spec.Image,
			Cmd:             spec.Cmd,
			Env:             spec.Env,
			WorkingDir:      workMount,
			User:            sandboxUser,
			NetworkDisabled: true,
			Labels:          map[string]string{sandboxLabel: "true"},
		},
		HostConfig: &container.HostConfig{
			Mounts: []mount.Mount{{
				Type:     mount.TypeBind,
				Source:   spec.WorkDir,
				Target:   workMount,
				ReadOnly: !spec.WritableWorkDir,
			}},
			NetworkMode:    container.NetworkMode("none"),
			ReadonlyRootfs: true,
			Tmpfs:          map[string]string{"/tmp": "rw,exec,nosuid,size=512m"},
			CapDrop:        []string{"ALL"},
			SecurityOpt:    []string{"no-new-privileges"},
			LogConfig: container.LogConfig{
				Type:   "json-file",
				Config: map[string]string{"max-size": "4m", "max-file": "1"},
			},
			Resources: container.Resources{
				Memory:     memory,
				MemorySwap: memory,
				NanoCPUs:   a.cfg.NanoCPUs,
				PidsLimit:  &pids,
			},
		},
	})
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

func (a *Adapter) waitContainer(ctx context.Context, id string, timeout time.Duration) (int64, bool, error) {
	waitCtx, cancelWaitCtx := context.WithTimeout(ctx, timeout)
	defer cancelWaitCtx()

	w := a.docker.ContainerWait(waitCtx, id, client.ContainerWaitOptions{
		Condition: container.WaitConditionNotRunning,
	})

	select {
	case res := <-w.Result:
		if res.Error != nil {
			return 0, false, fmt.Errorf("container error: %s", res.Error.Message)
		}

		return res.StatusCode, false, nil
	case werr := <-w.Error:
		if waitCtx.Err() == nil {
			return 0, false, errs.Internal("container wait", werr)
		}
	case <-waitCtx.Done():
	}

	if err := ctx.Err(); err != nil {
		return 0, false, err
	}

	a.killContainer(ctx, id)

	return -1, true, nil
}

func (a *Adapter) killContainer(ctx context.Context, id string) {
	killCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupLimit)
	defer cancel()

	if _, err := a.docker.ContainerKill(killCtx, id, client.ContainerKillOptions{Signal: "SIGKILL"}); err != nil { // DOCKER
		logger.From(ctx).Error("container kill", logger.Err(err))
	}
}

func (a *Adapter) wasOOMKilled(ctx context.Context, id string) (bool, error) {
	res, err := a.docker.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return false, fmt.Errorf("container inspect: %w", err)
	}

	return res.Container.State != nil && res.Container.State.OOMKilled, nil
}

func (a *Adapter) readLogs(ctx context.Context, id string) (string, string, bool, error) {
	rc, err := a.docker.ContainerLogs(ctx, id, client.ContainerLogsOptions{ // DOCKER
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return "", "", false, errs.Internal("container logs", err)
	}

	defer func() {
		if cErr := rc.Close(); cErr != nil {
			logger.From(ctx).Error("close logs", logger.Err(cErr))
		}
	}()

	stdout := &cappedBuffer{limit: a.cfg.MaxOutputBytes}
	stderr := &cappedBuffer{limit: a.cfg.MaxOutputBytes}

	if _, err = stdcopy.StdCopy(stdout, stderr, rc); err != nil {
		return "", "", false, errs.Internal("demux logs", err)
	}

	return stdout.buf.String(), stderr.buf.String(), stdout.truncated || stderr.truncated, nil
}

func (a *Adapter) removeContainer(ctx context.Context, id string) {
	rmCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupLimit)
	defer cancel()

	_, err := a.docker.ContainerRemove(rmCtx, id, client.ContainerRemoveOptions{
		Force:         true,
		RemoveVolumes: true,
	})
	if err != nil {
		logger.From(ctx).Error("container remove", logger.Err(err))
	}
}

type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int64
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	remaining := c.limit - int64(c.buf.Len())

	switch {
	case remaining <= 0:
		c.truncated = true
	case int64(len(p)) > remaining:
		c.buf.Write(p[:remaining])
		c.truncated = true
	default:
		c.buf.Write(p)
	}

	return len(p), nil
}
