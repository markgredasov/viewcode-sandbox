package app

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/markgredasov/viewcode-platform/logger"

	"github.com/markgredasov/viewcode-sandbox/internal/app/closer"
	sandboxclient "github.com/markgredasov/viewcode-sandbox/internal/client/sandbox"
	executionshandler "github.com/markgredasov/viewcode-sandbox/internal/handler/executions"
	executionservice "github.com/markgredasov/viewcode-sandbox/internal/service/executions"
)

type diContainer struct {
	log *logger.Logger

	executionsHandlerOnce func() (*executionshandler.Handler, error)
	executionsServiceOnce func() (*executionservice.Service, error)
	sandboxClientOnce     func() (*sandboxclient.Adapter, error)
}

func newDIContainer(log *logger.Logger) *diContainer {
	d := &diContainer{log: log}

	d.executionsHandlerOnce = sync.OnceValues(d.initExecutionsHandler)
	d.executionsServiceOnce = sync.OnceValues(d.initExecutionsService)
	d.sandboxClientOnce = sync.OnceValues(d.initSandboxClient)

	return d
}

func (d *diContainer) Logger() *logger.Logger {
	return d.log
}

func (d *diContainer) ExecutionsHandler() (*executionshandler.Handler, error) {
	return d.executionsHandlerOnce()
}

func (d *diContainer) ExecutionsService() (*executionservice.Service, error) {
	return d.executionsServiceOnce()
}

func (d *diContainer) SandboxClient() (*sandboxclient.Adapter, error) {
	return d.sandboxClientOnce()
}

func (d *diContainer) initExecutionsHandler() (*executionshandler.Handler, error) {
	service, err := d.ExecutionsService()
	if err != nil {
		return nil, fmt.Errorf("init executions handler: %w", err)
	}

	return executionshandler.New(service), nil
}

func (d *diContainer) initExecutionsService() (*executionservice.Service, error) {
	client, err := d.SandboxClient()
	if err != nil {
		return nil, fmt.Errorf("init executions service: %w", err)
	}

	return executionservice.New(client), nil
}

func (d *diContainer) initSandboxClient() (*sandboxclient.Adapter, error) {
	cfg, err := sandboxclient.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("init executions service: %w", err)
	}

	client, err := sandboxclient.New(context.TODO(), cfg)
	if err != nil {
		return nil, fmt.Errorf("create sandbox client: %w", err)
	}

	closer.Add("sandbox client", client.Close)

	return client, nil
}

func (d *diContainer) Warmup() error {
	var errs []error

	if _, err := d.ExecutionsHandler(); err != nil {
		errs = append(errs, fmt.Errorf("executions handler: %w", err))
	}

	if _, err := d.SandboxClient(); err != nil {
		errs = append(errs, fmt.Errorf("sandbox client: %w", err))
	}

	return errors.Join(errs...)
}
