package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/gharsnull/go-ecom/internal/app"
	"github.com/gharsnull/go-ecom/internal/env"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	// logger
	logger := slog.New((slog.NewTextHandler(os.Stdout, nil)))
	slog.SetDefault(logger)

	err := godotenv.Load()
	if err != nil {
		logger.Error("Error loading .env file")
	}
	ctx := context.Background()

	cfg := config{
		address: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost port=5433 user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	//databse
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)
	logger.Info("Connected to database", "dsn", cfg.db.dsn)

	//application
	api := application{
		config: cfg,
		db:     conn,
	}
	deps := app.NewDeps(api.db)

	if err := api.run(api.mount(deps)); err != nil {
		slog.Error("Server failesd to start", "error", err)
		os.Exit(1)
	}
}
