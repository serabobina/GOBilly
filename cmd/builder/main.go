package main

import (
	"Billy/internal/builder"
	"Billy/internal/cli"
)

func main() {
	app, err := builder.NewApp()

	if err != nil {
		cli.ErrorPrefix("Failed to initialize app: " + err.Error())
	}

	app.Run()

}
