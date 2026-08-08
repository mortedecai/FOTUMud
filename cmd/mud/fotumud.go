package main

import (
	"github.com/mortedecai/fotumud/cli"
	"go.uber.org/zap"
)

func setupLogging() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	logger = logger.Named("[server]")
	zap.ReplaceGlobals(logger)
	return logger
}

func main() {
	defer setupLogging().Sync()
	zap.S().Infow("FOTUMUD")
	cli.Execute()
}
