package main

import (
	"drolib/config"
	"drolib/internal/database"
	"drolib/internal/http/app"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	fmt.Println("Hello")
	config := config.SetUp()
	db := database.GetDB()
	log := setupLogger(config.Stage)

	app := new(app.App).New(db, log)
	app.Run()
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "dev":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "prod":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default: // If env config is invalid, set prod settings by default due to security
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}
