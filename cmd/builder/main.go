package main

import (
	"Billy/internal/builder"
	"Billy/internal/cli"
	"Billy/internal/storage"
)

func main() {
	store := storage.NewLocalStorage("./billy_storage")

	app, err := builder.NewApp(store)

	if err != nil {
		cli.ErrorPrefix("Failed to initialize app: " + err.Error())
	}

	app.Run()

}
