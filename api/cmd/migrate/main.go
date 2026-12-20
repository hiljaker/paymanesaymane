package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("migrate gagal", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("pemakaian: migrate <up|down|status>")
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	databaseURL := cfg.MigrationsDatabaseURL

	switch args[0] {
	case "up":
		if err := database.MigrateUp(databaseURL); err != nil {
			return err
		}
		fmt.Println("migrasi up selesai")
		return nil
	case "down":
		steps := 1
		if len(args) > 1 {
			parsed, err := strconv.Atoi(args[1])
			if err != nil || parsed < 1 {
				return errors.New("argumen steps harus bilangan positif")
			}
			steps = parsed
		}
		if err := database.MigrateDown(databaseURL, steps); err != nil {
			return err
		}
		fmt.Printf("migrasi down %d langkah selesai\n", steps)
		return nil
	case "status":
		status, err := database.MigrateStatus(databaseURL)
		if err != nil {
			return err
		}
		if !status.Applied {
			fmt.Println("status: belum ada migrasi")
			return nil
		}
		fmt.Printf("status: version=%d dirty=%v\n", status.Version, status.Dirty)
		return nil
	default:
		return fmt.Errorf("perintah tidak dikenal: %q", args[0])
	}
}
