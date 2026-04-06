//go:build ignore

package main

import (
	"fmt"
	"os"

	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/internal/storage"
	"github.com/mike7772/go-boilerplate/migrations"
	_ "github.com/mike7772/go-boilerplate/migrations/all"
	"github.com/mike7772/go-boilerplate/pkg/logger"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}

	cfg := config.Load()
	logger.Init(cfg.App.Env)
	defer logger.Sync()

	db, err := storage.ConnectPostgres(&cfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db connection failed: %v\n", err)
		os.Exit(1)
	}

	switch direction {
	case "up":
		if err := migrations.RunUp(db); err != nil {
			fmt.Fprintf(os.Stderr, "migrate up failed: %v\n", err)
			os.Exit(1)
		}
	case "down":
		if err := migrations.RunDown(db); err != nil {
			fmt.Fprintf(os.Stderr, "migrate down failed: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown direction: %s (use 'up' or 'down')\n", direction)
		os.Exit(1)
	}
}
