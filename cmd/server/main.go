package main

import (
	"github.com/thxhix/passKeep/internal/app"
	"github.com/thxhix/passKeep/internal/config"
	customLogger "github.com/thxhix/passKeep/internal/logger"
	"go.uber.org/zap"
	"log"
)

func main() {
	logger, err := customLogger.NewLogger()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = logger.Sync() }()

	cfg, err := config.NewConfig()
	if err != nil {
		logger.Fatal(err.Error())
	}

	if err := app.RunServer(cfg, logger); err != nil {
		logger.Fatal("app startup failed", zap.Error(err))
	}
}
