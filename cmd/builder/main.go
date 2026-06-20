package main

import (
	"Billy/internal/app"
	"Billy/internal/cli"
	"Billy/internal/config"
	"os"
) //flag{10923847dfgdfgdfghh896}

func main() {
	if err := config.Load(); err != nil {
		cli.ErrorPrefix("Failed to load settings: " + err.Error())
	}

	runApp()
}

func runApp() {
	builderApp, err := app.NewApp()

	if err != nil {
		cli.ErrorPrefix("Failed to initialize app: " + err.Error())
		os.Exit(1)
	}

	builderApp.Run()

}
