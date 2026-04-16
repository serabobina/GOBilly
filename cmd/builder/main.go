package main

import (
	"Billy/internal/builder"
	"Billy/internal/cli"
	"os"
)

func main() {
	app, err := builder.NewApp()

	if err != nil {
		cli.ErrorPrefix("Failed to initialize app: " + err.Error())
		os.Exit(1)
	}

	app.Run()

}
