package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

type config struct {
	user     string
	password string
	host     string
	port     int
	database string
}

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Store data in a local .pgdata folder (add this to .gitignore)
	dataDir := filepath.Join(".", ".pgdata", "data")
	runtimeDir := filepath.Join(".", ".pgdata", "runtime")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	// Read config from CLI
	config := readConfigFromFlags(logger)

	pg := embeddedpostgres.NewDatabase(
		embeddedpostgres.DefaultConfig().
			Username(config.user).
			Password(config.password).
			Database(config.database).
			Port(uint32(config.port)).
			DataPath(dataDir).
			RuntimePath(runtimeDir),
	)

	logger.Info("starting embedded postgres for development")
	if err := pg.Start(); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Info("embedded postgres ready")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("stopping embedded postgres for development")
	if err := pg.Stop(); err != nil {
		logger.Error("failed to stop database cleanly", "err", err)
		os.Exit(1)
	}
}

func readConfigFromFlags(logger *slog.Logger) config {
	var cfg config
	flag.StringVar(&cfg.user, "user", "greenlight_usr", "User")
	flag.StringVar(&cfg.password, "password", "greenlight_pwd", "Password")
	flag.StringVar(&cfg.host, "host", "localhost", "Host")
	flag.IntVar(&cfg.port, "port", 5432, "Port")
	flag.StringVar(&cfg.database, "database", "greenlight_db", "Database")
	flag.Parse()

	logger.Info("postgresm config",
		"user", cfg.user,
		"password", cfg.password,
		"host", cfg.host,
		"port", cfg.port,
		"database", cfg.database,
	)

	return cfg
}
