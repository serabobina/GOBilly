package config

import (
	"Billy/agent/internal/injected"
	"Billy/pkg/controlChannel"
	"Billy/pkg/encryption"
	"Billy/pkg/storage"
	"encoding/json"
	"fmt"
)

type Config struct {
	ControlChannelFactory controlChannel.ControlChannelFactory
	ControlChannelToken   string
	CloudStorageFactory   storage.StorageFactory
	CloudStorageToken     string
	BranchPath            string
	EncryptionKeys        encryption.EncryptionKeys
}

func Load() (*Config, error) {
	if injected.RawControlChannelToken == "" {
		return nil, fmt.Errorf("agent is not configured: injected data is missing")
	}

	var keys encryption.EncryptionKeys
	if err := json.Unmarshal([]byte(injected.RawEncryptionKeys), &keys); err != nil {
		return nil, fmt.Errorf("failed to parse encryption keys: %w", err)
	}

	CloudStorageName := injected.RawCloudStorageName

	var CloudStorageFactory storage.StorageFactory

	for _, s := range storage.AvailableStorages {
		if CloudStorageName == s.Name {
			CloudStorageFactory = s.Factory
			break
		}
	}

	ControlChannelName := injected.RawControlChannelName

	var ControlChannelFactory controlChannel.ControlChannelFactory

	for _, cc := range controlChannel.AvailableControlChannels {
		if ControlChannelName == cc.Name {
			ControlChannelFactory = cc.Factory
			break
		}
	}

	return &Config{
		ControlChannelFactory: ControlChannelFactory,
		ControlChannelToken:   injected.RawControlChannelToken,
		BranchPath:            injected.RawBranchPath,
		CloudStorageFactory:   CloudStorageFactory,
		CloudStorageToken:     injected.RawCloudStorageToken,
		EncryptionKeys:        keys,
	}, nil
}
