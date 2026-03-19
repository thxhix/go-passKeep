package main

import (
	"github.com/thxhix/passKeep/internal/app"
	"github.com/thxhix/passKeep/internal/config"
	customLogger "github.com/thxhix/passKeep/internal/logger"
	"go.uber.org/zap"
	"gopkg.in/urfave/cli.v1"
	"log"
)

func main() {
	logger, err := customLogger.NewLogger()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = logger.Sync() }()

	cfg, err := config.NewClientConfig()
	if err != nil {
		logger.Fatal(err.Error())
	}

	cliApp := cli.NewApp()
	cliApp.Name = "passKeeper"
	cliApp.Version = "dev"

	cliApp.Flags = []cli.Flag{
		cli.StringFlag{
			Name:   "base-url, b",
			Usage:  "API base URL",
			Value:  cfg.ServerAddress,
			EnvVar: "GK_BASE_URL",
		},
	}

	if err = app.RunClient(cfg, logger, cliApp); err != nil {
		logger.Fatal("Client startup critical error", zap.Error(err))
	}
}
