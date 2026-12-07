package main

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/markgredasov/viewcode-platform/logger"

	"github.com/markgredasov/viewcode-sandbox/internal/app"
	"github.com/markgredasov/viewcode-sandbox/internal/app/closer"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logConfig := logger.NewConfigMust()
	log, err := logger.New(logConfig)
	if err != nil {
		fmt.Println("failed to initialize logger:", err)
		return
	}

	application, err := app.New(log)
	if err != nil {
		if clErr := closer.CloseAll(ctx, log); clErr != nil {
			err = errors.Join(err, clErr)
		}
		log.Error("init application", logger.Err(err))
		return
	}

	if err := application.Run(ctx); err != nil {
		log.Error("run application", logger.Err(err))
		return
	}
}
