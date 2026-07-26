package main

import (
	"Billy/internal/app"
	"Billy/internal/cli"
	"Billy/internal/session"
)

func main() {
	if err := session.Load(); err != nil {
		cli.ErrorPrefix("Failed to load session: " + err.Error())
	}

	runApp()
}

func runApp() {
	builderApp, err := app.NewApp()

	if err != nil {
		cli.ErrorPrefix("Failed to initialize app: " + err.Error())
		return
	}

	builderApp.Run()

}
