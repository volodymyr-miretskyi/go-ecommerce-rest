package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/volodymyr-miretskyi/go-ecom/internal/env"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	conn, dbConnectionErr := pgx.Connect(ctx, cfg.db.dsn)
	if dbConnectionErr != nil {
		slog.Error("database is failed to connect", "error", dbConnectionErr)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	logger.Info("connected to database", "dsn", cfg.db.dsn)

	api := application{
		config: cfg,
		db:     conn,
	}

	h := api.mount()
	err := api.run(h)

	if err != nil {
		slog.Error("server has failed to start", "error", err)
		os.Exit(1)
	}
}
