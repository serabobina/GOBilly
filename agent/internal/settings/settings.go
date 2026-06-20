package settings

import (
	"Billy/agent/internal/injected"
	"Billy/internal/storage"
	"encoding/json"
	"fmt"
)

type Config struct {
	ControlChannelToken string
	CloudStorageFactory storage.StorageFactory
	CloudStorageToken   string
	BranchPath          string
	EncryptionKeys      map[string]string
}

func Load() (*Config, error) {
	if injected.RawControlChannelToken == "" {
		return nil, fmt.Errorf("agent is not configured: injected data is missing")
	}

	var keys map[string]string
	if err := json.Unmarshal([]byte(injected.RawEncryptionKeys), &keys); err != nil {
		return nil, fmt.Errorf("failed to parse encryption keys: %w", err)
	}

	CloudStorageName := injected.RawCloudStorageName

	var CloudStorageFactory storage.StorageFactory

	for _, storage := range storage.AvailableStorages {
		if CloudStorageName == storage.Name {
			CloudStorageFactory = storage.Factory
			break
		}
	}

	return &Config{
		ControlChannelToken: injected.RawControlChannelToken,
		BranchPath:          injected.RawBranchPath,
		CloudStorageFactory: CloudStorageFactory,
		CloudStorageToken:   injected.RawCloudStorageToken,
		EncryptionKeys:      keys,
	}, nil
}
